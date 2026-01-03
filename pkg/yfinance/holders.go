package yfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/bububa/elliot/pkg/yfinance/models"
)

// MajorHolders returns major holder breakdown.
func (t *Ticker) MajorHolders(ctx context.Context) (*models.MajorHolders, error) {
	params := map[string]string{
		"modules": "majorHoldersBreakdown",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch major holders: %w", err)
	}

	return t.parseMajorHolders(data)
}

func (t *Ticker) parseMajorHolders(data []byte) (*models.MajorHolders, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				MajorHoldersBreakdown struct {
					InsidersPercentHeld          map[string]interface{} `json:"insidersPercentHeld"`
					InstitutionsPercentHeld      map[string]interface{} `json:"institutionsPercentHeld"`
					InstitutionsFloatPercentHeld map[string]interface{} `json:"institutionsFloatPercentHeld"`
					InstitutionsCount            map[string]interface{} `json:"institutionsCount"`
				} `json:"majorHoldersBreakdown"`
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
		return nil, fmt.Errorf("no major holders data returned")
	}

	mhb := response.QuoteSummary.Result[0].MajorHoldersBreakdown
	holders := &models.MajorHolders{}

	if v, ok := mhb.InsidersPercentHeld["raw"].(float64); ok {
		holders.InsidersPercentHeld = v
	}
	if v, ok := mhb.InstitutionsPercentHeld["raw"].(float64); ok {
		holders.InstitutionsPercentHeld = v
	}
	if v, ok := mhb.InstitutionsFloatPercentHeld["raw"].(float64); ok {
		holders.InstitutionsFloatPercentHeld = v
	}
	if v, ok := mhb.InstitutionsCount["raw"].(float64); ok {
		holders.InstitutionsCount = int(v)
	}

	return holders, nil
}

// InstitutionalHolders returns institutional holders.
func (t *Ticker) InstitutionalHolders(ctx context.Context) ([]models.Holder, error) {
	params := map[string]string{
		"modules": "institutionOwnership",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch institutional holders: %w", err)
	}

	return t.parseInstitutionalHolders(data)
}

func (t *Ticker) parseInstitutionalHolders(data []byte) ([]models.Holder, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				InstitutionOwnership struct {
					OwnershipList []struct {
						Organization string                 `json:"organization"`
						PctHeld      map[string]interface{} `json:"pctHeld"`
						Position     map[string]interface{} `json:"position"`
						Value        map[string]interface{} `json:"value"`
						ReportDate   map[string]interface{} `json:"reportDate"`
						PctChange    map[string]interface{} `json:"pctChange"`
					} `json:"ownershipList"`
				} `json:"institutionOwnership"`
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
		return nil, fmt.Errorf("no institutional ownership data returned")
	}

	ownershipList := response.QuoteSummary.Result[0].InstitutionOwnership.OwnershipList
	holders := make([]models.Holder, 0, len(ownershipList))

	for _, o := range ownershipList {
		holder := models.Holder{
			Holder: o.Organization,
		}

		if v, ok := o.PctHeld["raw"].(float64); ok {
			holder.PercentOut = v
		}
		if v, ok := o.Position["raw"].(float64); ok {
			holder.Shares = int64(v)
		}
		if v, ok := o.Value["raw"].(float64); ok {
			holder.Value = int64(v)
		}
		if v, ok := o.ReportDate["raw"].(float64); ok {
			holder.DateReported = time.Unix(int64(v), 0)
		}
		if v, ok := o.PctChange["raw"].(float64); ok {
			holder.PercentChange = v
		}

		holders = append(holders, holder)
	}

	return holders, nil
}

// MutualFundHolders returns mutual fund holders.
func (t *Ticker) MutualFundHolders(ctx context.Context) ([]models.Holder, error) {
	params := map[string]string{
		"modules": "fundOwnership",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch mutual fund holders: %w", err)
	}

	return t.parseMutualFundHolders(data)
}

func (t *Ticker) parseMutualFundHolders(data []byte) ([]models.Holder, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				FundOwnership struct {
					OwnershipList []struct {
						Organization string                 `json:"organization"`
						PctHeld      map[string]interface{} `json:"pctHeld"`
						Position     map[string]interface{} `json:"position"`
						Value        map[string]interface{} `json:"value"`
						ReportDate   map[string]interface{} `json:"reportDate"`
						PctChange    map[string]interface{} `json:"pctChange"`
					} `json:"ownershipList"`
				} `json:"fundOwnership"`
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
		return nil, fmt.Errorf("no fund ownership data returned")
	}

	ownershipList := response.QuoteSummary.Result[0].FundOwnership.OwnershipList
	holders := make([]models.Holder, 0, len(ownershipList))

	for _, o := range ownershipList {
		holder := models.Holder{
			Holder: o.Organization,
		}

		if v, ok := o.PctHeld["raw"].(float64); ok {
			holder.PercentOut = v
		}
		if v, ok := o.Position["raw"].(float64); ok {
			holder.Shares = int64(v)
		}
		if v, ok := o.Value["raw"].(float64); ok {
			holder.Value = int64(v)
		}
		if v, ok := o.ReportDate["raw"].(float64); ok {
			holder.DateReported = time.Unix(int64(v), 0)
		}
		if v, ok := o.PctChange["raw"].(float64); ok {
			holder.PercentChange = v
		}

		holders = append(holders, holder)
	}

	return holders, nil
}

// InsiderTransactions returns insider transactions.
func (t *Ticker) InsiderTransactions(ctx context.Context) ([]models.InsiderTransaction, error) {
	params := map[string]string{
		"modules": "insiderTransactions",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch insider transactions: %w", err)
	}

	return t.parseInsiderTransactions(data)
}

func (t *Ticker) parseInsiderTransactions(data []byte) ([]models.InsiderTransaction, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				InsiderTransactions struct {
					Transactions []struct {
						FilerName       string                 `json:"filerName"`
						FilerRelation   string                 `json:"filerRelation"`
						TransactionText string                 `json:"transactionText"`
						MoneyText       string                 `json:"moneyText"`
						Ownership       string                 `json:"ownership"`
						StartDate       map[string]interface{} `json:"startDate"`
						Value           map[string]interface{} `json:"value"`
						Shares          map[string]interface{} `json:"shares"`
						FilerURL        string                 `json:"filerUrl"`
					} `json:"transactions"`
				} `json:"insiderTransactions"`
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
		return nil, fmt.Errorf("no insider transactions data returned")
	}

	transactions := response.QuoteSummary.Result[0].InsiderTransactions.Transactions
	results := make([]models.InsiderTransaction, 0, len(transactions))

	for _, tx := range transactions {
		it := models.InsiderTransaction{
			Filer:           tx.FilerName,
			Relation:        tx.FilerRelation,
			TransactionType: tx.TransactionText,
			URL:             tx.FilerURL,
		}

		if v, ok := tx.StartDate["raw"].(float64); ok {
			it.Date = time.Unix(int64(v), 0)
		}
		if v, ok := tx.Value["raw"].(float64); ok {
			it.Value = v
		}
		if v, ok := tx.Shares["raw"].(float64); ok {
			it.Shares = int64(v)
		}

		results = append(results, it)
	}

	return results, nil
}

// InsiderHolders returns insider holders.
func (t *Ticker) InsiderHolders(ctx context.Context) ([]models.InsiderHolder, error) {
	params := map[string]string{
		"modules": "insiderHolders",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch insider holders: %w", err)
	}

	return t.parseInsiderHolders(data)
}

func (t *Ticker) parseInsiderHolders(data []byte) ([]models.InsiderHolder, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				InsiderHolders struct {
					Holders []struct {
						Name                   string                 `json:"name"`
						Relation               string                 `json:"relation"`
						URL                    string                 `json:"url"`
						TransactionDescription string                 `json:"transactionDescription"`
						LatestTransDate        map[string]interface{} `json:"latestTransDate"`
						PositionDirect         map[string]interface{} `json:"positionDirect"`
						PositionIndirect       map[string]interface{} `json:"positionIndirect"`
					} `json:"holders"`
				} `json:"insiderHolders"`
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
		return nil, fmt.Errorf("no insider holders data returned")
	}

	holdersList := response.QuoteSummary.Result[0].InsiderHolders.Holders
	holders := make([]models.InsiderHolder, 0, len(holdersList))

	for _, h := range holdersList {
		holder := models.InsiderHolder{
			Name:                   h.Name,
			Relation:               h.Relation,
			URL:                    h.URL,
			TransactionDescription: h.TransactionDescription,
		}

		if v, ok := h.LatestTransDate["raw"].(float64); ok {
			holder.LatestTransactionDate = time.Unix(int64(v), 0)
		}
		if v, ok := h.PositionDirect["raw"].(float64); ok {
			holder.PositionDirect = int64(v)
		}
		if v, ok := h.PositionIndirect["raw"].(float64); ok {
			holder.PositionIndirect = int64(v)
		}

		holders = append(holders, holder)
	}

	return holders, nil
}

// Sustainability returns ESG sustainability data.
func (t *Ticker) Sustainability(ctx context.Context) (*models.Sustainability, error) {
	params := map[string]string{
		"modules": "esgScores",
	}

	endpoint := "/v10/finance/quoteSummary/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sustainability data: %w", err)
	}

	return t.parseSustainability(data)
}

func (t *Ticker) parseSustainability(data []byte) (*models.Sustainability, error) {
	var response struct {
		QuoteSummary struct {
			Result []struct {
				EsgScores struct {
					TotalEsg           map[string]interface{} `json:"totalEsg"`
					EnvironmentScore   map[string]interface{} `json:"environmentScore"`
					SocialScore        map[string]interface{} `json:"socialScore"`
					GovernanceScore    map[string]interface{} `json:"governanceScore"`
					HighestControversy int                    `json:"highestControversy"`
					EsgPerformance     string                 `json:"esgPerformance"`
					PeerGroup          string                 `json:"peerGroup"`
					PeerCount          int                    `json:"peerCount"`
					PercentileTotalEsg map[string]interface{} `json:"percentile"`
				} `json:"esgScores"`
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
		return nil, fmt.Errorf("no ESG scores data returned")
	}

	esg := response.QuoteSummary.Result[0].EsgScores
	sustainability := &models.Sustainability{
		HighestControversy: esg.HighestControversy,
		ESGPerformance:     esg.EsgPerformance,
		PeerGroup:          esg.PeerGroup,
		PeerCount:          esg.PeerCount,
	}

	if v, ok := esg.TotalEsg["raw"].(float64); ok {
		sustainability.TotalESGScore = v
	}
	if v, ok := esg.EnvironmentScore["raw"].(float64); ok {
		sustainability.EnvironmentScore = v
	}
	if v, ok := esg.SocialScore["raw"].(float64); ok {
		sustainability.SocialScore = v
	}
	if v, ok := esg.GovernanceScore["raw"].(float64); ok {
		sustainability.GovernanceScore = v
	}
	if v, ok := esg.PercentileTotalEsg["raw"].(float64); ok {
		sustainability.PercentileESGScore = v
	}

	return sustainability, nil
}
