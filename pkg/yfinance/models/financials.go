package models

import "time"

// FinancialStatement represents a financial statement (income, balance sheet, cash flow).
type FinancialStatement struct {
	EndDate  time.Time
	Period   string // "annual" or "quarterly"
	Currency string
	Items    map[string]float64
}

// IncomeStatement represents an income statement.
type IncomeStatement struct {
	EndDate  time.Time
	Period   string
	Currency string

	TotalRevenue  float64
	CostOfRevenue float64
	GrossProfit   float64

	OperatingExpense    float64
	ResearchDevelopment float64
	SellingGeneralAdmin float64
	OperatingIncome     float64

	InterestExpense float64
	InterestIncome  float64
	OtherIncome     float64
	PretaxIncome    float64

	IncomeTaxExpense float64
	NetIncome        float64
	NetIncomeCommon  float64

	BasicEPS             float64
	DilutedEPS           float64
	BasicAverageShares   float64
	DilutedAverageShares float64

	EBITDA                   float64
	EBIT                     float64
	DepreciationAmortization float64

	// All raw data for additional fields
	Raw map[string]interface{}
}

// BalanceSheet represents a balance sheet.
type BalanceSheet struct {
	EndDate  time.Time
	Period   string
	Currency string

	// Assets
	TotalAssets                 float64
	CurrentAssets               float64
	Cash                        float64
	ShortTermInvestments        float64
	CashAndShortTermInvestments float64
	NetReceivables              float64
	Inventory                   float64
	OtherCurrentAssets          float64

	NonCurrentAssets        float64
	PropertyPlantEquipment  float64
	AccumulatedDepreciation float64
	Goodwill                float64
	IntangibleAssets        float64
	LongTermInvestments     float64
	OtherNonCurrentAssets   float64

	// Liabilities
	TotalLiabilities           float64
	CurrentLiabilities         float64
	AccountsPayable            float64
	ShortTermDebt              float64
	CurrentPortionLongTermDebt float64
	OtherCurrentLiabilities    float64

	NonCurrentLiabilities      float64
	LongTermDebt               float64
	DeferredTaxLiabilities     float64
	OtherNonCurrentLiabilities float64

	// Equity
	TotalEquity             float64
	CommonStock             float64
	RetainedEarnings        float64
	AdditionalPaidInCapital float64
	TreasuryStock           float64
	OtherEquity             float64
	MinorityInterest        float64

	TotalDebt float64
	NetDebt   float64

	// All raw data
	Raw map[string]interface{}
}

// CashFlowStatement represents a cash flow statement.
type CashFlowStatement struct {
	EndDate  time.Time
	Period   string
	Currency string

	// Operating Activities
	OperatingCashFlow        float64
	NetIncome                float64
	DepreciationAmortization float64
	StockBasedCompensation   float64
	DeferredIncomeTax        float64
	ChangeInWorkingCapital   float64
	ChangeInReceivables      float64
	ChangeInInventory        float64
	ChangeInPayables         float64
	ChangeInOtherOperating   float64

	// Investing Activities
	InvestingCashFlow     float64
	CapitalExpenditures   float64
	Acquisitions          float64
	PurchaseOfInvestments float64
	SaleOfInvestments     float64
	OtherInvesting        float64

	// Financing Activities
	FinancingCashFlow float64
	DebtRepayment     float64
	DebtIssuance      float64
	StockRepurchase   float64
	StockIssuance     float64
	DividendsPaid     float64
	OtherFinancing    float64

	// Net Change
	NetChangeInCash float64
	BeginningCash   float64
	EndingCash      float64

	FreeCashFlow float64

	// All raw data
	Raw map[string]interface{}
}

// Earnings contains earnings data.
type Earnings struct {
	MaxAge          int
	EarningsChart   EarningsChart
	FinancialsChart FinancialsChart
}

// EarningsChart contains quarterly earnings data.
type EarningsChart struct {
	Quarterly                  []QuarterlyEarnings
	CurrentQuarterEstimate     float64
	CurrentQuarterEstimateDate string
	CurrentQuarterEstimateYear int
}

// QuarterlyEarnings represents earnings for a quarter.
type QuarterlyEarnings struct {
	Date     string
	Actual   float64
	Estimate float64
}

// FinancialsChart contains revenue and earnings trends.
type FinancialsChart struct {
	Yearly    []YearlyFinancials
	Quarterly []QuarterlyFinancials
}

// YearlyFinancials contains yearly revenue and earnings.
type YearlyFinancials struct {
	Date     int
	Revenue  float64
	Earnings float64
}

// QuarterlyFinancials contains quarterly revenue and earnings.
type QuarterlyFinancials struct {
	Date     string
	Revenue  float64
	Earnings float64
}

// EarningsDate represents an upcoming or past earnings date.
type EarningsDate struct {
	EarningsDate    time.Time
	EarningsAverage float64
	EarningsLow     float64
	EarningsHigh    float64
	RevenueAverage  float64
	RevenueLow      float64
	RevenueHigh     float64
}

// EarningsHistory contains historical earnings data.
type EarningsHistory struct {
	History []EarningsHistoryItem
}

// EarningsHistoryItem represents a single earnings report.
type EarningsHistoryItem struct {
	Quarter         time.Time
	EPSEstimate     float64
	EPSActual       float64
	EPSDifference   float64
	SurprisePercent float64
}

// EarningsTrend contains earnings estimates and trends.
type EarningsTrend struct {
	Trend []TrendItem
}

// TrendItem represents earnings trend for a period.
type TrendItem struct {
	Period           string
	EndDate          time.Time
	Growth           float64
	EarningsEstimate EarningsEstimate
	RevenueEstimate  RevenueEstimate
	EPSTrend         EPSTrendData
	EPSRevisions     EPSRevisionsData
}

// EarningsEstimate contains EPS estimates.
type EarningsEstimate struct {
	Avg              float64
	Low              float64
	High             float64
	YearAgoEps       float64
	NumberOfAnalysts int
	Growth           float64
}

// RevenueEstimate contains revenue estimates.
type RevenueEstimate struct {
	Avg              float64
	Low              float64
	High             float64
	YearAgoRevenue   float64
	NumberOfAnalysts int
	Growth           float64
}

// EPSTrendData contains EPS trend data.
type EPSTrendData struct {
	Current       float64
	SevenDaysAgo  float64
	ThirtyDaysAgo float64
	SixtyDaysAgo  float64
	NinetyDaysAgo float64
}

// EPSRevisionsData contains EPS revision counts.
type EPSRevisionsData struct {
	UpLast7Days    int
	UpLast30Days   int
	DownLast7Days  int
	DownLast30Days int
}

// GrowthEstimates contains growth rate estimates.
type GrowthEstimates struct {
	CurrentQuarter float64
	NextQuarter    float64
	CurrentYear    float64
	NextYear       float64
	NextFiveYears  float64
	PastFiveYears  float64
}

// SecFilings contains SEC filing information.
type SecFilings struct {
	Filings []SecFiling
}

// SecFiling represents a single SEC filing.
type SecFiling struct {
	Date     time.Time
	Type     string
	Title    string
	URL      string
	EdgarURL string
}

// CalendarEvents contains upcoming calendar events.
type CalendarEvents struct {
	Earnings  EarningsCalendar
	Dividends DividendCalendar
}

// EarningsCalendar contains earnings date information.
type EarningsCalendar struct {
	EarningsDate    []time.Time
	EarningsAverage float64
	EarningsLow     float64
	EarningsHigh    float64
	RevenueAverage  float64
	RevenueLow      float64
	RevenueHigh     float64
}

// DividendCalendar contains dividend date information.
type DividendCalendar struct {
	ExDividendDate time.Time
	DividendDate   time.Time
}
