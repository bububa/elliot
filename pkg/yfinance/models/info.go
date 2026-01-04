package models

import "time"

// Info 包含详尽的公司基本面、财务指标及市场数据。
type Info struct {
	// --- 基础信息 (Basic Info) ---

	// Symbol 是股票的交易代码（如 "AAPL"）。
	Symbol string
	// ShortName 是公司的简称。
	ShortName string
	// LongName 是公司的官方全称。
	LongName string
	// QuoteType 指资产类型（如 "EQUITY", "ETF", "INDEX"）。
	QuoteType string
	// Sector 是公司所属的行业板块。
	Sector string
	// Industry 是公司所属的具体细分行业。
	Industry string
	// FullTimeEmployees 是公司的全职员工人数。
	FullTimeEmployees int64
	// Website 是公司的官方网站 URL。
	Website string
	// Logo 是公司 Logo 的图片链接。
	Logo string

	// --- 公司描述与联系方式 (Company Description) ---

	// LongBusinessSummary 是公司的业务经营简述。
	LongBusinessSummary string
	// City 是总部所在城市。
	City string
	// State 是总部所在州或省份。
	State string
	// Country 是总部所在国家。
	Country string
	// Address1 是主要办公地址。
	Address1 string
	// Address2 是辅助办公地址。
	Address2 string
	// Zip 是邮政编码。
	Zip string
	// Phone 是联系电话。
	Phone string
	// Fax 是传真号码。
	Fax string

	// --- 市场数据 (Market Data) ---

	// Currency 是交易使用的货币代码（如 "USD"）。
	Currency string
	// Exchange 是交易所代码。
	Exchange string
	// ExchangeTimezone 是交易所所在时区名称。
	ExchangeTimezone string
	// MarketCap 是公司当前的总市值。
	MarketCap int64
	// EnterpriseValue 是企业价值（市值 + 债务 - 现金）。
	EnterpriseValue int64

	// --- 价格指标与分析师预测 (Price Metrics) ---

	// CurrentPrice 是当前市场交易价格。
	CurrentPrice float64
	// TargetHighPrice 是分析师预测的最高目标价。
	TargetHighPrice float64
	// TargetLowPrice 是分析师预测的最低目标价。
	TargetLowPrice float64
	// TargetMeanPrice 是分析师预测的平均目标价。
	TargetMeanPrice float64
	// TargetMedianPrice 是分析师预测的目标价中位数。
	TargetMedianPrice float64
	// RecommendationKey 是分析师的综合建议评级（如 "buy"）。
	RecommendationKey string
	// RecommendationMean 是建议评级的算术平均值。
	RecommendationMean float64
	// NumberOfAnalysts 是参与预测的分析师总数。
	NumberOfAnalysts int64

	// --- 估值比率 (Valuation Ratios) ---

	// TrailingPE 是过去 12 个月的滚动市盈率。
	TrailingPE float64
	// ForwardPE 是基于预测收益的预测市盈率。
	ForwardPE float64
	// PriceToBook 是市净率 (P/B)。
	PriceToBook float64
	// PriceToSales 是市销率 (P/S)。
	PriceToSales float64
	// EnterpriseToRevenue 是企业价值与营收的比率。
	EnterpriseToRevenue float64
	// EnterpriseToEbitda 是企业价值与 EBITDA 的比率。
	EnterpriseToEbitda float64
	// PEGRatio 是市盈率相对盈利增长比率。
	PEGRatio float64

	// --- 盈利能力 (Profitability) ---

	// ProfitMargins 是净利润率。
	ProfitMargins float64
	// GrossMargins 是毛利率。
	GrossMargins float64
	// OperatingMargins 是营业利润率。
	OperatingMargins float64
	// EbitdaMargins 是 EBITDA 利润率。
	EbitdaMargins float64

	// --- 损益数据 (Income Statement) ---

	// TotalRevenue 是总营收。
	TotalRevenue int64
	// RevenuePerShare 是每股营收。
	RevenuePerShare float64
	// RevenueGrowth 是营收同比增长率。
	RevenueGrowth float64
	// GrossProfit 是毛利润总额。
	GrossProfit int64
	// Ebitda 是税息折旧及摊销前利润。
	Ebitda int64
	// NetIncome 是归属于母公司的净利润。
	NetIncome int64
	// EarningsGrowth 是盈利同比增长率。
	EarningsGrowth float64
	// EarningsQuarterlyGrowth 是季度盈利同比增长率。
	EarningsQuarterlyGrowth float64

	// --- 资产负债情况 (Balance Sheet) ---

	// TotalAssets 是总资产。
	TotalAssets int64
	// TotalDebt 是总债务。
	TotalDebt int64
	// TotalCash 是持有现金及现金等价物总额。
	TotalCash int64
	// TotalCashPerShare 是每股持有现金。
	TotalCashPerShare float64
	// DebtToEquity 是债务权益比率。
	DebtToEquity float64
	// CurrentRatio 是流动比率。
	CurrentRatio float64
	// QuickRatio 是速动比率。
	QuickRatio float64

	// --- 现金流 (Cash Flow) ---

	// FreeCashflow 是自由现金流。
	FreeCashflow int64
	// OperatingCashflow 是经营活动现金流。
	OperatingCashflow int64

	// --- 每股指标 (Per Share Data) ---

	// BookValue 是每股账面价值。
	BookValue float64
	// TrailingEps 是过去 12 个月的滚动每股收益。
	TrailingEps float64
	// ForwardEps 是预测每股收益。
	ForwardEps float64

	// --- 股票供应与持有 (Shares) ---

	// SharesOutstanding 是当前发行在外的总股本。
	SharesOutstanding int64
	// SharesShort 是当前被做空的股数。
	SharesShort int64
	// SharesShortPriorMonth 是上个月的做空股数。
	SharesShortPriorMonth int64
	// ShortRatio 是空头补回天数（成交量/空头头寸）。
	ShortRatio float64
	// ShortPercentOfFloat 是流通股中做空股数的占比。
	ShortPercentOfFloat float64
	// HeldPercentInsiders 是内部人士持股比例。
	HeldPercentInsiders float64
	// HeldPercentInstitutions 是机构持股比例。
	HeldPercentInstitutions float64
	// FloatShares 是自由流通股数量。
	FloatShares int64
	// ImpliedSharesOutstanding 是隐含的总股本。
	ImpliedSharesOutstanding int64

	// --- 股息 (Dividends) ---

	// DividendRate 是年度股息额。
	DividendRate float64
	// DividendYield 是当前股息收益率。
	DividendYield float64
	// ExDividendDate 是除息日期。
	ExDividendDate time.Time
	// PayoutRatio 是派息率（股息占利润的比例）。
	PayoutRatio float64
	// FiveYearAvgDividendYield 是五年平均股息收益率。
	FiveYearAvgDividendYield float64
	// TrailingAnnualDividendRate 是过去 12 个月的年度股息额。
	TrailingAnnualDividendRate float64
	// TrailingAnnualDividendYield 是过去 12 个月的年度股息收益率。
	TrailingAnnualDividendYield float64
	// LastDividendValue 是最近一次发放的股息金额。
	LastDividendValue float64
	// LastDividendDate 是最近一次发放股息的日期。
	LastDividendDate time.Time

	// --- 52周价格与均线 (52-week data) ---

	// FiftyTwoWeekHigh 是 52 周内的最高价。
	FiftyTwoWeekHigh float64
	// FiftyTwoWeekLow 是 52 周内的最低价。
	FiftyTwoWeekLow float64
	// FiftyTwoWeekChange 是 52 周内的价格变动百分比。
	FiftyTwoWeekChange float64
	// FiftyDayAverage 是 50 日移动平均价。
	FiftyDayAverage float64
	// TwoHundredDayAverage 是 200 日移动平均价。
	TwoHundredDayAverage float64

	// --- 成交量 (Volume) ---

	// Volume 是当前交易日的成交量。
	Volume int64
	// AverageVolume 是日均成交量（通常为 3 个月平均）。
	AverageVolume int64
	// AverageVolume10days 是近 10 个交易日的平均成交量。
	AverageVolume10days int64

	// --- 风险系数 (Beta) ---

	// Beta 是贝塔系数（反映股票相对于市场的波动性）。
	Beta float64
	// Beta3Year 是三年期贝塔系数。
	Beta3Year float64

	// --- 治理风险评分 (Risk Metrics) ---

	// AuditRisk 是审计风险评分。
	AuditRisk int
	// BoardRisk 是董事会风险评分。
	BoardRisk int
	// CompensationRisk 是薪酬风险评分。
	CompensationRisk int
	// ShareHolderRightsRisk 是股东权益风险评分。
	ShareHolderRightsRisk int
	// OverallRisk 是综合风险评分。
	OverallRisk int

	// --- 财务与报告日期 (Dates) ---

	// MostRecentQuarter 是最近一个财报季度结束日期。
	MostRecentQuarter time.Time
	// LastFiscalYearEnd 是上一个财年结束日期。
	LastFiscalYearEnd time.Time
	// NextFiscalYearEnd 是下一个财年结束日期。
	NextFiscalYearEnd time.Time
	// EarningsDate 是预计下次财报公布的日期。
	EarningsDate time.Time

	// --- 基金/ETF 特有字段 (Fund-specific) ---

	// FundFamily 是基金所属的公司系列（如 "Vanguard"）。
	FundFamily string
	// Category 是基金的分类类别。
	Category string
	// YTDReturn 是今年以来的收益率。
	YTDReturn float64
	// ThreeYearAverageReturn 是三年平均收益率。
	ThreeYearAverageReturn float64
	// FiveYearAverageReturn 是五年平均收益率。
	FiveYearAverageReturn float64
	// TotalAssetsFund 是基金持有的总资产。
	TotalAssetsFund int64

	// --- 原始数据 (Raw) ---

	// Raw 存储 API 返回的所有原始数据，用于解析上述字段未覆盖的内容。
	Raw map[string]any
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
