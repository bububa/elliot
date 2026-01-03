package yfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bububa/elliot/pkg/yfinance/models"
	"github.com/bububa/elliot/pkg/yfinance/session"
)

// Ticker provides access to data for a single stock/ETF/fund.
type Ticker struct {
	// Symbol is the ticker symbol (e.g., "AAPL", "MSFT")
	Symbol string

	session *session.Session

	// Cached data
	mu        sync.RWMutex
	infoCache *models.Info
	fastInfo  *models.FastInfo
	cacheTime map[string]time.Time
}

// NewTicker creates a new Ticker for the given symbol.
func NewTicker(symbol string) (*Ticker, error) {
	sess, err := session.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &Ticker{
		Symbol:    strings.ToUpper(symbol),
		session:   sess,
		cacheTime: make(map[string]time.Time),
	}, nil
}

// NewTickerWithSession creates a new Ticker using an existing session.
func NewTickerWithSession(symbol string, sess *session.Session) *Ticker {
	return &Ticker{
		Symbol:    strings.ToUpper(symbol),
		session:   sess,
		cacheTime: make(map[string]time.Time),
	}
}

// History retrieves historical price data.
func (t *Ticker) History(ctx context.Context, opts models.HistoryOptions) (*models.ChartData, error) {
	params := make(map[string]string)

	// Set interval
	if opts.Interval != "" {
		params["interval"] = opts.Interval
	} else {
		params["interval"] = "1d"
	}

	// Set time range
	if !opts.Start.IsZero() && !opts.End.IsZero() {
		params["period1"] = strconv.FormatInt(opts.Start.Unix(), 10)
		params["period2"] = strconv.FormatInt(opts.End.Unix(), 10)
	} else if opts.Period != "" {
		params["range"] = opts.Period
	} else {
		params["range"] = "1mo"
	}

	// Include events (dividends, splits)
	if opts.IncludeActions {
		params["events"] = "div|split|capitalGains"
	}

	// Pre/post market data
	if opts.IncludePrePost {
		params["includePrePost"] = "true"
	}

	endpoint := "/v8/finance/chart/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch history: %w", err)
	}

	return t.parseChartResponse(data)
}

func (t *Ticker) parseChartResponse(data []byte) (*models.ChartData, error) {
	var response struct {
		Chart struct {
			Result []struct {
				Meta       models.ChartMetadataRaw `json:"meta"`
				Timestamp  []int64                 `json:"timestamp"`
				Indicators struct {
					Quote    []models.QuoteIndicator `json:"quote"`
					AdjClose []struct {
						AdjClose []float64 `json:"adjclose"`
					} `json:"adjclose"`
				} `json:"indicators"`
				Events *struct {
					Dividends map[string]struct {
						Amount float64 `json:"amount"`
						Date   int64   `json:"date"`
					} `json:"dividends"`
					Splits map[string]struct {
						Date        int64   `json:"date"`
						Numerator   float64 `json:"numerator"`
						Denominator float64 `json:"denominator"`
					} `json:"splits"`
				} `json:"events"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"chart"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse chart response: %w", err)
	}

	if response.Chart.Error != nil {
		return nil, response.Chart.Error
	}

	if len(response.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart data returned")
	}

	result := response.Chart.Result[0]

	// Get adjusted close prices if available
	var adjClose []float64
	if len(result.Indicators.AdjClose) > 0 {
		adjClose = result.Indicators.AdjClose[0].AdjClose
	}

	// Get quote data
	var quote *models.QuoteIndicator
	if len(result.Indicators.Quote) > 0 {
		quote = &result.Indicators.Quote[0]
	} else {
		return nil, fmt.Errorf("no quote data in response")
	}

	return models.ToChartData(result.Timestamp, quote, adjClose, &result.Meta), nil
}

// Dividends returns dividend history.
func (t *Ticker) Dividends(ctx context.Context) ([]models.Dividend, error) {
	params := map[string]string{
		"range":    "max",
		"interval": "1d",
		"events":   "div",
	}

	endpoint := "/v8/finance/chart/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch dividends: %w", err)
	}

	return t.parseDividendsResponse(data)
}

func (t *Ticker) parseDividendsResponse(data []byte) ([]models.Dividend, error) {
	var response struct {
		Chart struct {
			Result []struct {
				Events *struct {
					Dividends map[string]struct {
						Amount float64 `json:"amount"`
						Date   int64   `json:"date"`
					} `json:"dividends"`
				} `json:"events"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"chart"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.Chart.Error != nil {
		return nil, response.Chart.Error
	}

	if len(response.Chart.Result) == 0 {
		return nil, nil
	}

	result := response.Chart.Result[0]
	if result.Events == nil || result.Events.Dividends == nil {
		return nil, nil
	}

	dividends := make([]models.Dividend, 0, len(result.Events.Dividends))
	for _, div := range result.Events.Dividends {
		dividends = append(dividends, models.Dividend{
			Date:   time.Unix(div.Date, 0),
			Amount: div.Amount,
		})
	}

	return dividends, nil
}

// Splits returns stock split history.
func (t *Ticker) Splits(ctx context.Context) ([]models.Split, error) {
	params := map[string]string{
		"range":    "max",
		"interval": "1d",
		"events":   "split",
	}

	endpoint := "/v8/finance/chart/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch splits: %w", err)
	}

	return t.parseSplitsResponse(data)
}

func (t *Ticker) parseSplitsResponse(data []byte) ([]models.Split, error) {
	var response struct {
		Chart struct {
			Result []struct {
				Events *struct {
					Splits map[string]struct {
						Date        int64   `json:"date"`
						Numerator   float64 `json:"numerator"`
						Denominator float64 `json:"denominator"`
					} `json:"splits"`
				} `json:"events"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"chart"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.Chart.Error != nil {
		return nil, response.Chart.Error
	}

	if len(response.Chart.Result) == 0 {
		return nil, nil
	}

	result := response.Chart.Result[0]
	if result.Events == nil || result.Events.Splits == nil {
		return nil, nil
	}

	splits := make([]models.Split, 0, len(result.Events.Splits))
	for _, split := range result.Events.Splits {
		splits = append(splits, models.Split{
			Date:        time.Unix(split.Date, 0),
			Numerator:   split.Numerator,
			Denominator: split.Denominator,
		})
	}

	return splits, nil
}

// Actions returns both dividends and splits.
func (t *Ticker) Actions(ctx context.Context) (*models.Actions, error) {
	params := map[string]string{
		"range":    "max",
		"interval": "1d",
		"events":   "div|split|capitalGains",
	}

	endpoint := "/v8/finance/chart/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch actions: %w", err)
	}

	dividends, _ := t.parseDividendsResponse(data)
	splits, _ := t.parseSplitsResponse(data)

	return &models.Actions{
		Dividends: dividends,
		Splits:    splits,
	}, nil
}

// Quote returns real-time quote data.
func (t *Ticker) Quote(ctx context.Context) (*models.Quote, error) {
	params := map[string]string{
		"symbols": t.Symbol,
	}

	endpoint := "/v7/finance/quote"

	var response models.QuoteResponse
	if err := t.session.GetJSON(ctx, endpoint, params, &response); err != nil {
		return nil, fmt.Errorf("failed to fetch quote: %w", err)
	}

	if response.QuoteResponse.Error != nil {
		return nil, response.QuoteResponse.Error
	}

	if len(response.QuoteResponse.Result) == 0 {
		return nil, fmt.Errorf("no quote data returned")
	}

	return response.QuoteResponse.Result[0].ToQuote(), nil
}

// Info returns comprehensive company information.
func (t *Ticker) Info(ctx context.Context) (*models.Info, error) {
	t.mu.RLock()
	if t.infoCache != nil {
		if cacheTime, ok := t.cacheTime["info"]; ok && time.Since(cacheTime) < 5*time.Minute {
			t.mu.RUnlock()
			return t.infoCache, nil
		}
	}
	t.mu.RUnlock()

	modules := []string{
		"assetProfile",
		"summaryProfile",
		"summaryDetail",
		"price",
		"financialData",
		"defaultKeyStatistics",
		"calendarEvents",
	}

	params := map[string]string{
		"modules": strings.Join(modules, ","),
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch info: %w", err)
	}

	info, err := t.parseInfoResponse(data)
	if err != nil {
		return nil, err
	}

	t.mu.Lock()
	t.infoCache = info
	t.cacheTime["info"] = time.Now()
	t.mu.Unlock()

	return info, nil
}

func (t *Ticker) parseInfoResponse(data []byte) (*models.Info, error) {
	var response struct {
		QuoteSummary struct {
			Result []map[string]json.RawMessage `json:"result"`
			Error  *models.APIError             `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse info response: %w", err)
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no info data returned")
	}

	result := response.QuoteSummary.Result[0]
	info := &models.Info{
		Symbol: t.Symbol,
		Raw:    make(map[string]any),
	}

	// Parse each module
	for module, rawData := range result {
		var moduleData map[string]any
		if err := json.Unmarshal(rawData, &moduleData); err != nil {
			continue
		}

		// Store raw data
		info.Raw[module] = moduleData

		// Extract specific fields based on module
		switch module {
		case "assetProfile":
			t.parseAssetProfile(info, moduleData)
		case "summaryProfile":
			t.parseSummaryProfile(info, moduleData)
		case "summaryDetail":
			t.parseSummaryDetail(info, moduleData)
		case "price":
			t.parsePrice(info, moduleData)
		case "financialData":
			t.parseFinancialData(info, moduleData)
		case "defaultKeyStatistics":
			t.parseKeyStatistics(info, moduleData)
		}
	}

	return info, nil
}

func (t *Ticker) parseAssetProfile(info *models.Info, data map[string]interface{}) {
	if v, ok := data["sector"].(string); ok {
		info.Sector = v
	}
	if v, ok := data["industry"].(string); ok {
		info.Industry = v
	}
	if v, ok := data["website"].(string); ok {
		info.Website = v
	}
	if v, ok := data["longBusinessSummary"].(string); ok {
		info.LongBusinessSummary = v
	}
	if v, ok := data["city"].(string); ok {
		info.City = v
	}
	if v, ok := data["state"].(string); ok {
		info.State = v
	}
	if v, ok := data["country"].(string); ok {
		info.Country = v
	}
	if v, ok := data["phone"].(string); ok {
		info.Phone = v
	}
	if v, ok := data["fullTimeEmployees"].(float64); ok {
		info.FullTimeEmployees = int64(v)
	}
}

func (t *Ticker) parseSummaryProfile(info *models.Info, data map[string]interface{}) {
	// Similar parsing logic for summaryProfile
	if v, ok := data["sector"].(string); ok && info.Sector == "" {
		info.Sector = v
	}
	if v, ok := data["industry"].(string); ok && info.Industry == "" {
		info.Industry = v
	}
}

func (t *Ticker) parseSummaryDetail(info *models.Info, data map[string]interface{}) {
	if v, ok := getNestedFloat(data, "trailingPE", "raw"); ok {
		info.TrailingPE = v
	}
	if v, ok := getNestedFloat(data, "forwardPE", "raw"); ok {
		info.ForwardPE = v
	}
	if v, ok := getNestedFloat(data, "priceToBook", "raw"); ok {
		info.PriceToBook = v
	}
	if v, ok := getNestedFloat(data, "dividendRate", "raw"); ok {
		info.DividendRate = v
	}
	if v, ok := getNestedFloat(data, "dividendYield", "raw"); ok {
		info.DividendYield = v
	}
	if v, ok := getNestedFloat(data, "beta", "raw"); ok {
		info.Beta = v
	}
	if v, ok := getNestedInt(data, "marketCap", "raw"); ok {
		info.MarketCap = v
	}
	if v, ok := getNestedFloat(data, "fiftyTwoWeekHigh", "raw"); ok {
		info.FiftyTwoWeekHigh = v
	}
	if v, ok := getNestedFloat(data, "fiftyTwoWeekLow", "raw"); ok {
		info.FiftyTwoWeekLow = v
	}
	if v, ok := getNestedFloat(data, "fiftyDayAverage", "raw"); ok {
		info.FiftyDayAverage = v
	}
	if v, ok := getNestedFloat(data, "twoHundredDayAverage", "raw"); ok {
		info.TwoHundredDayAverage = v
	}
	if v, ok := getNestedInt(data, "volume", "raw"); ok {
		info.Volume = v
	}
	if v, ok := getNestedInt(data, "averageVolume", "raw"); ok {
		info.AverageVolume = v
	}
}

func (t *Ticker) parsePrice(info *models.Info, data map[string]interface{}) {
	if v, ok := data["shortName"].(string); ok {
		info.ShortName = v
	}
	if v, ok := data["longName"].(string); ok {
		info.LongName = v
	}
	if v, ok := data["currency"].(string); ok {
		info.Currency = v
	}
	if v, ok := data["exchange"].(string); ok {
		info.Exchange = v
	}
	if v, ok := data["quoteType"].(string); ok {
		info.QuoteType = v
	}
	if v, ok := getNestedFloat(data, "regularMarketPrice", "raw"); ok {
		info.CurrentPrice = v
	}
}

func (t *Ticker) parseFinancialData(info *models.Info, data map[string]interface{}) {
	if v, ok := getNestedFloat(data, "currentPrice", "raw"); ok {
		info.CurrentPrice = v
	}
	if v, ok := getNestedFloat(data, "targetHighPrice", "raw"); ok {
		info.TargetHighPrice = v
	}
	if v, ok := getNestedFloat(data, "targetLowPrice", "raw"); ok {
		info.TargetLowPrice = v
	}
	if v, ok := getNestedFloat(data, "targetMeanPrice", "raw"); ok {
		info.TargetMeanPrice = v
	}
	if v, ok := getNestedFloat(data, "targetMedianPrice", "raw"); ok {
		info.TargetMedianPrice = v
	}
	if v, ok := data["recommendationKey"].(string); ok {
		info.RecommendationKey = v
	}
	if v, ok := getNestedFloat(data, "recommendationMean", "raw"); ok {
		info.RecommendationMean = v
	}
	if v, ok := getNestedInt(data, "numberOfAnalystOpinions", "raw"); ok {
		info.NumberOfAnalysts = v
	}
	if v, ok := getNestedInt(data, "totalRevenue", "raw"); ok {
		info.TotalRevenue = v
	}
	if v, ok := getNestedFloat(data, "revenueGrowth", "raw"); ok {
		info.RevenueGrowth = v
	}
	if v, ok := getNestedInt(data, "grossProfits", "raw"); ok {
		info.GrossProfit = v
	}
	if v, ok := getNestedInt(data, "ebitda", "raw"); ok {
		info.Ebitda = v
	}
	if v, ok := getNestedFloat(data, "profitMargins", "raw"); ok {
		info.ProfitMargins = v
	}
	if v, ok := getNestedFloat(data, "grossMargins", "raw"); ok {
		info.GrossMargins = v
	}
	if v, ok := getNestedFloat(data, "operatingMargins", "raw"); ok {
		info.OperatingMargins = v
	}
	if v, ok := getNestedFloat(data, "ebitdaMargins", "raw"); ok {
		info.EbitdaMargins = v
	}
	if v, ok := getNestedInt(data, "totalCash", "raw"); ok {
		info.TotalCash = v
	}
	if v, ok := getNestedFloat(data, "totalCashPerShare", "raw"); ok {
		info.TotalCashPerShare = v
	}
	if v, ok := getNestedInt(data, "totalDebt", "raw"); ok {
		info.TotalDebt = v
	}
	if v, ok := getNestedFloat(data, "debtToEquity", "raw"); ok {
		info.DebtToEquity = v
	}
	if v, ok := getNestedFloat(data, "currentRatio", "raw"); ok {
		info.CurrentRatio = v
	}
	if v, ok := getNestedFloat(data, "quickRatio", "raw"); ok {
		info.QuickRatio = v
	}
	if v, ok := getNestedInt(data, "freeCashflow", "raw"); ok {
		info.FreeCashflow = v
	}
	if v, ok := getNestedInt(data, "operatingCashflow", "raw"); ok {
		info.OperatingCashflow = v
	}
	if v, ok := getNestedFloat(data, "earningsGrowth", "raw"); ok {
		info.EarningsGrowth = v
	}
}

func (t *Ticker) parseKeyStatistics(info *models.Info, data map[string]interface{}) {
	if v, ok := getNestedInt(data, "enterpriseValue", "raw"); ok {
		info.EnterpriseValue = v
	}
	if v, ok := getNestedFloat(data, "pegRatio", "raw"); ok {
		info.PEGRatio = v
	}
	if v, ok := getNestedFloat(data, "bookValue", "raw"); ok {
		info.BookValue = v
	}
	if v, ok := getNestedFloat(data, "trailingEps", "raw"); ok {
		info.TrailingEps = v
	}
	if v, ok := getNestedFloat(data, "forwardEps", "raw"); ok {
		info.ForwardEps = v
	}
	if v, ok := getNestedInt(data, "sharesOutstanding", "raw"); ok {
		info.SharesOutstanding = v
	}
	if v, ok := getNestedInt(data, "floatShares", "raw"); ok {
		info.FloatShares = v
	}
	if v, ok := getNestedInt(data, "sharesShort", "raw"); ok {
		info.SharesShort = v
	}
	if v, ok := getNestedFloat(data, "shortRatio", "raw"); ok {
		info.ShortRatio = v
	}
	if v, ok := getNestedFloat(data, "shortPercentOfFloat", "raw"); ok {
		info.ShortPercentOfFloat = v
	}
	if v, ok := getNestedFloat(data, "heldPercentInsiders", "raw"); ok {
		info.HeldPercentInsiders = v
	}
	if v, ok := getNestedFloat(data, "heldPercentInstitutions", "raw"); ok {
		info.HeldPercentInstitutions = v
	}
	if v, ok := getNestedFloat(data, "beta", "raw"); ok {
		info.Beta = v
	}
	if v, ok := getNestedFloat(data, "enterpriseToRevenue", "raw"); ok {
		info.EnterpriseToRevenue = v
	}
	if v, ok := getNestedFloat(data, "enterpriseToEbitda", "raw"); ok {
		info.EnterpriseToEbitda = v
	}
}

// FastInfo returns quick-access company information.
func (t *Ticker) FastInfo(ctx context.Context) (*models.FastInfo, error) {
	quote, err := t.Quote(ctx)
	if err != nil {
		return nil, err
	}

	return &models.FastInfo{
		Symbol:            quote.Symbol,
		ShortName:         quote.ShortName,
		QuoteType:         quote.QuoteType,
		Currency:          quote.Currency,
		Exchange:          quote.Exchange,
		MarketCap:         quote.MarketCap,
		LastPrice:         quote.RegularMarketPrice,
		PreviousClose:     quote.RegularMarketPreviousClose,
		Open:              quote.RegularMarketOpen,
		DayHigh:           quote.RegularMarketDayHigh,
		DayLow:            quote.RegularMarketDayLow,
		Volume:            quote.RegularMarketVolume,
		FiftyTwoWeekHigh:  quote.FiftyTwoWeekHigh,
		FiftyTwoWeekLow:   quote.FiftyTwoWeekLow,
		Timezone:          quote.ExchangeTimezone,
		SharesOutstanding: quote.SharesOutstanding,
	}, nil
}

// News returns recent news for the ticker.
func (t *Ticker) News(ctx context.Context) ([]models.NewsItem, error) {
	params := map[string]string{
		"q": t.Symbol,
	}

	endpoint := "/v1/finance/search"

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch news: %w", err)
	}

	return t.parseNewsResponse(data)
}

func (t *Ticker) parseNewsResponse(data []byte) ([]models.NewsItem, error) {
	var response struct {
		News []struct {
			UUID        string `json:"uuid"`
			Title       string `json:"title"`
			Publisher   string `json:"publisher"`
			Link        string `json:"link"`
			PublishTime int64  `json:"providerPublishTime"`
			Type        string `json:"type"`
			Thumbnail   *struct {
				Resolutions []struct {
					URL    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"resolutions"`
			} `json:"thumbnail"`
			RelatedTickers []string `json:"relatedTickers"`
		} `json:"news"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	news := make([]models.NewsItem, 0, len(response.News))
	for _, n := range response.News {
		item := models.NewsItem{
			UUID:           n.UUID,
			Title:          n.Title,
			Publisher:      n.Publisher,
			Link:           n.Link,
			PublishTime:    time.Unix(n.PublishTime, 0),
			Type:           n.Type,
			RelatedTickers: n.RelatedTickers,
		}

		if n.Thumbnail != nil && len(n.Thumbnail.Resolutions) > 0 {
			res := n.Thumbnail.Resolutions[0]
			item.Thumbnail = &models.Thumbnail{
				URL:    res.URL,
				Width:  res.Width,
				Height: res.Height,
			}
		}

		news = append(news, item)
	}

	return news, nil
}

// Close closes the ticker's session.
func (t *Ticker) Close() error {
	return t.session.Close()
}

// Helper functions

func getNestedFloat(data map[string]interface{}, keys ...string) (float64, bool) {
	current := data
	for i, key := range keys {
		if i == len(keys)-1 {
			if v, ok := current[key].(float64); ok {
				return v, true
			}
			return 0, false
		}
		if nested, ok := current[key].(map[string]interface{}); ok {
			current = nested
		} else {
			return 0, false
		}
	}
	return 0, false
}

func getNestedInt(data map[string]interface{}, keys ...string) (int64, bool) {
	if v, ok := getNestedFloat(data, keys...); ok {
		return int64(v), true
	}
	return 0, false
}
