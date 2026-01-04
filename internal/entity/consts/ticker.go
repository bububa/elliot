package consts

type TickerProvider int

const (
	TickerProviderYahoo  TickerProvider = 1
	TickerProviderTiingo TickerProvider = 2
	DefaultStockProvider                = TickerProviderYahoo
)

type TickerType int

const (
	// TickerTypeStock stock asset
	TickerTypeStock TickerType = 1
	// TickerTypeCrypto crypto asset
	TickerTypeCrypto TickerType = 2
	// TickerTypeFund fund asset
	TickerTypeFund TickerType = 3
)

type QuoteType int

const (
	QuoteTypeEquity QuoteType = 1
	QuoteTypeETF    QuoteType = 2
	QuoteTypeIndex  QuoteType = 3
)
