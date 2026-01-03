package session

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	// Yahoo Finance authentication URLs
	cookieURL = "https://finance.yahoo.com/"
	crumbURL  = "https://query1.finance.yahoo.com/v1/test/getcrumb"

	// EU consent URLs (for GDPR regions)
	consentURL        = "https://guce.yahoo.com/consent"
	collectConsentURL = "https://consent.yahoo.com/v2/collectConsent"
)

// Auth handles Yahoo Finance cookie and crumb authentication.
type Auth struct {
	mu sync.RWMutex

	// HTTP client with Chrome fingerprint
	client *http.Client

	// Cookie jar for session management
	cookieJar http.CookieJar

	// Crumb token for CSRF protection
	crumb string

	// Timestamp of last successful auth
	lastAuthTime time.Time

	// Authentication validity duration
	authTTL time.Duration

	// User agent string
	userAgent string
}

// NewAuth creates a new Auth instance.
func NewAuth() (*Auth, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	client := NewClientWithCookieJar(jar)

	return &Auth{
		client:    client,
		cookieJar: jar,
		authTTL:   1 * time.Hour, // Credentials valid for 1 hour
		userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	}, nil
}

// Authenticate performs full authentication flow (cookie + crumb).
func (a *Auth) Authenticate(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check if existing auth is still valid
	if a.isValidLocked() {
		return nil
	}

	// Step 1: Fetch cookies
	if err := a.fetchCookies(ctx); err != nil {
		return fmt.Errorf("failed to fetch cookies: %w", err)
	}

	// Step 2: Fetch crumb
	if err := a.fetchCrumb(ctx); err != nil {
		// Try CSRF consent flow for EU regions
		if err := a.handleConsentFlow(ctx); err != nil {
			return fmt.Errorf("failed to fetch crumb: %w", err)
		}
		// Retry crumb fetch after consent
		if err := a.fetchCrumb(ctx); err != nil {
			return fmt.Errorf("failed to fetch crumb after consent: %w", err)
		}
	}

	a.lastAuthTime = time.Now()
	return nil
}

// fetchCookies retrieves session cookies from Yahoo Finance.
func (a *Auth) fetchCookies(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", cookieURL, nil)
	if err != nil {
		return err
	}

	a.setHeaders(req)

	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// We expect a redirect or any response that sets cookies
	// The actual content doesn't matter, we just need the cookies
	_, _ = io.Copy(io.Discard, resp.Body)

	// Verify we got cookies
	u, _ := url.Parse(cookieURL)
	cookies := a.cookieJar.Cookies(u)
	if len(cookies) == 0 {
		return fmt.Errorf("no cookies received from %s", cookieURL)
	}

	return nil
}

// fetchCrumb retrieves the CSRF crumb token.
func (a *Auth) fetchCrumb(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", crumbURL, nil)
	if err != nil {
		return err
	}

	a.setHeaders(req)

	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("crumb request failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	crumb := strings.TrimSpace(string(body))
	if crumb == "" {
		return fmt.Errorf("received empty crumb")
	}

	if strings.Contains(crumb, "Too many requests") {
		return fmt.Errorf("rate limited: too many requests")
	}

	a.crumb = crumb
	return nil
}

// handleConsentFlow handles EU GDPR consent flow.
func (a *Auth) handleConsentFlow(ctx context.Context) error {
	// Step 1: Get consent page to extract CSRF token
	req, err := http.NewRequestWithContext(ctx, "GET", consentURL, nil)
	if err != nil {
		return err
	}

	a.setHeaders(req)

	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Extract CSRF token from page
	csrfToken := extractCSRFToken(string(body))
	sessionID := extractSessionID(string(body))

	if csrfToken == "" || sessionID == "" {
		// Consent flow not required, cookies should be set
		return nil
	}

	// Step 2: Submit consent
	formData := url.Values{
		"csrfToken":   {csrfToken},
		"sessionId":   {sessionID},
		"originalUrl": {"https://finance.yahoo.com/"},
		"namespace":   {"yahoo"},
		"agree":       {"agree"},
	}

	req, err = http.NewRequestWithContext(ctx, "POST", collectConsentURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	a.setHeaders(req)

	resp, err = a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, resp.Body)

	return nil
}

// extractCSRFToken extracts CSRF token from consent page HTML.
func extractCSRFToken(html string) string {
	re := regexp.MustCompile(`name="csrfToken"\s+value="([^"]+)"`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractSessionID extracts session ID from consent page HTML.
func extractSessionID(html string) string {
	re := regexp.MustCompile(`name="sessionId"\s+value="([^"]+)"`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// setHeaders sets standard browser headers on a request.
func (a *Auth) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", a.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Cache-Control", "max-age=0")
}

// GetCrumb returns the current crumb token.
func (a *Auth) GetCrumb() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.crumb
}

// GetCookies returns cookies for the specified URL.
func (a *Auth) GetCookies(u *url.URL) []*http.Cookie {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cookieJar.Cookies(u)
}

// GetClient returns the HTTP client with cookies.
func (a *Auth) GetClient() *http.Client {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.client
}

// IsValid checks if the current authentication is still valid.
func (a *Auth) IsValid() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.isValidLocked()
}

func (a *Auth) isValidLocked() bool {
	if a.crumb == "" {
		return false
	}
	if a.lastAuthTime.IsZero() {
		return false
	}
	return time.Since(a.lastAuthTime) < a.authTTL
}

// Refresh forces a re-authentication.
func (a *Auth) Refresh(ctx context.Context) error {
	a.mu.Lock()
	a.crumb = ""
	a.lastAuthTime = time.Time{}
	a.mu.Unlock()

	return a.Authenticate(ctx)
}

// SetUserAgent sets a custom user agent string.
func (a *Auth) SetUserAgent(ua string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.userAgent = ua
}

// SetAuthTTL sets the authentication validity duration.
func (a *Auth) SetAuthTTL(ttl time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.authTTL = ttl
}
