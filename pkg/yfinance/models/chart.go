package models

import "time"

// OHLCV represents a single price bar with Open, High, Low, Close, Volume data.
type OHLCV struct {
	Timestamp time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	AdjClose  float64
	Volume    int64
}

// ChartData represents historical price data for a symbol.
type ChartData struct {
	Symbol     string
	Currency   string
	Exchange   string
	Timezone   string
	Interval   string
	DataPoints []OHLCV
	Metadata   *ChartMetadata
}

// ChartMetadata contains metadata about the chart data.
type ChartMetadata struct {
	Symbol               string
	Currency             string
	ExchangeName         string
	InstrumentType       string
	FirstTradeDate       time.Time
	RegularMarketTime    time.Time
	GMTOffset            int
	Timezone             string
	ExchangeTimezoneName string
	RegularMarketPrice   float64
	ChartPreviousClose   float64
	PriceHint            int
	DataGranularity      string
	Range                string
	ValidRanges          []string
}

// Dividend represents a dividend payment.
type Dividend struct {
	Date   time.Time
	Amount float64
}

// Split represents a stock split.
type Split struct {
	Date        time.Time
	Numerator   float64
	Denominator float64
}

// CapitalGain represents a capital gain distribution (for funds/ETFs).
type CapitalGain struct {
	Date   time.Time
	Amount float64
}

// Actions contains all corporate actions (dividends, splits, capital gains).
type Actions struct {
	Dividends    []Dividend
	Splits       []Split
	CapitalGains []CapitalGain
}

// HistoryMetadata provides metadata about historical data availability.
type HistoryMetadata struct {
	Symbol               string
	Currency             string
	ExchangeName         string
	InstrumentType       string
	FirstTradeDate       time.Time
	DataGranularity      string
	ValidRanges          []string
	TradingPeriods       []TradingPeriod
	HasPrePostMarketData bool
}

// TradingPeriod represents a trading session.
type TradingPeriod struct {
	Timezone  string
	Start     time.Time
	End       time.Time
	GMTOffset int
}

// HistoryOptions configures what historical data to retrieve.
type HistoryOptions struct {
	// Period to retrieve (e.g., "1d", "5d", "1mo", "3mo", "6mo", "1y", "2y", "5y", "10y", "ytd", "max")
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

	// AdjustOHLC adjusts OHLC prices for splits
	AdjustOHLC bool

	// AdjustDividends adjusts for dividends
	AdjustDividends bool
}

// DefaultHistoryOptions returns default options for history retrieval.
func DefaultHistoryOptions() HistoryOptions {
	return HistoryOptions{
		Period:          "1mo",
		Interval:        "1d",
		IncludeActions:  false,
		IncludePrePost:  false,
		AdjustOHLC:      true,
		AdjustDividends: true,
	}
}

// DataFrame represents a tabular data structure similar to pandas DataFrame.
// This is a simplified version for Go.
type DataFrame struct {
	Columns []string
	Index   []time.Time
	Data    map[string][]interface{}
}

// NewDataFrame creates a new empty DataFrame.
func NewDataFrame() *DataFrame {
	return &DataFrame{
		Columns: make([]string, 0),
		Index:   make([]time.Time, 0),
		Data:    make(map[string][]interface{}),
	}
}

// AddColumn adds a column to the DataFrame.
func (df *DataFrame) AddColumn(name string, data []interface{}) {
	df.Columns = append(df.Columns, name)
	df.Data[name] = data
}

// SetIndex sets the index (row labels) for the DataFrame.
func (df *DataFrame) SetIndex(index []time.Time) {
	df.Index = index
}

// Len returns the number of rows in the DataFrame.
func (df *DataFrame) Len() int {
	return len(df.Index)
}

// ToChartData converts chart response data to ChartData.
func ToChartData(timestamps []int64, quote *QuoteIndicator, adjClose []float64, meta *ChartMetadataRaw) *ChartData {
	data := &ChartData{
		Symbol:     meta.Symbol,
		Currency:   meta.Currency,
		Exchange:   meta.ExchangeName,
		Timezone:   meta.Timezone,
		DataPoints: make([]OHLCV, 0, len(timestamps)),
	}

	for i, ts := range timestamps {
		ohlcv := OHLCV{
			Timestamp: time.Unix(ts, 0),
		}

		if i < len(quote.Open) && quote.Open[i] != nil {
			ohlcv.Open = *quote.Open[i]
		}
		if i < len(quote.High) && quote.High[i] != nil {
			ohlcv.High = *quote.High[i]
		}
		if i < len(quote.Low) && quote.Low[i] != nil {
			ohlcv.Low = *quote.Low[i]
		}
		if i < len(quote.Close) && quote.Close[i] != nil {
			ohlcv.Close = *quote.Close[i]
		}
		if i < len(quote.Volume) && quote.Volume[i] != nil {
			ohlcv.Volume = *quote.Volume[i]
		}
		if i < len(adjClose) {
			ohlcv.AdjClose = adjClose[i]
		} else {
			ohlcv.AdjClose = ohlcv.Close
		}

		data.DataPoints = append(data.DataPoints, ohlcv)
	}

	return data
}

// QuoteIndicator represents quote data from the API.
type QuoteIndicator struct {
	Open   []*float64 `json:"open"`
	High   []*float64 `json:"high"`
	Low    []*float64 `json:"low"`
	Close  []*float64 `json:"close"`
	Volume []*int64   `json:"volume"`
}

// ChartMetadataRaw represents raw metadata from the API.
type ChartMetadataRaw struct {
	Currency             string   `json:"currency"`
	Symbol               string   `json:"symbol"`
	ExchangeName         string   `json:"exchangeName"`
	InstrumentType       string   `json:"instrumentType"`
	FirstTradeDate       int64    `json:"firstTradeDate"`
	RegularMarketTime    int64    `json:"regularMarketTime"`
	GMTOffset            int      `json:"gmtoffset"`
	Timezone             string   `json:"timezone"`
	ExchangeTimezoneName string   `json:"exchangeTimezoneName"`
	RegularMarketPrice   float64  `json:"regularMarketPrice"`
	ChartPreviousClose   float64  `json:"chartPreviousClose"`
	PriceHint            int      `json:"priceHint"`
	DataGranularity      string   `json:"dataGranularity"`
	Range                string   `json:"range"`
	ValidRanges          []string `json:"validRanges"`
}
