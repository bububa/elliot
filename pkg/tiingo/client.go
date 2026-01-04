package tiingo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/bububa/elliot/pkg/pool"
	"golang.org/x/time/rate"
)

const (
	baseURL        = "https://api.tiingo.com"
	cryptoBaseURL  = "https://api.tiingo.com/tiingo/crypto"
	defaultTimeout = 30 * time.Second
)

// Client wraps the Tiingo API with rate limiting and error handling
type Client struct {
	baseURL      string
	apiKey       string
	httpClient   *http.Client
	limiter      *rate.Limiter
	requestCount atomic.Int64
}

// NewClient creates a new Tiingo API client
// Rate limit: 10,000 requests/hour = ~166 requests/minute = ~2.77 requests per second
func NewClient(apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		// Allow 2.77 requests per second (10,000/hour) with burst of 50
		limiter: rate.NewLimiter(rate.Every(360*time.Millisecond), 50),
	}
}

// doRequest performs an HTTP GET request with rate limiting
func (c *Client) doRequest(ctx context.Context, url string, ret any) error {
	// Wait for rate limiter
	if err := c.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("rate limiter error: %w", err)
	}

	// Increment request counter
	c.requestCount.Add(1)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	if ret != nil {
		if err := json.NewDecoder(resp.Body).Decode(ret); err != nil {
			return fmt.Errorf("parsing response failed: %w", err)
		}
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
	}

	return nil
}

// GetTickerMetadata fetches metadata for a ticker symbol
func (c *Client) GetTickerMetadata(ctx context.Context, ticker string, ret *TickerMetadata) error {
	url := fmt.Sprintf("%s/tiingo/daily/%s", c.baseURL, ticker)

	if err := c.doRequest(ctx, url, ret); err != nil {
		return fmt.Errorf("fetching metadata for %s: %w", ticker, err)
	}

	return nil
}

// GetDailyPrices fetches historical daily prices for a ticker
func (c *Client) GetDailyPrices(ctx context.Context, ticker string, req *PriceHistoryRequest) ([]PriceData, error) {
	values := pool.NewURLValues()
	defer pool.ReleaseURLValues(values)
	if !req.StartDate.IsZero() {
		values.Set("startDate", req.StartDate.Format("2006-01-02"))
	}
	if !req.EndDate.IsZero() {
		values.Set("endDate", req.EndDate.Format("2006-01-02"))
	}
	if req.ResampleFreq != "" {
		values.Set("resampleFreq", req.ResampleFreq)
	}
	url := fmt.Sprintf("%s/tiingo/daily/%s/prices?%s",
		c.baseURL,
		ticker,
		values.Encode(),
	)
	var prices []PriceData
	if err := c.doRequest(ctx, url, &prices); err != nil {
		return nil, fmt.Errorf("fetching daily prices for %s: %w", ticker, err)
	}

	return prices, nil
}

// GetCurrentQuote fetches the latest quote for a ticker
func (c *Client) GetCurrentQuote(ctx context.Context, ticker string, ret *IEXQuote) error {
	url := fmt.Sprintf("%s/iex/%s", c.baseURL, ticker)

	var quotes []IEXQuote
	if err := c.doRequest(ctx, url, &quotes); err != nil {
		return fmt.Errorf("fetching quote for %s: %w", ticker, err)
	}

	if len(quotes) == 0 {
		return fmt.Errorf("no quote data for %s", ticker)
	}
	*ret = quotes[0]
	return nil
}

// GetCryptoMetadata fetches metadata for a ticker symbol
func (c *Client) GetCryptoMetadata(ctx context.Context, ticker string, ret *CryptoMetadata) error {
	url := fmt.Sprintf("%s/tiingo/crypto?ticker=%s", c.baseURL, ticker)

	if err := c.doRequest(ctx, url, ret); err != nil {
		return fmt.Errorf("fetching metadata for %s: %w", ticker, err)
	}

	return nil
}

// GetCryptoPrices fetches cryptocurrency prices
func (c *Client) GetCryptoPrices(ctx context.Context, ticker string, req *CryptoPriceHistoryRequest) ([]CryptoPrice, error) {
	values := pool.NewURLValues()
	defer pool.ReleaseURLValues(values)
	values.Set("tickers", ticker)
	if len(req.Exchanges) > 0 {
		values.Set("exchanges", strings.Join(req.Exchanges, ","))
	}
	if !req.StartDate.IsZero() {
		values.Set("startDate", req.StartDate.Format("2006-01-02"))
	}
	if !req.EndDate.IsZero() {
		values.Set("endDate", req.EndDate.Format("2006-01-02"))
	}
	if req.ResampleFreq != "" {
		values.Set("resampleFreq", req.ResampleFreq)
	}
	url := fmt.Sprintf("%s/prices?%s",
		cryptoBaseURL,
		values.Encode(),
	)

	var response []struct {
		Ticker    string        `json:"ticker"`
		PriceData []CryptoPrice `json:"priceData"`
	}
	if err := c.doRequest(ctx, url, &response); err != nil {
		return nil, fmt.Errorf("fetching crypto prices for %s: %w", ticker, err)
	}

	if len(response) == 0 || len(response[0].PriceData) == 0 {
		return nil, fmt.Errorf("no crypto price data for %s", ticker)
	}

	return response[0].PriceData, nil
}

// ValidateTicker checks if a ticker exists and is valid
func (c *Client) ValidateTicker(ctx context.Context, ticker string) (bool, error) {
	if err := c.GetTickerMetadata(ctx, ticker, nil); err != nil {
		return false, err
	}
	return true, nil
}

// GetRequestCount returns the total number of API requests made
func (c *Client) GetRequestCount() int64 {
	return c.requestCount.Load()
}
