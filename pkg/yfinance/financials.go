package yfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/bububa/elliot/pkg/yfinance/models"
)

// IncomeStatement returns annual income statement data.
func (t *Ticker) IncomeStatement(ctx context.Context) ([]models.IncomeStatement, error) {
	return t.getIncomeStatement(ctx, "incomeStatementHistory")
}

// QuarterlyIncomeStatement returns quarterly income statement data.
func (t *Ticker) QuarterlyIncomeStatement(ctx context.Context) ([]models.IncomeStatement, error) {
	return t.getIncomeStatement(ctx, "incomeStatementHistoryQuarterly")
}

func (t *Ticker) getIncomeStatement(ctx context.Context, module string) ([]models.IncomeStatement, error) {
	params := map[string]string{
		"modules": module,
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch income statement: %w", err)
	}

	return t.parseIncomeStatement(data, module)
}

func (t *Ticker) parseIncomeStatement(data []byte, module string) ([]models.IncomeStatement, error) {
	var response struct {
		QuoteSummary struct {
			Result []map[string]json.RawMessage `json:"result"`
			Error  *models.APIError             `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no data returned")
	}

	result := response.QuoteSummary.Result[0]
	rawModule, ok := result[module]
	if !ok {
		return nil, fmt.Errorf("module %s not found", module)
	}

	var moduleData struct {
		IncomeStatementHistory []map[string]interface{} `json:"incomeStatementHistory"`
	}

	if err := json.Unmarshal(rawModule, &moduleData); err != nil {
		return nil, err
	}

	statements := make([]models.IncomeStatement, 0, len(moduleData.IncomeStatementHistory))
	for _, stmt := range moduleData.IncomeStatementHistory {
		is := models.IncomeStatement{
			Raw: stmt,
		}

		if v, ok := getNestedInt(stmt, "endDate", "raw"); ok {
			is.EndDate = time.Unix(v, 0)
		}

		// Parse all income statement fields
		if v, ok := getNestedInt(stmt, "totalRevenue", "raw"); ok {
			is.TotalRevenue = float64(v)
		}
		if v, ok := getNestedInt(stmt, "costOfRevenue", "raw"); ok {
			is.CostOfRevenue = float64(v)
		}
		if v, ok := getNestedInt(stmt, "grossProfit", "raw"); ok {
			is.GrossProfit = float64(v)
		}
		if v, ok := getNestedInt(stmt, "operatingExpenses", "raw"); ok {
			is.OperatingExpense = float64(v)
		}
		if v, ok := getNestedInt(stmt, "researchDevelopment", "raw"); ok {
			is.ResearchDevelopment = float64(v)
		}
		if v, ok := getNestedInt(stmt, "sellingGeneralAdministrative", "raw"); ok {
			is.SellingGeneralAdmin = float64(v)
		}
		if v, ok := getNestedInt(stmt, "operatingIncome", "raw"); ok {
			is.OperatingIncome = float64(v)
		}
		if v, ok := getNestedInt(stmt, "interestExpense", "raw"); ok {
			is.InterestExpense = float64(v)
		}
		if v, ok := getNestedInt(stmt, "incomeBeforeTax", "raw"); ok {
			is.PretaxIncome = float64(v)
		}
		if v, ok := getNestedInt(stmt, "incomeTaxExpense", "raw"); ok {
			is.IncomeTaxExpense = float64(v)
		}
		if v, ok := getNestedInt(stmt, "netIncome", "raw"); ok {
			is.NetIncome = float64(v)
		}
		if v, ok := getNestedInt(stmt, "netIncomeApplicableToCommonShares", "raw"); ok {
			is.NetIncomeCommon = float64(v)
		}
		if v, ok := getNestedInt(stmt, "ebitda", "raw"); ok {
			is.EBITDA = float64(v)
		}

		statements = append(statements, is)
	}

	return statements, nil
}

// BalanceSheet returns annual balance sheet data.
func (t *Ticker) BalanceSheet(ctx context.Context) ([]models.BalanceSheet, error) {
	return t.getBalanceSheet(ctx, "balanceSheetHistory")
}

// QuarterlyBalanceSheet returns quarterly balance sheet data.
func (t *Ticker) QuarterlyBalanceSheet(ctx context.Context) ([]models.BalanceSheet, error) {
	return t.getBalanceSheet(ctx, "balanceSheetHistoryQuarterly")
}

func (t *Ticker) getBalanceSheet(ctx context.Context, module string) ([]models.BalanceSheet, error) {
	params := map[string]string{
		"modules": module,
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch balance sheet: %w", err)
	}

	return t.parseBalanceSheet(data, module)
}

func (t *Ticker) parseBalanceSheet(data []byte, module string) ([]models.BalanceSheet, error) {
	var response struct {
		QuoteSummary struct {
			Result []map[string]json.RawMessage `json:"result"`
			Error  *models.APIError             `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no data returned")
	}

	result := response.QuoteSummary.Result[0]
	rawModule, ok := result[module]
	if !ok {
		return nil, fmt.Errorf("module %s not found", module)
	}

	var moduleData struct {
		BalanceSheetStatements []map[string]interface{} `json:"balanceSheetStatements"`
	}

	if err := json.Unmarshal(rawModule, &moduleData); err != nil {
		return nil, err
	}

	sheets := make([]models.BalanceSheet, 0, len(moduleData.BalanceSheetStatements))
	for _, stmt := range moduleData.BalanceSheetStatements {
		bs := models.BalanceSheet{
			Raw: stmt,
		}

		if v, ok := getNestedInt(stmt, "endDate", "raw"); ok {
			bs.EndDate = time.Unix(v, 0)
		}

		// Assets
		if v, ok := getNestedInt(stmt, "totalAssets", "raw"); ok {
			bs.TotalAssets = float64(v)
		}
		if v, ok := getNestedInt(stmt, "totalCurrentAssets", "raw"); ok {
			bs.CurrentAssets = float64(v)
		}
		if v, ok := getNestedInt(stmt, "cash", "raw"); ok {
			bs.Cash = float64(v)
		}
		if v, ok := getNestedInt(stmt, "shortTermInvestments", "raw"); ok {
			bs.ShortTermInvestments = float64(v)
		}
		if v, ok := getNestedInt(stmt, "netReceivables", "raw"); ok {
			bs.NetReceivables = float64(v)
		}
		if v, ok := getNestedInt(stmt, "inventory", "raw"); ok {
			bs.Inventory = float64(v)
		}
		if v, ok := getNestedInt(stmt, "propertyPlantEquipment", "raw"); ok {
			bs.PropertyPlantEquipment = float64(v)
		}
		if v, ok := getNestedInt(stmt, "goodWill", "raw"); ok {
			bs.Goodwill = float64(v)
		}
		if v, ok := getNestedInt(stmt, "intangibleAssets", "raw"); ok {
			bs.IntangibleAssets = float64(v)
		}
		if v, ok := getNestedInt(stmt, "longTermInvestments", "raw"); ok {
			bs.LongTermInvestments = float64(v)
		}

		// Liabilities
		if v, ok := getNestedInt(stmt, "totalLiab", "raw"); ok {
			bs.TotalLiabilities = float64(v)
		}
		if v, ok := getNestedInt(stmt, "totalCurrentLiabilities", "raw"); ok {
			bs.CurrentLiabilities = float64(v)
		}
		if v, ok := getNestedInt(stmt, "accountsPayable", "raw"); ok {
			bs.AccountsPayable = float64(v)
		}
		if v, ok := getNestedInt(stmt, "shortLongTermDebt", "raw"); ok {
			bs.ShortTermDebt = float64(v)
		}
		if v, ok := getNestedInt(stmt, "longTermDebt", "raw"); ok {
			bs.LongTermDebt = float64(v)
		}

		// Equity
		if v, ok := getNestedInt(stmt, "totalStockholderEquity", "raw"); ok {
			bs.TotalEquity = float64(v)
		}
		if v, ok := getNestedInt(stmt, "commonStock", "raw"); ok {
			bs.CommonStock = float64(v)
		}
		if v, ok := getNestedInt(stmt, "retainedEarnings", "raw"); ok {
			bs.RetainedEarnings = float64(v)
		}
		if v, ok := getNestedInt(stmt, "treasuryStock", "raw"); ok {
			bs.TreasuryStock = float64(v)
		}

		sheets = append(sheets, bs)
	}

	return sheets, nil
}

// CashFlow returns annual cash flow statement data.
func (t *Ticker) CashFlow(ctx context.Context) ([]models.CashFlowStatement, error) {
	return t.getCashFlow(ctx, "cashflowStatementHistory")
}

// QuarterlyCashFlow returns quarterly cash flow statement data.
func (t *Ticker) QuarterlyCashFlow(ctx context.Context) ([]models.CashFlowStatement, error) {
	return t.getCashFlow(ctx, "cashflowStatementHistoryQuarterly")
}

func (t *Ticker) getCashFlow(ctx context.Context, module string) ([]models.CashFlowStatement, error) {
	params := map[string]string{
		"modules": module,
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cash flow: %w", err)
	}

	return t.parseCashFlow(data, module)
}

func (t *Ticker) parseCashFlow(data []byte, module string) ([]models.CashFlowStatement, error) {
	var response struct {
		QuoteSummary struct {
			Result []map[string]json.RawMessage `json:"result"`
			Error  *models.APIError             `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no data returned")
	}

	result := response.QuoteSummary.Result[0]
	rawModule, ok := result[module]
	if !ok {
		return nil, fmt.Errorf("module %s not found", module)
	}

	var moduleData struct {
		CashflowStatements []map[string]interface{} `json:"cashflowStatements"`
	}

	if err := json.Unmarshal(rawModule, &moduleData); err != nil {
		return nil, err
	}

	statements := make([]models.CashFlowStatement, 0, len(moduleData.CashflowStatements))
	for _, stmt := range moduleData.CashflowStatements {
		cf := models.CashFlowStatement{
			Raw: stmt,
		}

		if v, ok := getNestedInt(stmt, "endDate", "raw"); ok {
			cf.EndDate = time.Unix(v, 0)
		}

		// Operating activities
		if v, ok := getNestedInt(stmt, "totalCashFromOperatingActivities", "raw"); ok {
			cf.OperatingCashFlow = float64(v)
		}
		if v, ok := getNestedInt(stmt, "netIncome", "raw"); ok {
			cf.NetIncome = float64(v)
		}
		if v, ok := getNestedInt(stmt, "depreciation", "raw"); ok {
			cf.DepreciationAmortization = float64(v)
		}
		if v, ok := getNestedInt(stmt, "changeToNetincome", "raw"); ok {
			cf.ChangeInWorkingCapital = float64(v)
		}
		if v, ok := getNestedInt(stmt, "changeToAccountReceivables", "raw"); ok {
			cf.ChangeInReceivables = float64(v)
		}
		if v, ok := getNestedInt(stmt, "changeToInventory", "raw"); ok {
			cf.ChangeInInventory = float64(v)
		}

		// Investing activities
		if v, ok := getNestedInt(stmt, "totalCashflowsFromInvestingActivities", "raw"); ok {
			cf.InvestingCashFlow = float64(v)
		}
		if v, ok := getNestedInt(stmt, "capitalExpenditures", "raw"); ok {
			cf.CapitalExpenditures = float64(v)
		}
		if v, ok := getNestedInt(stmt, "investments", "raw"); ok {
			cf.PurchaseOfInvestments = float64(v)
		}

		// Financing activities
		if v, ok := getNestedInt(stmt, "totalCashFromFinancingActivities", "raw"); ok {
			cf.FinancingCashFlow = float64(v)
		}
		if v, ok := getNestedInt(stmt, "repurchaseOfStock", "raw"); ok {
			cf.StockRepurchase = float64(v)
		}
		if v, ok := getNestedInt(stmt, "dividendsPaid", "raw"); ok {
			cf.DividendsPaid = float64(v)
		}
		if v, ok := getNestedInt(stmt, "netBorrowings", "raw"); ok {
			if v > 0 {
				cf.DebtIssuance = float64(v)
			} else {
				cf.DebtRepayment = float64(-v)
			}
		}

		// Net change
		if v, ok := getNestedInt(stmt, "changeInCash", "raw"); ok {
			cf.NetChangeInCash = float64(v)
		}

		// Free cash flow
		cf.FreeCashFlow = cf.OperatingCashFlow + cf.CapitalExpenditures

		statements = append(statements, cf)
	}

	return statements, nil
}

// Earnings returns earnings data.
func (t *Ticker) Earnings(ctx context.Context) (*models.Earnings, error) {
	params := map[string]string{
		"modules": "earnings",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch earnings: %w", err)
	}

	return t.parseEarnings(data)
}

func (t *Ticker) parseEarnings(data []byte) (*models.Earnings, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				Earnings struct {
					MaxAge        int `json:"maxAge"`
					EarningsChart struct {
						Quarterly []struct {
							Date     string  `json:"date"`
							Actual   float64 `json:"actual"`
							Estimate float64 `json:"estimate"`
						} `json:"quarterly"`
						CurrentQuarterEstimate     float64 `json:"currentQuarterEstimate"`
						CurrentQuarterEstimateDate string  `json:"currentQuarterEstimateDate"`
						CurrentQuarterEstimateYear int     `json:"currentQuarterEstimateYear"`
					} `json:"earningsChart"`
					FinancialsChart struct {
						Yearly []struct {
							Date     int   `json:"date"`
							Revenue  int64 `json:"revenue"`
							Earnings int64 `json:"earnings"`
						} `json:"yearly"`
						Quarterly []struct {
							Date     string `json:"date"`
							Revenue  int64  `json:"revenue"`
							Earnings int64  `json:"earnings"`
						} `json:"quarterly"`
					} `json:"financialsChart"`
				} `json:"earnings"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no earnings data returned")
	}

	rawEarnings := response.QuoteSummary.Result[0].Earnings
	earnings := &models.Earnings{
		MaxAge: rawEarnings.MaxAge,
	}

	// Parse earnings chart
	for _, q := range rawEarnings.EarningsChart.Quarterly {
		earnings.EarningsChart.Quarterly = append(earnings.EarningsChart.Quarterly, models.QuarterlyEarnings{
			Date:     q.Date,
			Actual:   q.Actual,
			Estimate: q.Estimate,
		})
	}
	earnings.EarningsChart.CurrentQuarterEstimate = rawEarnings.EarningsChart.CurrentQuarterEstimate
	earnings.EarningsChart.CurrentQuarterEstimateDate = rawEarnings.EarningsChart.CurrentQuarterEstimateDate
	earnings.EarningsChart.CurrentQuarterEstimateYear = rawEarnings.EarningsChart.CurrentQuarterEstimateYear

	// Parse financials chart
	for _, y := range rawEarnings.FinancialsChart.Yearly {
		earnings.FinancialsChart.Yearly = append(earnings.FinancialsChart.Yearly, models.YearlyFinancials{
			Date:     y.Date,
			Revenue:  float64(y.Revenue),
			Earnings: float64(y.Earnings),
		})
	}
	for _, q := range rawEarnings.FinancialsChart.Quarterly {
		earnings.FinancialsChart.Quarterly = append(earnings.FinancialsChart.Quarterly, models.QuarterlyFinancials{
			Date:     q.Date,
			Revenue:  float64(q.Revenue),
			Earnings: float64(q.Earnings),
		})
	}

	return earnings, nil
}

// EarningsDates returns upcoming and past earnings dates.
func (t *Ticker) EarningsDates(ctx context.Context) ([]models.EarningsDate, error) {
	params := map[string]string{
		"modules": "calendarEvents",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch earnings dates: %w", err)
	}

	return t.parseEarningsDates(data)
}

func (t *Ticker) parseEarningsDates(data []byte) ([]models.EarningsDate, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				CalendarEvents struct {
					Earnings struct {
						EarningsDate    []map[string]interface{} `json:"earningsDate"`
						EarningsAverage map[string]interface{}   `json:"earningsAverage"`
						EarningsLow     map[string]interface{}   `json:"earningsLow"`
						EarningsHigh    map[string]interface{}   `json:"earningsHigh"`
						RevenueAverage  map[string]interface{}   `json:"revenueAverage"`
						RevenueLow      map[string]interface{}   `json:"revenueLow"`
						RevenueHigh     map[string]interface{}   `json:"revenueHigh"`
					} `json:"earnings"`
				} `json:"calendarEvents"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no calendar events data returned")
	}

	events := response.QuoteSummary.Result[0].CalendarEvents.Earnings
	dates := make([]models.EarningsDate, 0)

	for _, dateMap := range events.EarningsDate {
		if rawDate, ok := dateMap["raw"].(float64); ok {
			ed := models.EarningsDate{
				EarningsDate: time.Unix(int64(rawDate), 0),
			}

			if v, ok := events.EarningsAverage["raw"].(float64); ok {
				ed.EarningsAverage = v
			}
			if v, ok := events.EarningsLow["raw"].(float64); ok {
				ed.EarningsLow = v
			}
			if v, ok := events.EarningsHigh["raw"].(float64); ok {
				ed.EarningsHigh = v
			}
			if v, ok := events.RevenueAverage["raw"].(float64); ok {
				ed.RevenueAverage = v
			}
			if v, ok := events.RevenueLow["raw"].(float64); ok {
				ed.RevenueLow = v
			}
			if v, ok := events.RevenueHigh["raw"].(float64); ok {
				ed.RevenueHigh = v
			}

			dates = append(dates, ed)
		}
	}

	return dates, nil
}

// Recommendations returns analyst recommendations.
func (t *Ticker) Recommendations(ctx context.Context) ([]models.Recommendation, error) {
	params := map[string]string{
		"modules": "upgradeDowngradeHistory",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recommendations: %w", err)
	}

	return t.parseRecommendations(data)
}

func (t *Ticker) parseRecommendations(data []byte) ([]models.Recommendation, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				UpgradeDowngradeHistory struct {
					History []struct {
						EpochGradeDate int64  `json:"epochGradeDate"`
						Firm           string `json:"firm"`
						ToGrade        string `json:"toGrade"`
						FromGrade      string `json:"fromGrade"`
						Action         string `json:"action"`
					} `json:"history"`
				} `json:"upgradeDowngradeHistory"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no recommendation data returned")
	}

	history := response.QuoteSummary.Result[0].UpgradeDowngradeHistory.History
	recommendations := make([]models.Recommendation, 0, len(history))

	for _, h := range history {
		recommendations = append(recommendations, models.Recommendation{
			Date:      time.Unix(h.EpochGradeDate, 0),
			Firm:      h.Firm,
			ToGrade:   h.ToGrade,
			FromGrade: h.FromGrade,
			Action:    h.Action,
		})
	}

	return recommendations, nil
}

// RecommendationsSummary returns aggregated recommendation summary.
func (t *Ticker) RecommendationsSummary(ctx context.Context) ([]models.RecommendationSummary, error) {
	params := map[string]string{
		"modules": "recommendationTrend",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recommendation summary: %w", err)
	}

	return t.parseRecommendationsSummary(data)
}

func (t *Ticker) parseRecommendationsSummary(data []byte) ([]models.RecommendationSummary, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				RecommendationTrend struct {
					Trend []struct {
						Period     string `json:"period"`
						StrongBuy  int    `json:"strongBuy"`
						Buy        int    `json:"buy"`
						Hold       int    `json:"hold"`
						Sell       int    `json:"sell"`
						StrongSell int    `json:"strongSell"`
					} `json:"trend"`
				} `json:"recommendationTrend"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no recommendation trend data returned")
	}

	trend := response.QuoteSummary.Result[0].RecommendationTrend.Trend
	summaries := make([]models.RecommendationSummary, 0, len(trend))

	for _, t := range trend {
		total := t.StrongBuy + t.Buy + t.Hold + t.Sell + t.StrongSell
		var mean float64
		if total > 0 {
			mean = float64(1*t.StrongBuy+2*t.Buy+3*t.Hold+4*t.Sell+5*t.StrongSell) / float64(total)
		}

		summaries = append(summaries, models.RecommendationSummary{
			Period:             t.Period,
			StrongBuy:          t.StrongBuy,
			Buy:                t.Buy,
			Hold:               t.Hold,
			Sell:               t.Sell,
			StrongSell:         t.StrongSell,
			RecommendationMean: mean,
		})
	}

	return summaries, nil
}

// AnalystPriceTargets returns analyst price targets.
func (t *Ticker) AnalystPriceTargets(ctx context.Context) (*models.PriceTargets, error) {
	params := map[string]string{
		"modules": "financialData",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch price targets: %w", err)
	}

	return t.parsePriceTargets(data)
}

func (t *Ticker) parsePriceTargets(data []byte) (*models.PriceTargets, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				FinancialData struct {
					CurrentPrice            map[string]interface{} `json:"currentPrice"`
					TargetHighPrice         map[string]interface{} `json:"targetHighPrice"`
					TargetLowPrice          map[string]interface{} `json:"targetLowPrice"`
					TargetMeanPrice         map[string]interface{} `json:"targetMeanPrice"`
					TargetMedianPrice       map[string]interface{} `json:"targetMedianPrice"`
					NumberOfAnalystOpinions map[string]interface{} `json:"numberOfAnalystOpinions"`
				} `json:"financialData"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no financial data returned")
	}

	fd := response.QuoteSummary.Result[0].FinancialData
	targets := &models.PriceTargets{}

	if v, ok := fd.CurrentPrice["raw"].(float64); ok {
		targets.Current = v
	}
	if v, ok := fd.TargetHighPrice["raw"].(float64); ok {
		targets.High = v
	}
	if v, ok := fd.TargetLowPrice["raw"].(float64); ok {
		targets.Low = v
	}
	if v, ok := fd.TargetMeanPrice["raw"].(float64); ok {
		targets.Mean = v
	}
	if v, ok := fd.TargetMedianPrice["raw"].(float64); ok {
		targets.Median = v
	}
	if v, ok := fd.NumberOfAnalystOpinions["raw"].(float64); ok {
		targets.NumberOfAnalysts = int(v)
	}

	return targets, nil
}

// getFinancialModules fetches multiple financial modules at once.
func (t *Ticker) getFinancialModules(ctx context.Context, modules []string) (map[string]json.RawMessage, error) {
	params := map[string]string{
		"modules": strings.Join(modules, ","),
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, err
	}

	var response struct {
		QuoteSummary struct {
			Result []map[string]json.RawMessage `json:"result"`
			Error  *models.APIError             `json:"error"`
		} `json:"quoteSummary"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.QuoteSummary.Error != nil {
		return nil, response.QuoteSummary.Error
	}

	if len(response.QuoteSummary.Result) == 0 {
		return nil, fmt.Errorf("no data returned")
	}

	return response.QuoteSummary.Result[0], nil
}
