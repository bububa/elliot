package models

import "time"

// OptionChain contains all options data for a symbol.
type OptionChain struct {
	Symbol          string
	UnderlyingPrice float64
	ExpirationDates []time.Time
	Calls           []Option
	Puts            []Option
}

// Option represents a single options contract.
type Option struct {
	ContractSymbol    string
	Strike            float64
	Currency          string
	LastPrice         float64
	Change            float64
	PercentChange     float64
	Volume            int64
	OpenInterest      int64
	Bid               float64
	Ask               float64
	ContractSize      string
	Expiration        time.Time
	LastTradeDate     time.Time
	ImpliedVolatility float64
	InTheMoney        bool
}

// OptionRaw represents raw option data from the API.
type OptionRaw struct {
	ContractSymbol    string  `json:"contractSymbol"`
	Strike            float64 `json:"strike"`
	Currency          string  `json:"currency"`
	LastPrice         float64 `json:"lastPrice"`
	Change            float64 `json:"change"`
	PercentChange     float64 `json:"percentChange"`
	Volume            int64   `json:"volume"`
	OpenInterest      int64   `json:"openInterest"`
	Bid               float64 `json:"bid"`
	Ask               float64 `json:"ask"`
	ContractSize      string  `json:"contractSize"`
	Expiration        int64   `json:"expiration"`
	LastTradeDate     int64   `json:"lastTradeDate"`
	ImpliedVolatility float64 `json:"impliedVolatility"`
	InTheMoney        bool    `json:"inTheMoney"`
}

// ToOption converts raw option data to Option struct.
func (r *OptionRaw) ToOption() Option {
	return Option{
		ContractSymbol:    r.ContractSymbol,
		Strike:            r.Strike,
		Currency:          r.Currency,
		LastPrice:         r.LastPrice,
		Change:            r.Change,
		PercentChange:     r.PercentChange,
		Volume:            r.Volume,
		OpenInterest:      r.OpenInterest,
		Bid:               r.Bid,
		Ask:               r.Ask,
		ContractSize:      r.ContractSize,
		Expiration:        time.Unix(r.Expiration, 0),
		LastTradeDate:     time.Unix(r.LastTradeDate, 0),
		ImpliedVolatility: r.ImpliedVolatility,
		InTheMoney:        r.InTheMoney,
	}
}

// OptionQuote contains quote information for options.
type OptionQuote struct {
	UnderlyingSymbol string    `json:"underlyingSymbol"`
	UnderlyingPrice  float64   `json:"regularMarketPrice"`
	ExpirationDates  []int64   `json:"expirationDates"`
	Strikes          []float64 `json:"strikes"`
	HasMiniOptions   bool      `json:"hasMiniOptions"`
}

// OptionChainRaw represents the raw API response for options.
type OptionChainRaw struct {
	OptionChain struct {
		Result []struct {
			UnderlyingSymbol string       `json:"underlyingSymbol"`
			ExpirationDates  []int64      `json:"expirationDates"`
			Strikes          []float64    `json:"strikes"`
			HasMiniOptions   bool         `json:"hasMiniOptions"`
			Quote            OptionQuote  `json:"quote"`
			Options          []OptionData `json:"options"`
		} `json:"result"`
		Error *APIError `json:"error"`
	} `json:"optionChain"`
}

// OptionData contains calls and puts for an expiration.
type OptionData struct {
	ExpirationDate int64       `json:"expirationDate"`
	HasMiniOptions bool        `json:"hasMiniOptions"`
	Calls          []OptionRaw `json:"calls"`
	Puts           []OptionRaw `json:"puts"`
}

// ToOptionChain converts raw option chain data to OptionChain.
func (r *OptionChainRaw) ToOptionChain() (*OptionChain, error) {
	if r.OptionChain.Error != nil {
		return nil, r.OptionChain.Error
	}

	if len(r.OptionChain.Result) == 0 {
		return nil, nil
	}

	result := r.OptionChain.Result[0]
	chain := &OptionChain{
		Symbol:          result.UnderlyingSymbol,
		UnderlyingPrice: result.Quote.UnderlyingPrice,
		ExpirationDates: make([]time.Time, len(result.ExpirationDates)),
		Calls:           make([]Option, 0),
		Puts:            make([]Option, 0),
	}

	for i, exp := range result.ExpirationDates {
		chain.ExpirationDates[i] = time.Unix(exp, 0)
	}

	for _, optData := range result.Options {
		for _, call := range optData.Calls {
			chain.Calls = append(chain.Calls, call.ToOption())
		}
		for _, put := range optData.Puts {
			chain.Puts = append(chain.Puts, put.ToOption())
		}
	}

	return chain, nil
}

// GreeksData contains options Greeks.
type GreeksData struct {
	Delta float64
	Gamma float64
	Theta float64
	Vega  float64
	Rho   float64
}
