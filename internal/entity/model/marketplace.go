package model

import (
	"strings"

	"github.com/bububa/elliot/internal/entity/consts"
)

type Exchange struct {
	// Name exchange name
	Name string `json:"name,omitempty"`
	// ABBR Abbreviation
	ABBR string `json:"abrv,omitempty"`
	// MIC 市场识别码
	MIC string `json:"mic,omitempty"`
	// Suffix ticker suffix
	Suffix string `json:"suffix,omitempty"`
	// Nation
	Nation consts.Alpha3 `json:"nation,omitempty"`
}

type ExchangeSlice []Exchange

func (l ExchangeSlice) Match(req string, ret *Exchange) bool {
	req = strings.ToUpper(req)
	for _, v := range l {
		switch req {
		case v.MIC:
			*ret = v
			return true
		case v.ABBR:
			*ret = v
			return true
		}
	}
	return false
}

var StockExchangeList ExchangeSlice = []Exchange{
	{
		Name:   "Nasdaq Stock Market",
		ABBR:   "NASDAQ",
		MIC:    "XNAS",
		Nation: consts.USA,
	}, {
		Name:   "New York Stock Exchange",
		ABBR:   "NYSE",
		MIC:    "XNYS",
		Nation: consts.USA,
	}, {
		Name:   "Shanghai Stock Exchange",
		ABBR:   "SSE",
		MIC:    "XSHG",
		Suffix: ".SS",
		Nation: consts.CHN,
	}, {
		Name:   "Shenzhen Stock Exchange",
		ABBR:   "SZSE",
		MIC:    "XSHE",
		Suffix: ".SZ",
		Nation: consts.CHN,
	}, {
		Name:   "Hong Kong Stock Exchange",
		ABBR:   "HKEX",
		MIC:    "XHKG",
		Suffix: ".HK",
		Nation: consts.HKG,
	}, {
		Name:   "Taiwan Stock Exchange",
		ABBR:   "TWSE",
		MIC:    "XTAI",
		Suffix: ".TW",
		Nation: consts.TWN,
	}, {
		Name:   "Tokyo Stock Exchange",
		ABBR:   "TSE",
		MIC:    "XTKO",
		Suffix: ".T",
		Nation: consts.JPN,
	}, {
		Name:   "London Stock Exchange",
		ABBR:   "LSE",
		MIC:    "XLON",
		Suffix: ".L",
		Nation: consts.GBR,
	}, {
		Name:   "Frankfurt Stock Exchange",
		ABBR:   "FRA",
		MIC:    "XFRA",
		Suffix: ".F",
		Nation: consts.DEU,
	}, {
		Name:   "Deutsche Börse (XETRA)",
		ABBR:   "XETR",
		MIC:    "XETR",
		Suffix: ".DE",
		Nation: consts.DEU,
	}, {
		Name:   "Euronext Paris",
		ABBR:   "Euronext",
		MIC:    "XPAR",
		Suffix: ".PA",
		Nation: consts.FRA,
	}, {
		Name:   "Korea Exchange",
		ABBR:   "KRX",
		MIC:    "XKR",
		Suffix: ".KS",
		Nation: consts.KOR,
	}, {
		Name:   "National Stock Exchange of India",
		ABBR:   "NSE",
		MIC:    "XNSE",
		Suffix: ".NS",
		Nation: consts.IND,
	}, {
		Name:   "Toronto Stock Exchange",
		ABBR:   "TSX",
		MIC:    "XTSE",
		Suffix: ".TO",
		Nation: consts.CAN,
	}, {
		Name:   "Australian Securities Exchange",
		ABBR:   "ASX",
		MIC:    "XASX",
		Suffix: ".AX",
		Nation: consts.AUS,
	}, {
		Name:   "Singapore Exchange",
		ABBR:   "SGX",
		MIC:    "XSES",
		Suffix: ".SI",
		Nation: consts.SGP,
	},
}
