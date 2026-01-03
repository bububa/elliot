package model

import "time"

type TickerRecord struct {
	AssetProfile
	// Time is record time
	Time time.Time `json:"time,omitzero"`
	// Duration is record time duration 5m/15m/1h/4h/1d/30d, etc.
	Duration time.Duration `json:"duration,omitempty"`
	// Change c6: change real time.
	Change int64 `json:"change,omitempty"`
	// ChangePercent k2: percent change real time.
	ChangePercent float64 `json:"change_percent,omitempty"`
	// OpenPrice o: market open price.
	OpenPrice int64 `json:"open_price,omitempty"`
	// LowPrice g: day's low.
	LowPrice int64 `json:"low_price,omitempty"`
	// HighPrice  h: day's high.
	HighPrice int64 `json:"high_price,omitempty"`
	// ClosePrice c: market close price.
	ClosePrice int64 `json:"close_price,omitempty"`
	// Volume v: volume.
	Volume int64 `json:"volume,omitempty"`
	// PE r2: P/E ration real time.
	PE float64 `json:"PE,omitempty"`
	// Dividen d: anual dividend rate.
	Dividend float64 `json:"dividen,omitempty"`
	// Yield y: anual dividend yield.
	Yield float64 `json:"yield,omitempty"`
	// MarketCap j3: market cap real time.
	MarketCap string `json:"market_cap,omitempty"`
	// Currency string code for currency of stock.
	Currency string `json:"currency,omitempty"`
	// -1 when change is < $0, 0 when change is = $0, 1 when change is > $0.
	Direction int `json:"direction,omitempty"`
	// Precision price unit precision
	Precision int64 `json:"precision,omitempty"`
}

type TickerRecordListRequest struct {
	Pagination
	StartTime time.Time     `form:"start_time" json:"start_time,omitzero"`
	EndTime   time.Time     `form:"start_time" json:"end_time,omitzero"`
	Duration  time.Duration `form:"duration" json:"duration,omitempty"`
	Ticker    string        `form:"ticker" json:"ticker,omitempty"`
}
