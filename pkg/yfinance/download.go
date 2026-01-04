package yfinance

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bububa/elliot/pkg/yfinance/models"
	"github.com/bububa/elliot/pkg/yfinance/session"
)

// DownloadOptions configures the Download function.
type DownloadOptions struct {
	// Period for historical data (e.g., "1d", "5d", "1mo", "3mo", "6mo", "1y", "2y", "5y", "10y", "ytd", "max")
	Period string

	// Interval for data points (e.g., "1m", "2m", "5m", "15m", "30m", "60m", "90m", "1h", "1d", "5d", "1wk", "1mo", "3mo")
	Interval string

	// Start date (alternative to Period)
	Start time.Time

	// End date (alternative to Period)
	End time.Time

	// IncludeActions includes dividends and splits
	IncludeActions bool

	// IncludePrePost includes pre-market and post-market data
	IncludePrePost bool

	// GroupBy groups results by "ticker" or "column"
	GroupBy string

	// Threads is the number of concurrent requests (default: 5)
	Threads int

	// Progress enables progress reporting
	Progress bool
}

// DefaultDownloadOptions returns default download options.
func DefaultDownloadOptions() DownloadOptions {
	return DownloadOptions{
		Period:   "1mo",
		Interval: "1d",
		GroupBy:  "ticker",
		Threads:  5,
	}
}

// DownloadResult contains downloaded data for multiple symbols.
type DownloadResult struct {
	// Data contains chart data keyed by symbol
	Data map[string]*models.ChartData

	// Errors contains any errors that occurred, keyed by symbol
	Errors map[string]error
}

// Download retrieves historical data for multiple symbols concurrently.
func Download(ctx context.Context, symbols []string, opts DownloadOptions) (*DownloadResult, error) {
	if len(symbols) == 0 {
		return nil, fmt.Errorf("no symbols provided")
	}

	// Create shared session
	sess, err := session.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	result := &DownloadResult{
		Data:   make(map[string]*models.ChartData),
		Errors: make(map[string]error),
	}

	// Determine concurrency
	threads := opts.Threads
	if threads <= 0 {
		threads = 5
	}
	if threads > len(symbols) {
		threads = len(symbols)
	}

	// Create worker pool
	type job struct {
		symbol string
	}
	type response struct {
		symbol string
		data   *models.ChartData
		err    error
	}

	jobs := make(chan job, len(symbols))
	results := make(chan response, len(symbols))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < threads; i++ {
		wg.Go(func() {
			for j := range jobs {
				ticker := NewTickerWithSession(j.symbol, sess)

				historyOpts := models.HistoryOptions{
					Period:         opts.Period,
					Interval:       opts.Interval,
					Start:          opts.Start,
					End:            opts.End,
					IncludeActions: opts.IncludeActions,
					IncludePrePost: opts.IncludePrePost,
				}

				data, err := ticker.History(ctx, &historyOpts)
				results <- response{symbol: j.symbol, data: data, err: err}
			}
		})
	}

	// Submit jobs
	for _, symbol := range symbols {
		jobs <- job{symbol: symbol}
	}
	close(jobs)

	// Wait for workers to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var mu sync.Mutex
	for resp := range results {
		mu.Lock()
		if resp.err != nil {
			result.Errors[resp.symbol] = resp.err
		} else {
			result.Data[resp.symbol] = resp.data
		}
		mu.Unlock()
	}

	return result, nil
}
