package models

import "time"

// Info contains comprehensive company information.
type Info struct {
	// Basic info
	Symbol            string
	ShortName         string
	LongName          string
	QuoteType         string
	Sector            string
	Industry          string
	FullTimeEmployees int64
	Website           string
	Logo              string

	// Company description
	LongBusinessSummary string
	City                string
	State               string
	Country             string
	Address1            string
	Address2            string
	Zip                 string
	Phone               string
	Fax                 string

	// Market data
	Currency         string
	Exchange         string
	ExchangeTimezone string
	MarketCap        int64
	EnterpriseValue  int64

	// Price metrics
	CurrentPrice       float64
	TargetHighPrice    float64
	TargetLowPrice     float64
	TargetMeanPrice    float64
	TargetMedianPrice  float64
	RecommendationKey  string
	RecommendationMean float64
	NumberOfAnalysts   int64

	// Valuation ratios
	TrailingPE          float64
	ForwardPE           float64
	PriceToBook         float64
	PriceToSales        float64
	EnterpriseToRevenue float64
	EnterpriseToEbitda  float64
	PEGRatio            float64

	// Profitability
	ProfitMargins    float64
	GrossMargins     float64
	OperatingMargins float64
	EbitdaMargins    float64

	// Income statement
	TotalRevenue            int64
	RevenuePerShare         float64
	RevenueGrowth           float64
	GrossProfit             int64
	Ebitda                  int64
	NetIncome               int64
	EarningsGrowth          float64
	EarningsQuarterlyGrowth float64

	// Balance sheet
	TotalAssets       int64
	TotalDebt         int64
	TotalCash         int64
	TotalCashPerShare float64
	DebtToEquity      float64
	CurrentRatio      float64
	QuickRatio        float64

	// Cash flow
	FreeCashflow      int64
	OperatingCashflow int64

	// Per share data
	BookValue   float64
	TrailingEps float64
	ForwardEps  float64

	// Shares
	SharesOutstanding        int64
	SharesShort              int64
	SharesShortPriorMonth    int64
	ShortRatio               float64
	ShortPercentOfFloat      float64
	HeldPercentInsiders      float64
	HeldPercentInstitutions  float64
	FloatShares              int64
	ImpliedSharesOutstanding int64

	// Dividends
	DividendRate                float64
	DividendYield               float64
	ExDividendDate              time.Time
	PayoutRatio                 float64
	FiveYearAvgDividendYield    float64
	TrailingAnnualDividendRate  float64
	TrailingAnnualDividendYield float64
	LastDividendValue           float64
	LastDividendDate            time.Time

	// 52-week data
	FiftyTwoWeekHigh     float64
	FiftyTwoWeekLow      float64
	FiftyTwoWeekChange   float64
	FiftyDayAverage      float64
	TwoHundredDayAverage float64

	// Volume
	Volume              int64
	AverageVolume       int64
	AverageVolume10days int64

	// Beta
	Beta      float64
	Beta3Year float64

	// Risk metrics
	AuditRisk             int
	BoardRisk             int
	CompensationRisk      int
	ShareHolderRightsRisk int
	OverallRisk           int

	// Dates
	MostRecentQuarter time.Time
	LastFiscalYearEnd time.Time
	NextFiscalYearEnd time.Time
	EarningsDate      time.Time

	// Fund-specific (for ETFs/Mutual Funds)
	FundFamily             string
	Category               string
	YTDReturn              float64
	ThreeYearAverageReturn float64
	FiveYearAverageReturn  float64
	TotalAssetsFund        int64

	// Raw data for additional fields
	Raw map[string]interface{}
}

// FastInfo contains quick-access company information.
type FastInfo struct {
	Symbol            string
	ShortName         string
	QuoteType         string
	Currency          string
	Exchange          string
	MarketCap         int64
	LastPrice         float64
	PreviousClose     float64
	Open              float64
	DayHigh           float64
	DayLow            float64
	Volume            int64
	FiftyTwoWeekHigh  float64
	FiftyTwoWeekLow   float64
	Timezone          string
	SharesOutstanding int64
}

// NewsItem represents a news article.
type NewsItem struct {
	UUID           string
	Title          string
	Publisher      string
	Link           string
	PublishTime    time.Time
	Type           string
	Thumbnail      *Thumbnail
	RelatedTickers []string
}

// Thumbnail represents an image thumbnail.
type Thumbnail struct {
	URL    string
	Width  int
	Height int
}

// CompanyOfficer represents an executive or board member.
type CompanyOfficer struct {
	Name             string
	Title            string
	Age              int
	YearBorn         int
	TotalPay         int64
	ExercisedValue   int64
	UnexercisedValue int64
}

// AssetProfile contains company profile information.
type AssetProfile struct {
	Address1              string
	Address2              string
	City                  string
	State                 string
	Zip                   string
	Country               string
	Phone                 string
	Fax                   string
	Website               string
	Industry              string
	Sector                string
	LongBusinessSummary   string
	FullTimeEmployees     int64
	CompanyOfficers       []CompanyOfficer
	AuditRisk             int
	BoardRisk             int
	CompensationRisk      int
	ShareHolderRightsRisk int
	OverallRisk           int
	GovernanceEpochDate   int64
	MaxAge                int
}

// SummaryProfile is a subset of AssetProfile with key company info.
type SummaryProfile struct {
	Address1            string `json:"address1"`
	City                string `json:"city"`
	State               string `json:"state"`
	Zip                 string `json:"zip"`
	Country             string `json:"country"`
	Phone               string `json:"phone"`
	Website             string `json:"website"`
	Industry            string `json:"industry"`
	Sector              string `json:"sector"`
	LongBusinessSummary string `json:"longBusinessSummary"`
	FullTimeEmployees   int64  `json:"fullTimeEmployees"`
}

// SummaryDetail contains summary pricing details.
type SummaryDetail struct {
	Currency                    string  `json:"currency"`
	DayLow                      float64 `json:"dayLow"`
	DayHigh                     float64 `json:"dayHigh"`
	FiftyTwoWeekLow             float64 `json:"fiftyTwoWeekLow"`
	FiftyTwoWeekHigh            float64 `json:"fiftyTwoWeekHigh"`
	RegularMarketPreviousClose  float64 `json:"regularMarketPreviousClose"`
	RegularMarketOpen           float64 `json:"regularMarketOpen"`
	RegularMarketVolume         int64   `json:"regularMarketVolume"`
	AverageVolume               int64   `json:"averageVolume"`
	AverageVolume10days         int64   `json:"averageVolume10days"`
	MarketCap                   int64   `json:"marketCap"`
	FiftyDayAverage             float64 `json:"fiftyDayAverage"`
	TwoHundredDayAverage        float64 `json:"twoHundredDayAverage"`
	TrailingPE                  float64 `json:"trailingPE"`
	ForwardPE                   float64 `json:"forwardPE"`
	DividendRate                float64 `json:"dividendRate"`
	DividendYield               float64 `json:"dividendYield"`
	ExDividendDate              int64   `json:"exDividendDate"`
	PayoutRatio                 float64 `json:"payoutRatio"`
	Beta                        float64 `json:"beta"`
	TrailingAnnualDividendRate  float64 `json:"trailingAnnualDividendRate"`
	TrailingAnnualDividendYield float64 `json:"trailingAnnualDividendYield"`
	Bid                         float64 `json:"bid"`
	Ask                         float64 `json:"ask"`
	BidSize                     int64   `json:"bidSize"`
	AskSize                     int64   `json:"askSize"`
	PriceHint                   int     `json:"priceHint"`
}

// Price contains current price information.
type Price struct {
	Symbol                     string  `json:"symbol"`
	ShortName                  string  `json:"shortName"`
	LongName                   string  `json:"longName"`
	Currency                   string  `json:"currency"`
	Exchange                   string  `json:"exchange"`
	ExchangeName               string  `json:"exchangeName"`
	MarketState                string  `json:"marketState"`
	QuoteType                  string  `json:"quoteType"`
	RegularMarketPrice         float64 `json:"regularMarketPrice"`
	RegularMarketChange        float64 `json:"regularMarketChange"`
	RegularMarketChangePercent float64 `json:"regularMarketChangePercent"`
	RegularMarketOpen          float64 `json:"regularMarketOpen"`
	RegularMarketDayHigh       float64 `json:"regularMarketDayHigh"`
	RegularMarketDayLow        float64 `json:"regularMarketDayLow"`
	RegularMarketVolume        int64   `json:"regularMarketVolume"`
	RegularMarketPreviousClose float64 `json:"regularMarketPreviousClose"`
	RegularMarketTime          int64   `json:"regularMarketTime"`
	PreMarketPrice             float64 `json:"preMarketPrice"`
	PreMarketChange            float64 `json:"preMarketChange"`
	PreMarketTime              int64   `json:"preMarketTime"`
	PostMarketPrice            float64 `json:"postMarketPrice"`
	PostMarketChange           float64 `json:"postMarketChange"`
	PostMarketTime             int64   `json:"postMarketTime"`
	MarketCap                  int64   `json:"marketCap"`
}

// FinancialData contains key financial metrics.
type FinancialData struct {
	CurrentPrice       float64 `json:"currentPrice"`
	TargetHighPrice    float64 `json:"targetHighPrice"`
	TargetLowPrice     float64 `json:"targetLowPrice"`
	TargetMeanPrice    float64 `json:"targetMeanPrice"`
	TargetMedianPrice  float64 `json:"targetMedianPrice"`
	RecommendationKey  string  `json:"recommendationKey"`
	RecommendationMean float64 `json:"recommendationMean"`
	NumberOfAnalysts   int64   `json:"numberOfAnalystOpinions"`
	TotalCash          int64   `json:"totalCash"`
	TotalCashPerShare  float64 `json:"totalCashPerShare"`
	Ebitda             int64   `json:"ebitda"`
	TotalDebt          int64   `json:"totalDebt"`
	QuickRatio         float64 `json:"quickRatio"`
	CurrentRatio       float64 `json:"currentRatio"`
	TotalRevenue       int64   `json:"totalRevenue"`
	DebtToEquity       float64 `json:"debtToEquity"`
	RevenuePerShare    float64 `json:"revenuePerShare"`
	ReturnOnAssets     float64 `json:"returnOnAssets"`
	ReturnOnEquity     float64 `json:"returnOnEquity"`
	GrossProfits       int64   `json:"grossProfits"`
	FreeCashflow       int64   `json:"freeCashflow"`
	OperatingCashflow  int64   `json:"operatingCashflow"`
	EarningsGrowth     float64 `json:"earningsGrowth"`
	RevenueGrowth      float64 `json:"revenueGrowth"`
	GrossMargins       float64 `json:"grossMargins"`
	EbitdaMargins      float64 `json:"ebitdaMargins"`
	OperatingMargins   float64 `json:"operatingMargins"`
	ProfitMargins      float64 `json:"profitMargins"`
}

// DefaultKeyStatistics contains key statistics.
type DefaultKeyStatistics struct {
	EnterpriseValue          int64   `json:"enterpriseValue"`
	ForwardPE                float64 `json:"forwardPE"`
	ProfitMargins            float64 `json:"profitMargins"`
	FloatShares              int64   `json:"floatShares"`
	SharesOutstanding        int64   `json:"sharesOutstanding"`
	SharesShort              int64   `json:"sharesShort"`
	SharesShortPriorMonth    int64   `json:"sharesShortPriorMonth"`
	ShortRatio               float64 `json:"shortRatio"`
	ShortPercentOfFloat      float64 `json:"shortPercentOfFloat"`
	Beta                     float64 `json:"beta"`
	ImpliedSharesOutstanding int64   `json:"impliedSharesOutstanding"`
	BookValue                float64 `json:"bookValue"`
	PriceToBook              float64 `json:"priceToBook"`
	LastFiscalYearEnd        int64   `json:"lastFiscalYearEnd"`
	NextFiscalYearEnd        int64   `json:"nextFiscalYearEnd"`
	MostRecentQuarter        int64   `json:"mostRecentQuarter"`
	EarningsQuarterlyGrowth  float64 `json:"earningsQuarterlyGrowth"`
	NetIncomeToCommon        int64   `json:"netIncomeToCommon"`
	TrailingEps              float64 `json:"trailingEps"`
	ForwardEps               float64 `json:"forwardEps"`
	PEGRatio                 float64 `json:"pegRatio"`
	LastSplitFactor          string  `json:"lastSplitFactor"`
	LastSplitDate            int64   `json:"lastSplitDate"`
	EnterpriseToRevenue      float64 `json:"enterpriseToRevenue"`
	EnterpriseToEbitda       float64 `json:"enterpriseToEbitda"`
	FiftyTwoWeekChange       float64 `json:"52WeekChange"`
	SandP52WeekChange        float64 `json:"SandP52WeekChange"`
	LastDividendValue        float64 `json:"lastDividendValue"`
	LastDividendDate         int64   `json:"lastDividendDate"`
}
