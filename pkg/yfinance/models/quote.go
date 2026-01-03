package models

import "time"

// Quote represents real-time quote data for a symbol.
type Quote struct {
	Symbol           string
	ShortName        string
	LongName         string
	QuoteType        string
	Currency         string
	Exchange         string
	ExchangeFullName string
	ExchangeTimezone string
	Market           string
	MarketState      string

	// Price data
	RegularMarketPrice         float64
	RegularMarketChange        float64
	RegularMarketChangePercent float64
	RegularMarketOpen          float64
	RegularMarketDayHigh       float64
	RegularMarketDayLow        float64
	RegularMarketPreviousClose float64
	RegularMarketVolume        int64
	RegularMarketTime          time.Time

	// Bid/Ask
	Bid     float64
	Ask     float64
	BidSize int64
	AskSize int64

	// Pre/Post market
	PreMarketPrice          float64
	PreMarketChange         float64
	PreMarketChangePercent  float64
	PreMarketTime           time.Time
	PostMarketPrice         float64
	PostMarketChange        float64
	PostMarketChangePercent float64
	PostMarketTime          time.Time

	// 52-week range
	FiftyTwoWeekHigh              float64
	FiftyTwoWeekLow               float64
	FiftyTwoWeekHighChange        float64
	FiftyTwoWeekHighChangePercent float64
	FiftyTwoWeekLowChange         float64
	FiftyTwoWeekLowChangePercent  float64
	FiftyTwoWeekRange             string

	// Moving averages
	FiftyDayAverage                   float64
	FiftyDayAverageChange             float64
	FiftyDayAverageChangePercent      float64
	TwoHundredDayAverage              float64
	TwoHundredDayAverageChange        float64
	TwoHundredDayAverageChangePercent float64

	// Market cap and shares
	MarketCap         int64
	SharesOutstanding int64

	// Earnings and dividends
	TrailingPE                  float64
	ForwardPE                   float64
	EPS                         float64
	DividendRate                float64
	DividendYield               float64
	ExDividendDate              time.Time
	TrailingAnnualDividendRate  float64
	TrailingAnnualDividendYield float64

	// Book value
	BookValue   float64
	PriceToBook float64

	// Analyst info
	AverageAnalystRating string

	// Volume
	AverageDailyVolume10Day  int64
	AverageDailyVolume3Month int64
}

// QuoteRaw represents the raw JSON response from Yahoo Finance quote API.
type QuoteRaw struct {
	Symbol                    string `json:"symbol"`
	ShortName                 string `json:"shortName"`
	LongName                  string `json:"longName"`
	QuoteType                 string `json:"quoteType"`
	Currency                  string `json:"currency"`
	Exchange                  string `json:"exchange"`
	FullExchangeName          string `json:"fullExchangeName"`
	ExchangeTimezoneShortName string `json:"exchangeTimezoneShortName"`
	ExchangeTimezoneName      string `json:"exchangeTimezoneName"`
	Market                    string `json:"market"`
	MarketState               string `json:"marketState"`

	RegularMarketPrice         float64 `json:"regularMarketPrice"`
	RegularMarketChange        float64 `json:"regularMarketChange"`
	RegularMarketChangePercent float64 `json:"regularMarketChangePercent"`
	RegularMarketOpen          float64 `json:"regularMarketOpen"`
	RegularMarketDayHigh       float64 `json:"regularMarketDayHigh"`
	RegularMarketDayLow        float64 `json:"regularMarketDayLow"`
	RegularMarketPreviousClose float64 `json:"regularMarketPreviousClose"`
	RegularMarketVolume        int64   `json:"regularMarketVolume"`
	RegularMarketTime          int64   `json:"regularMarketTime"`

	Bid     float64 `json:"bid"`
	Ask     float64 `json:"ask"`
	BidSize int64   `json:"bidSize"`
	AskSize int64   `json:"askSize"`

	PreMarketPrice          float64 `json:"preMarketPrice"`
	PreMarketChange         float64 `json:"preMarketChange"`
	PreMarketChangePercent  float64 `json:"preMarketChangePercent"`
	PreMarketTime           int64   `json:"preMarketTime"`
	PostMarketPrice         float64 `json:"postMarketPrice"`
	PostMarketChange        float64 `json:"postMarketChange"`
	PostMarketChangePercent float64 `json:"postMarketChangePercent"`
	PostMarketTime          int64   `json:"postMarketTime"`

	FiftyTwoWeekHigh              float64 `json:"fiftyTwoWeekHigh"`
	FiftyTwoWeekLow               float64 `json:"fiftyTwoWeekLow"`
	FiftyTwoWeekHighChange        float64 `json:"fiftyTwoWeekHighChange"`
	FiftyTwoWeekHighChangePercent float64 `json:"fiftyTwoWeekHighChangePercent"`
	FiftyTwoWeekLowChange         float64 `json:"fiftyTwoWeekLowChange"`
	FiftyTwoWeekLowChangePercent  float64 `json:"fiftyTwoWeekLowChangePercent"`
	FiftyTwoWeekRange             string  `json:"fiftyTwoWeekRange"`

	FiftyDayAverage                   float64 `json:"fiftyDayAverage"`
	FiftyDayAverageChange             float64 `json:"fiftyDayAverageChange"`
	FiftyDayAverageChangePercent      float64 `json:"fiftyDayAverageChangePercent"`
	TwoHundredDayAverage              float64 `json:"twoHundredDayAverage"`
	TwoHundredDayAverageChange        float64 `json:"twoHundredDayAverageChange"`
	TwoHundredDayAverageChangePercent float64 `json:"twoHundredDayAverageChangePercent"`

	MarketCap         int64 `json:"marketCap"`
	SharesOutstanding int64 `json:"sharesOutstanding"`

	TrailingPE                  float64 `json:"trailingPE"`
	ForwardPE                   float64 `json:"forwardPE"`
	EpsTrailingTwelveMonths     float64 `json:"epsTrailingTwelveMonths"`
	DividendRate                float64 `json:"dividendRate"`
	DividendYield               float64 `json:"dividendYield"`
	ExDividendDate              int64   `json:"exDividendDate"`
	TrailingAnnualDividendRate  float64 `json:"trailingAnnualDividendRate"`
	TrailingAnnualDividendYield float64 `json:"trailingAnnualDividendYield"`

	BookValue   float64 `json:"bookValue"`
	PriceToBook float64 `json:"priceToBook"`

	AverageAnalystRating string `json:"averageAnalystRating"`

	AverageDailyVolume10Day  int64 `json:"averageDailyVolume10Day"`
	AverageDailyVolume3Month int64 `json:"averageDailyVolume3Month"`
}

// ToQuote converts raw quote data to Quote struct.
func (r *QuoteRaw) ToQuote() *Quote {
	return &Quote{
		Symbol:           r.Symbol,
		ShortName:        r.ShortName,
		LongName:         r.LongName,
		QuoteType:        r.QuoteType,
		Currency:         r.Currency,
		Exchange:         r.Exchange,
		ExchangeFullName: r.FullExchangeName,
		ExchangeTimezone: r.ExchangeTimezoneName,
		Market:           r.Market,
		MarketState:      r.MarketState,

		RegularMarketPrice:         r.RegularMarketPrice,
		RegularMarketChange:        r.RegularMarketChange,
		RegularMarketChangePercent: r.RegularMarketChangePercent,
		RegularMarketOpen:          r.RegularMarketOpen,
		RegularMarketDayHigh:       r.RegularMarketDayHigh,
		RegularMarketDayLow:        r.RegularMarketDayLow,
		RegularMarketPreviousClose: r.RegularMarketPreviousClose,
		RegularMarketVolume:        r.RegularMarketVolume,
		RegularMarketTime:          time.Unix(r.RegularMarketTime, 0),

		Bid:     r.Bid,
		Ask:     r.Ask,
		BidSize: r.BidSize,
		AskSize: r.AskSize,

		PreMarketPrice:          r.PreMarketPrice,
		PreMarketChange:         r.PreMarketChange,
		PreMarketChangePercent:  r.PreMarketChangePercent,
		PreMarketTime:           time.Unix(r.PreMarketTime, 0),
		PostMarketPrice:         r.PostMarketPrice,
		PostMarketChange:        r.PostMarketChange,
		PostMarketChangePercent: r.PostMarketChangePercent,
		PostMarketTime:          time.Unix(r.PostMarketTime, 0),

		FiftyTwoWeekHigh:              r.FiftyTwoWeekHigh,
		FiftyTwoWeekLow:               r.FiftyTwoWeekLow,
		FiftyTwoWeekHighChange:        r.FiftyTwoWeekHighChange,
		FiftyTwoWeekHighChangePercent: r.FiftyTwoWeekHighChangePercent,
		FiftyTwoWeekLowChange:         r.FiftyTwoWeekLowChange,
		FiftyTwoWeekLowChangePercent:  r.FiftyTwoWeekLowChangePercent,
		FiftyTwoWeekRange:             r.FiftyTwoWeekRange,

		FiftyDayAverage:                   r.FiftyDayAverage,
		FiftyDayAverageChange:             r.FiftyDayAverageChange,
		FiftyDayAverageChangePercent:      r.FiftyDayAverageChangePercent,
		TwoHundredDayAverage:              r.TwoHundredDayAverage,
		TwoHundredDayAverageChange:        r.TwoHundredDayAverageChange,
		TwoHundredDayAverageChangePercent: r.TwoHundredDayAverageChangePercent,

		MarketCap:         r.MarketCap,
		SharesOutstanding: r.SharesOutstanding,

		TrailingPE:                  r.TrailingPE,
		ForwardPE:                   r.ForwardPE,
		EPS:                         r.EpsTrailingTwelveMonths,
		DividendRate:                r.DividendRate,
		DividendYield:               r.DividendYield,
		ExDividendDate:              time.Unix(r.ExDividendDate, 0),
		TrailingAnnualDividendRate:  r.TrailingAnnualDividendRate,
		TrailingAnnualDividendYield: r.TrailingAnnualDividendYield,

		BookValue:   r.BookValue,
		PriceToBook: r.PriceToBook,

		AverageAnalystRating: r.AverageAnalystRating,

		AverageDailyVolume10Day:  r.AverageDailyVolume10Day,
		AverageDailyVolume3Month: r.AverageDailyVolume3Month,
	}
}

// QuoteResponse represents the API response for quote requests.
type QuoteResponse struct {
	QuoteResponse struct {
		Result []QuoteRaw `json:"result"`
		Error  *APIError  `json:"error"`
	} `json:"quoteResponse"`
}

// APIError represents an API error response.
type APIError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	return e.Code + ": " + e.Description
}
