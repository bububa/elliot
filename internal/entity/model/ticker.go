package model

import (
	"time"

	"github.com/bububa/elliot/internal/entity/consts"
)

type TickerProfile struct {
	// Symbol asset ticker/code
	Symbol string `json:"symbol,omitempty"`
	// Name asset name
	Name string `json:"name,omitempty"`
	// Webset the ticker website
	Website string `json:"website,omitempty"`
	// Categories 是公司所属的行业板块
	Categories []string `json:"categories,omitempty"`
	// Description asset description
	Description string `json:"description,omitempty"`
	// Logo 是公司 Logo 的图片链接。
	Logo string `json:"logo,omitempty"`
	// Exchange exchange
	Exchange *Exchange `json:"exchange,omitempty"`
	// MarketCap 是公司当前的总市值。
	MarketCap int64 `json:"market_cap,omitempty"`
	// TrailingPE 是过去 12 个月的滚动市盈率。
	TrailingPE float64 `json:"trailing_pe,omitempty"`
	// ForwardPE 是基于预测收益的预测市盈率。
	ForwardPE float64 `json:"forward_pe,omitempty"`
	// PEGRatio 是市盈率相对盈利增长比率。
	PEGRatio float64 `json:"peg_ratio,omitempty"`

	// TotalAssets 是总资产。
	TotalAssets int64
	// CurrentRatio 是流动比率。
	CurrentRatio float64
	// QuickRatio 是速动比率。
	QuickRatio float64

	// FundFamily 是基金所属的公司系列（如 "Vanguard"）。
	FundFamily string
	// TotalAssetsFund 是基金持有的总资产。
	TotalAssetsFund int64

	// Currency string code for currency of stock.
	Currency string `json:"currency,omitempty"`
	// PriceHint price unit precision
	PriceHint int64 `json:"price_hint,omitempty"`
	// QuoteType 指资产类型（如 "EQUITY", "ETF", "INDEX"）。
	QuoteType consts.QuoteType `json:"quote_type,omitempty"`
	// Type ticker type
	Type consts.TickerType `json:"type,omitempty"`
}

type TickerRecord struct {
	TickerProfile
	// Time is record time
	Time time.Time `json:"time,omitzero"`
	// TimeWindow is record time duration 5m/15m/1h/4h/1d/30d, etc.
	TimeWindow time.Duration `json:"time_window,omitempty"`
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
	// Dividen d: anual dividend rate.
	Dividend float64 `json:"dividen,omitempty"`
	// Yield y: anual dividend yield.
	Yield float64 `json:"yield,omitempty"`
	// -1 when change is < $0, 0 when change is = $0, 1 when change is > $0.
	Direction int `json:"direction,omitempty"`
}

type TickerRecordListRequest struct {
	Pagination
	StartTime  time.Time         `form:"start_time" json:"start_time,omitzero"`
	EndTime    time.Time         `form:"start_time" json:"end_time,omitzero"`
	TimeWindow time.Duration     `form:"time_window" json:"time_window,omitempty"`
	Symbol     string            `form:"symbol" json:"symbol,omitempty"`
	Type       consts.TickerType `form:"type" json:"type,omitempty"`
}
