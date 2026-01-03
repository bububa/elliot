package session

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// Base URLs for Yahoo Finance API
	BaseURLQuery1 = "https://query1.finance.yahoo.com"
	BaseURLQuery2 = "https://query2.finance.yahoo.com"
	BaseURLRoot   = "https://finance.yahoo.com"
)

// Session provides authenticated access to Yahoo Finance API.
type Session struct {
	auth *Auth

	// Base URL to use (query1 or query2)
	baseURL string

	// Request timeout
	timeout time.Duration

	// Rate limiting
	rateLimiter *rateLimiter

	// Context for cancellation
	ctx context.Context

	mu sync.RWMutex
}

type rateLimiter struct {
	mu          sync.Mutex
	lastRequest time.Time
	minInterval time.Duration
}

func newRateLimiter(requestsPerSecond float64) *rateLimiter {
	interval := time.Duration(float64(time.Second) / requestsPerSecond)
	return &rateLimiter{
		minInterval: interval,
	}
}

func (r *rateLimiter) wait() {
	r.mu.Lock()
	defer r.mu.Unlock()

	elapsed := time.Since(r.lastRequest)
	if elapsed < r.minInterval {
		time.Sleep(r.minInterval - elapsed)
	}
	r.lastRequest = time.Now()
}

// SessionOption is a functional option for configuring a Session.
type SessionOption func(*Session)

// WithTimeout sets the request timeout.
func WithTimeout(d time.Duration) SessionOption {
	return func(s *Session) {
		s.timeout = d
	}
}

// WithBaseURL sets the base URL for API requests.
func WithBaseURL(baseURL string) SessionOption {
	return func(s *Session) {
		s.baseURL = baseURL
	}
}

// WithRateLimit sets the maximum requests per second.
func WithRateLimit(requestsPerSecond float64) SessionOption {
	return func(s *Session) {
		s.rateLimiter = newRateLimiter(requestsPerSecond)
	}
}

// WithContext sets a custom context for the session.
func WithContext(ctx context.Context) SessionOption {
	return func(s *Session) {
		s.ctx = ctx
	}
}

// NewSession creates a new authenticated session.
func NewSession(opts ...SessionOption) (*Session, error) {
	auth, err := NewAuth()
	if err != nil {
		return nil, fmt.Errorf("failed to create auth: %w", err)
	}

	s := &Session{
		auth:        auth,
		baseURL:     BaseURLQuery1,
		timeout:     30 * time.Second,
		rateLimiter: newRateLimiter(2.0), // Default: 2 requests per second
		ctx:         context.Background(),
	}

	for _, opt := range opts {
		opt(s)
	}

	return s, nil
}

// Authenticate performs the authentication flow.
func (s *Session) Authenticate(ctx context.Context) error {
	return s.auth.Authenticate(ctx)
}

// EnsureAuthenticated ensures the session is authenticated.
func (s *Session) EnsureAuthenticated(ctx context.Context) error {
	if !s.auth.IsValid() {
		return s.auth.Authenticate(ctx)
	}
	return nil
}

// Get performs an authenticated GET request.
func (s *Session) Get(ctx context.Context, endpoint string, params map[string]string) (*http.Response, error) {
	if err := s.EnsureAuthenticated(ctx); err != nil {
		return nil, err
	}

	// Build URL with params
	u, err := url.Parse(s.baseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	q := u.Query()
	for key, value := range params {
		q.Set(key, value)
	}

	// Add crumb to all requests
	crumb := s.auth.GetCrumb()
	if crumb != "" {
		q.Set("crumb", crumb)
	}

	u.RawQuery = q.Encode()

	return s.doRequest(ctx, "GET", u.String(), nil)
}

// GetJSON performs an authenticated GET request and decodes JSON response.
func (s *Session) GetJSON(ctx context.Context, endpoint string, params map[string]string, result interface{}) error {
	resp, err := s.Get(ctx, endpoint, params)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Handle gzip encoding
	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(reader)
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(reader).Decode(result); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	return nil
}

// GetRaw performs an authenticated GET request and returns raw body.
func (s *Session) GetRaw(ctx context.Context, endpoint string, params map[string]string) ([]byte, error) {
	resp, err := s.Get(ctx, endpoint, params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Handle gzip encoding
	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (s *Session) doRequest(ctx context.Context, method, urlStr string, body io.Reader) (*http.Response, error) {
	// Apply rate limiting
	if s.rateLimiter != nil {
		s.rateLimiter.wait()
	}

	// Create request with timeout
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, urlStr, body)
	if err != nil {
		return nil, err
	}

	// Set headers
	s.setHeaders(req)

	// Execute request
	client := s.auth.GetClient()
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	// Handle auth errors - retry once with fresh credentials
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		resp.Body.Close()

		if err := s.auth.Refresh(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh auth: %w", err)
		}

		// Retry the request
		req, err = http.NewRequestWithContext(ctx, method, urlStr, body)
		if err != nil {
			return nil, err
		}
		s.setHeaders(req)

		// Update crumb in URL
		if s.auth.GetCrumb() != "" {
			u, _ := url.Parse(urlStr)
			q := u.Query()
			q.Set("crumb", s.auth.GetCrumb())
			u.RawQuery = q.Encode()
			req.URL = u
		}

		resp, err = client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("retry request failed: %w", err)
		}
	}

	return resp, nil
}

func (s *Session) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json,text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Origin", "https://finance.yahoo.com")
	req.Header.Set("Referer", "https://finance.yahoo.com/")
}

// GetCrumb returns the current crumb token.
func (s *Session) GetCrumb() string {
	return s.auth.GetCrumb()
}

// Close closes the session and releases resources.
func (s *Session) Close() error {
	// Nothing to close for now
	return nil
}

// Request helper types

// APIError represents an error from the Yahoo Finance API.
type APIError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Yahoo Finance API error: %s - %s", e.Code, e.Description)
}

// ChartResponse is the response from the v8 chart API.
type ChartResponse struct {
	Chart struct {
		Result []ChartResult `json:"result"`
		Error  *APIError     `json:"error"`
	} `json:"chart"`
}

// ChartResult contains chart data for a symbol.
type ChartResult struct {
	Meta       ChartMeta       `json:"meta"`
	Timestamp  []int64         `json:"timestamp"`
	Indicators ChartIndicators `json:"indicators"`
}

// ChartMeta contains metadata for chart data.
type ChartMeta struct {
	Currency             string  `json:"currency"`
	Symbol               string  `json:"symbol"`
	ExchangeName         string  `json:"exchangeName"`
	InstrumentType       string  `json:"instrumentType"`
	FirstTradeDate       int64   `json:"firstTradeDate"`
	RegularMarketTime    int64   `json:"regularMarketTime"`
	GMTOffset            int     `json:"gmtoffset"`
	Timezone             string  `json:"timezone"`
	ExchangeTimezoneName string  `json:"exchangeTimezoneName"`
	RegularMarketPrice   float64 `json:"regularMarketPrice"`
	ChartPreviousClose   float64 `json:"chartPreviousClose"`
	PriceHint            int     `json:"priceHint"`
	DataGranularity      string  `json:"dataGranularity"`
	Range                string  `json:"range"`
}

// ChartIndicators contains price and volume data.
type ChartIndicators struct {
	Quote    []QuoteData    `json:"quote"`
	AdjClose []AdjCloseData `json:"adjclose,omitempty"`
}

// QuoteData contains OHLCV data.
type QuoteData struct {
	Open   []float64 `json:"open"`
	High   []float64 `json:"high"`
	Low    []float64 `json:"low"`
	Close  []float64 `json:"close"`
	Volume []int64   `json:"volume"`
}

// AdjCloseData contains adjusted close prices.
type AdjCloseData struct {
	AdjClose []float64 `json:"adjclose"`
}

// QuoteSummaryResponse is the response from the v10 quoteSummary API.
type QuoteSummaryResponse struct {
	QuoteSummary struct {
		Result []map[string]interface{} `json:"result"`
		Error  *APIError                `json:"error"`
	} `json:"quoteSummary"`
}

// ParseChartResponse parses a chart API response.
func ParseChartResponse(data []byte) (*ChartResponse, error) {
	var resp ChartResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse chart response: %w", err)
	}

	if resp.Chart.Error != nil {
		return nil, resp.Chart.Error
	}

	if len(resp.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart data returned")
	}

	return &resp, nil
}

// Utility functions for building API requests

// BuildChartURL builds a URL for the chart API.
func BuildChartURL(symbol string, params map[string]string) string {
	base := BaseURLQuery1 + "/v8/finance/chart/" + url.PathEscape(strings.ToUpper(symbol))

	if len(params) == 0 {
		return base
	}

	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}

	return base + "?" + q.Encode()
}

// BuildQuoteSummaryURL builds a URL for the quoteSummary API.
func BuildQuoteSummaryURL(symbol string, modules []string) string {
	base := BaseURLQuery1 + "/v10/finance/quoteSummary/" + url.PathEscape(strings.ToUpper(symbol))

	q := url.Values{}
	q.Set("modules", strings.Join(modules, ","))

	return base + "?" + q.Encode()
}

// BuildQuoteURL builds a URL for the quote API.
func BuildQuoteURL(symbols []string) string {
	base := BaseURLQuery1 + "/v7/finance/quote"

	q := url.Values{}
	q.Set("symbols", strings.Join(symbols, ","))

	return base + "?" + q.Encode()
}

// BuildSearchURL builds a URL for the search API.
func BuildSearchURL(query string) string {
	base := BaseURLQuery1 + "/v1/finance/search"

	q := url.Values{}
	q.Set("q", query)

	return base + "?" + q.Encode()
}
