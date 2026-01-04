package tiingo

import "time"

// JSONDate is a custom type to handle multiple date formats from Tiingo API
type JSONDate time.Time

func (t JSONDate) Time() time.Time {
	return time.Time(t)
}

// UnmarshalJSON handles both "2006-01-02" and "2006-01-02T15:04:05Z" formats
func (jd *JSONDate) UnmarshalJSON(b []byte) error {
	s := string(b)
	// Remove quotes
	s = s[1 : len(s)-1]

	// Try datetime format first
	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		*jd = JSONDate(t)
		return nil
	}

	// Try date-only format
	t, err = time.Parse("2006-01-02", s)
	if err == nil {
		*jd = JSONDate(t)
		return nil
	}

	return err
}

// TickerMetadata represents metadata about a ticker symbol
type TickerMetadata struct {
	Ticker      string   `json:"ticker"`
	Name        string   `json:"name"`
	Exchange    string   `json:"exchangeCode"`
	AssetType   string   `json:"assetType"`
	StartDate   JSONDate `json:"startDate"`
	EndDate     JSONDate `json:"endDate"`
	Description string   `json:"description"`
}

type CryptoMetadata struct {
	Ticker        string `json:"ticker"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	BaseCurrency  string `json:"baseCurrency"`
	QuoteCurrency string `json:"quoteCurrency"`
}

// IEXQuote represents real-time quote data from Tiingo IEX
type IEXQuote struct {
	Ticker    string    `json:"ticker"`
	Timestamp time.Time `json:"timestamp"`
	Last      float64   `json:"last"`
	LastSize  int       `json:"lastSize"`
	BidPrice  float64   `json:"bidPrice"`
	BidSize   int       `json:"bidSize"`
	AskPrice  float64   `json:"askPrice"`
	AskSize   int       `json:"askSize"`
	Volume    int64     `json:"volume"`
	PrevClose float64   `json:"prevClose"`
}

type PriceHistoryRequest struct {
	// StartDate If startDate or endDate is not null, historical data will be queried. This filter limits metrics to on or later than the startDate (>=). Parameter must be in YYYY-MM-DD format.
	StartDate time.Time `json:"start_date,omitzero"`
	// EndDate If startDate or endDate is not null, historical data will be queried. This filter limits metrics to on or less than the endDate (<=). Parameter must be in YYYY-MM-DD format.
	EndDate time.Time `json:"end_date,omitzero"`
	// ResampleFreq Allows resampled values that allow you to choose the values returned as daily, weekly, monthly, or annually values. Note: ONLY DAILY takes into account holidays. All others use standard business days Acceptable values:
	// - daily: Values returned as daily periods, with a holiday calendar.
	// - weekly: Values returned as weekly data, with days ending on Friday.
	// - monthly: Values returned as monthly data, with days ending on the last standard business day (Mon-Fri) of each month.
	// - annually: Values returned as annual data, with days ending on the last standard business day (Mon-Fri) of each year.
	// - Note, that if you choose a value in-between the resample period for weekly, monthly, and daily, the start date rolls back to consider the entire period. For example, if you choose to resample weekly, but your "startDate" parameter is set to Wednesday of that week, the startDate will be adjusted to Monday, so the entire week is captured. Another example is if you send a startDate mid-month, we roll back the startDate to the beginning of the month.
	//
	// Similarly, if you provide an endDate, and it's midway through the period, we roll-forward the date to capture the whole period. In the above example, if the end date is set to a wednesday with a weekly resample, the end date is rolled forward to the Friday of that week.
	ResampleFreq string `json:"resampleFreq,omitempty"`
}

// PriceData represents a single day's price data from Tiingo
type PriceData struct {
	Date           JSONDate `json:"date"`
	Open           float64  `json:"open"`
	High           float64  `json:"high"`
	Low            float64  `json:"low"`
	Close          float64  `json:"close"`
	Volume         int64    `json:"volume"`
	AdjClose       float64  `json:"adjClose"`
	AdjVolume      int64    `json:"adjVolume"`
	VolumeNotional float64  `json:"volumeNotional"`
	TradesDone     int64    `json:"tradesDone"`
}

type CryptoPriceHistoryRequest struct {
	// Exchanges If you would like to limit the query to a subset of exchanes, pass a comma-separated list of exchanged to select. E.g. "POLONIEX, GDAX".
	Exchanges []string `json:"exchanges,omitempty"`
	// StartDate If startDate or endDate is not null, historical data will be queried. This filter limits metrics to on or later than the startDate (>=). Parameter must be in YYYY-MM-DD format.
	StartDate time.Time `json:"start_date,omitzero"`
	// EndDate If startDate or endDate is not null, historical data will be queried. This filter limits metrics to on or less than the endDate (<=). Parameter must be in YYYY-MM-DD format.
	EndDate time.Time `json:"end_date,omitzero"`
	// ResampleFreq This allows you to set the frequency in which you want data resampled. For example "1hour" would return the data where OHLC is calculated on an hourly schedule. The minimum value is "1min". Units in minutes (min), hours (hour), and days (day) are accepted. Format is # + (min/hour/dau); e.g. "15min", "4hour" or "1day". If no value is provided, defaults to 5min.
	ResampleFreq string `json:"resampleFreq,omitempty"`
}

// CryptoPrice represents cryptocurrency price data
type CryptoPrice struct {
	Ticker        string      `json:"ticker"`
	BaseCurrency  string      `json:"baseCurrency"`
	QuoteCurrency string      `json:"quoteCurrency"`
	PriceData     []PriceData `json:"priceData"`
}

// TickerRecord represents a ticker in the database
type TickerRecord struct {
	Ticker      string
	Name        string
	Exchange    string
	AssetType   string
	StartDate   time.Time
	EndDate     time.Time
	LastUpdated time.Time
}

// PriceRecord represents a daily price record in the database
type PriceRecord struct {
	Ticker    string
	Date      time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    int64
	AdjClose  float64
	AdjVolume int64
}

// SyncEvent represents a sync operation log entry
type SyncEvent struct {
	Ticker          string
	SyncDate        time.Time
	RecordsInserted int
	Status          string
	ErrorMessage    string
}
