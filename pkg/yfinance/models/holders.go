package models

import "time"

// MajorHolders contains major holder breakdown.
type MajorHolders struct {
	InsidersPercentHeld          float64
	InstitutionsPercentHeld      float64
	InstitutionsFloatPercentHeld float64
	InstitutionsCount            int
}

// Holder represents an institutional or fund holder.
type Holder struct {
	Holder        string
	Shares        int64
	DateReported  time.Time
	PercentOut    float64
	Value         int64
	PercentChange float64
}

// InsiderTransaction represents an insider buy/sell transaction.
type InsiderTransaction struct {
	Filer           string
	Relation        string
	Date            time.Time
	TransactionType string // "Buy", "Sell", "Option Exercise"
	Shares          int64
	Value           float64
	URL             string
}

// InsiderPurchase represents insider purchase data.
type InsiderPurchase struct {
	Filer    string
	Relation string
	Date     time.Time
	Shares   int64
	Value    float64
}

// InsiderHolder represents an insider holder.
type InsiderHolder struct {
	Name                   string
	Relation               string
	URL                    string
	MostRecentTransaction  string
	TransactionDescription string
	PositionDirect         int64
	PositionIndirect       int64
	LatestTransactionDate  time.Time
}

// NetSharePurchaseActivity contains insider share purchase activity.
type NetSharePurchaseActivity struct {
	Period                   string
	NetPercentInsiderShares  float64
	NetInfoShares            int64
	TotalInsiderShares       int64
	BuyInfoShares            int64
	SellInfoShares           int64
	BuyPercentInsiderShares  float64
	SellPercentInsiderShares float64
}

// InstitutionOwnership contains institutional ownership details.
type InstitutionOwnership struct {
	OwnershipList []InstitutionalOwner
}

// InstitutionalOwner represents an institutional owner.
type InstitutionalOwner struct {
	Organization string
	PctHeld      float64
	Position     int64
	Value        int64
	ReportDate   time.Time
	PctChange    float64
}

// FundOwnership contains mutual fund ownership details.
type FundOwnership struct {
	OwnershipList []FundOwner
}

// FundOwner represents a mutual fund owner.
type FundOwner struct {
	Organization string
	PctHeld      float64
	Position     int64
	Value        int64
	ReportDate   time.Time
	PctChange    float64
}

// Sustainability contains ESG (Environmental, Social, Governance) scores.
type Sustainability struct {
	TotalESGScore           float64
	EnvironmentScore        float64
	SocialScore             float64
	GovernanceScore         float64
	PercentileESGScore      float64
	PercentileEnvironment   float64
	PercentileSocial        float64
	PercentileGovernance    float64
	HighestControversy      int
	ESGPerformance          string
	PeerGroup               string
	PeerCount               int
	PeerEsgScorePerformance map[string]float64
	RelatedControversy      []string
}

// ESGScores contains detailed ESG scoring data.
type ESGScores struct {
	TotalEsg                          float64
	EnvironmentScore                  float64
	SocialScore                       float64
	GovernanceScore                   float64
	RatingYear                        int
	RatingMonth                       int
	HighestControversy                int
	PeerCount                         int
	EsgPerformance                    string
	PeerGroup                         string
	PeerEnvironmentPerformance        map[string]float64
	PeerSocialPerformance             map[string]float64
	PeerGovernancePerformance         map[string]float64
	PeerHighestControversyPerformance map[string]float64
	PercentileTotalEsg                float64
	EnvironmentPercentile             float64
	SocialPercentile                  float64
	GovernancePercentile              float64
}
