package yfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/bububa/elliot/pkg/yfinance/models"
)

// Options returns available option expiration dates.
func (t *Ticker) Options(ctx context.Context) ([]time.Time, error) {
	endpoint := "/v7/finance/options/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch options: %w", err)
	}

	return t.parseOptionExpirations(data)
}

func (t *Ticker) parseOptionExpirations(data []byte) ([]time.Time, error) {
	var response struct {
		OptionChain struct {
			Result []struct {
				ExpirationDates []int64 `json:"expirationDates"`
			} `json:"result"`
			Error *models.APIError `json:"error"`
		} `json:"optionChain"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	if response.OptionChain.Error != nil {
		return nil, response.OptionChain.Error
	}

	if len(response.OptionChain.Result) == 0 {
		return nil, fmt.Errorf("no options data returned")
	}

	expirations := response.OptionChain.Result[0].ExpirationDates
	dates := make([]time.Time, len(expirations))
	for i, exp := range expirations {
		dates[i] = time.Unix(exp, 0)
	}

	return dates, nil
}

// OptionChain returns the option chain for a specific expiration date.
func (t *Ticker) OptionChain(ctx context.Context, expiration time.Time) (*models.OptionChain, error) {
	params := map[string]string{
		"date": strconv.FormatInt(expiration.Unix(), 10),
	}

	endpoint := "/v7/finance/options/" + url.PathEscape(t.Symbol)

	data, err := t.session.GetRaw(ctx, endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch option chain: %w", err)
	}

	return t.parseOptionChain(data)
}

func (t *Ticker) parseOptionChain(data []byte) (*models.OptionChain, error) {
	var response models.OptionChainRaw

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return response.ToOptionChain()
}

// AllOptions returns option chains for all expiration dates.
func (t *Ticker) AllOptions(ctx context.Context) ([]*models.OptionChain, error) {
	expirations, err := t.Options(ctx)
	if err != nil {
		return nil, err
	}

	chains := make([]*models.OptionChain, 0, len(expirations))
	for _, exp := range expirations {
		chain, err := t.OptionChain(ctx, exp)
		if err != nil {
			// Log error but continue with other expirations
			continue
		}
		chains = append(chains, chain)
	}

	return chains, nil
}

// OptionChainByStrike returns options filtered by strike price.
func (t *Ticker) OptionChainByStrike(ctx context.Context, expiration time.Time, strike float64) (*models.OptionChain, error) {
	chain, err := t.OptionChain(ctx, expiration)
	if err != nil {
		return nil, err
	}

	// Filter by strike
	filteredCalls := make([]models.Option, 0)
	filteredPuts := make([]models.Option, 0)

	for _, call := range chain.Calls {
		if call.Strike == strike {
			filteredCalls = append(filteredCalls, call)
		}
	}

	for _, put := range chain.Puts {
		if put.Strike == strike {
			filteredPuts = append(filteredPuts, put)
		}
	}

	return &models.OptionChain{
		Symbol:          chain.Symbol,
		UnderlyingPrice: chain.UnderlyingPrice,
		ExpirationDates: chain.ExpirationDates,
		Calls:           filteredCalls,
		Puts:            filteredPuts,
	}, nil
}

// NearestExpiration returns the nearest option expiration date.
func (t *Ticker) NearestExpiration(ctx context.Context) (time.Time, error) {
	expirations, err := t.Options(ctx)
	if err != nil {
		return time.Time{}, err
	}

	if len(expirations) == 0 {
		return time.Time{}, fmt.Errorf("no option expirations available")
	}

	now := time.Now()
	for _, exp := range expirations {
		if exp.After(now) {
			return exp, nil
		}
	}

	// Return the last expiration if all are in the past
	return expirations[len(expirations)-1], nil
}

// ITMCalls returns in-the-money calls for an expiration.
func (t *Ticker) ITMCalls(ctx context.Context, expiration time.Time) ([]models.Option, error) {
	chain, err := t.OptionChain(ctx, expiration)
	if err != nil {
		return nil, err
	}

	itm := make([]models.Option, 0)
	for _, call := range chain.Calls {
		if call.InTheMoney {
			itm = append(itm, call)
		}
	}

	return itm, nil
}

// ITMPuts returns in-the-money puts for an expiration.
func (t *Ticker) ITMPuts(ctx context.Context, expiration time.Time) ([]models.Option, error) {
	chain, err := t.OptionChain(ctx, expiration)
	if err != nil {
		return nil, err
	}

	itm := make([]models.Option, 0)
	for _, put := range chain.Puts {
		if put.InTheMoney {
			itm = append(itm, put)
		}
	}

	return itm, nil
}

// OTMCalls returns out-of-the-money calls for an expiration.
func (t *Ticker) OTMCalls(ctx context.Context, expiration time.Time) ([]models.Option, error) {
	chain, err := t.OptionChain(ctx, expiration)
	if err != nil {
		return nil, err
	}

	otm := make([]models.Option, 0)
	for _, call := range chain.Calls {
		if !call.InTheMoney {
			otm = append(otm, call)
		}
	}

	return otm, nil
}

// OTMPuts returns out-of-the-money puts for an expiration.
func (t *Ticker) OTMPuts(ctx context.Context, expiration time.Time) ([]models.Option, error) {
	chain, err := t.OptionChain(ctx, expiration)
	if err != nil {
		return nil, err
	}

	otm := make([]models.Option, 0)
	for _, put := range chain.Puts {
		if !put.InTheMoney {
			otm = append(otm, put)
		}
	}

	return otm, nil
}
