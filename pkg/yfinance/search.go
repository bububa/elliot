package yfinance

import (
	"context"

	"github.com/bububa/elliot/pkg/yfinance/models"
	"github.com/bububa/elliot/pkg/yfinance/session"
)

// Search searches for ticker symbols.
type Search struct {
	Query   string
	session *session.Session
}

// NewSearch creates a new Search instance.
func NewSearch(query string) (*Search, error) {
	sess, err := session.NewSession()
	if err != nil {
		return nil, err
	}

	return &Search{
		Query:   query,
		session: sess,
	}, nil
}

// SearchResult represents a search result.
type SearchResult struct {
	Symbol         string
	ShortName      string
	LongName       string
	Exchange       string
	QuoteType      string
	Score          float64
	IsYahooFinance bool
}

// Quotes searches for ticker symbols.
func (s *Search) Quotes(ctx context.Context) ([]SearchResult, error) {
	params := map[string]string{
		"q": s.Query,
	}

	var response struct {
		Quotes []struct {
			Symbol         string  `json:"symbol"`
			ShortName      string  `json:"shortname"`
			LongName       string  `json:"longname"`
			Exchange       string  `json:"exchange"`
			QuoteType      string  `json:"quoteType"`
			Score          float64 `json:"score"`
			IsYahooFinance bool    `json:"isYahooFinance"`
		} `json:"quotes"`
	}

	if err := s.session.GetJSON(ctx, "/v1/finance/search", params, &response); err != nil {
		return nil, err
	}

	results := make([]SearchResult, len(response.Quotes))
	for i, q := range response.Quotes {
		results[i] = SearchResult{
			Symbol:         q.Symbol,
			ShortName:      q.ShortName,
			LongName:       q.LongName,
			Exchange:       q.Exchange,
			QuoteType:      q.QuoteType,
			Score:          q.Score,
			IsYahooFinance: q.IsYahooFinance,
		}
	}

	return results, nil
}

// News searches for news articles.
func (s *Search) News(ctx context.Context) ([]models.NewsItem, error) {
	params := map[string]string{
		"q": s.Query,
	}

	data, err := s.session.GetRaw(ctx, "/v1/finance/search", params)
	if err != nil {
		return nil, err
	}

	// Reuse the news parsing logic
	ticker := &Ticker{}
	return ticker.parseNewsResponse(data)
}

// Close closes the search session.
func (s *Search) Close() error {
	return s.session.Close()
}
