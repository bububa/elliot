package yfinance

import (
	"context"
	"fmt"
	"sync"

	"github.com/bububa/elliot/pkg/yfinance/models"
	"github.com/bububa/elliot/pkg/yfinance/session"
)

// Tickers provides access to multiple ticker symbols.
type Tickers struct {
	Symbols []string
	session *session.Session
	tickers map[string]*Ticker
	mu      sync.RWMutex
}

// NewTickers creates a new Tickers instance for multiple symbols.
func NewTickers(symbols ...string) (*Tickers, error) {
	sess, err := session.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	t := &Tickers{
		Symbols: symbols,
		session: sess,
		tickers: make(map[string]*Ticker),
	}

	for _, symbol := range symbols {
		t.tickers[symbol] = NewTickerWithSession(symbol, sess)
	}

	return t, nil
}

// Get returns a Ticker for the specified symbol.
func (t *Tickers) Get(symbol string) (*Ticker, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	ticker, ok := t.tickers[symbol]
	return ticker, ok
}

// History retrieves historical data for all tickers.
func (t *Tickers) History(ctx context.Context, opts *models.HistoryOptions) (map[string]*models.ChartData, error) {
	results := make(map[string]*models.ChartData)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, ticker := range t.tickers {
		wg.Add(1)
		go func(tk *Ticker) {
			defer wg.Done()
			data, err := tk.History(ctx, opts)
			if err == nil {
				mu.Lock()
				results[tk.Symbol] = data
				mu.Unlock()
			}
		}(ticker)
	}

	wg.Wait()
	return results, nil
}

// Quotes retrieves real-time quotes for all tickers.
func (t *Tickers) Quotes(ctx context.Context) (map[string]*models.Quote, error) {
	results := make(map[string]*models.Quote)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, ticker := range t.tickers {
		wg.Add(1)
		go func(tk *Ticker) {
			defer wg.Done()
			quote, err := tk.Quote(ctx)
			if err == nil {
				mu.Lock()
				results[tk.Symbol] = quote
				mu.Unlock()
			}
		}(ticker)
	}

	wg.Wait()
	return results, nil
}

// Info retrieves company info for all tickers.
func (t *Tickers) Info(ctx context.Context) (map[string]*models.Info, error) {
	results := make(map[string]*models.Info)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, ticker := range t.tickers {
		wg.Add(1)
		go func(tk *Ticker) {
			defer wg.Done()
			info, err := tk.Info(ctx)
			if err == nil {
				mu.Lock()
				results[tk.Symbol] = info
				mu.Unlock()
			}
		}(ticker)
	}

	wg.Wait()
	return results, nil
}

// Close closes all ticker sessions.
func (t *Tickers) Close() error {
	return t.session.Close()
}
