package models

import "time"

// Recommendation represents an analyst recommendation.
type Recommendation struct {
	Date      time.Time
	Firm      string
	ToGrade   string
	FromGrade string
	Action    string
}

// RecommendationSummary contains aggregated recommendation data.
type RecommendationSummary struct {
	Period             string
	StrongBuy          int
	Buy                int
	Hold               int
	Sell               int
	StrongSell         int
	RecommendationMean float64
}

// UpgradeDowngrade represents an analyst upgrade or downgrade.
type UpgradeDowngrade struct {
	Date       time.Time
	Firm       string
	ToGrade    string
	FromGrade  string
	Action     string // "up", "down", "init", "main", "reit"
	EpochGrade int64
}

// PriceTargets contains analyst price target data.
type PriceTargets struct {
	Current          float64
	Low              float64
	High             float64
	Mean             float64
	Median           float64
	NumberOfAnalysts int
}

// RecommendationTrend contains recommendation trends over time.
type RecommendationTrend struct {
	Trend []RecommendationTrendItem
}

// RecommendationTrendItem represents recommendations for a period.
type RecommendationTrendItem struct {
	Period     string
	StrongBuy  int
	Buy        int
	Hold       int
	Sell       int
	StrongSell int
}

// AnalystInfo aggregates all analyst-related data.
type AnalystInfo struct {
	PriceTargets        *PriceTargets
	Recommendations     []Recommendation
	RecommendationTrend []RecommendationSummary
	UpgradesDowngrades  []UpgradeDowngrade
	EarningsEstimate    *EarningsEstimate
	RevenueEstimate     *RevenueEstimate
	EPSTrend            *EPSTrendData
	EPSRevisions        *EPSRevisionsData
	GrowthEstimates     *GrowthEstimates
}
