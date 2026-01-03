package model

type AssetType int

const (
	// AssetTypeStock stock asset
	AssetTypeStock AssetType = 1
	// AssetTypeCrypto crypto asset
	AssetTypeCrypto AssetType = 2
	// AssetTypeFund fund asset
	AssetTypeFund AssetType = 3
)

type AssetProfile struct {
	// Ticker asset ticker/code
	Ticker string `json:"ticker,omitempty"`
	// Name asset name
	Name string `json:"name,omitempty"`
	// Description asset description
	Description string `json:"description,omitempty"`
	// Exchange exchange
	Exchange string `json:"exchange,omitempty"`
	// Type asset type
	Type AssetType `json:"type,omitempty"`
}
