package yahoo

import (
	"context"
	"math"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/yfinance"
)

func (s *SDK) Info(ctx context.Context, req *model.TickerRecord) error {
	tickerAPI := yfinance.NewTickerWithSession(req.Symbol, s.session)
	info, err := tickerAPI.Info(ctx)
	if err != nil {
		return errors.ErrExternalAPI(err)
	}
	req.PriceHint = 2
	pow := int64(math.Pow10(int(req.PriceHint)))
	req.Type = consts.TickerTypeStock
	req.Name = info.LongName
	req.Website = info.Website
	req.Logo = info.Logo
	req.Description = info.LongBusinessSummary
	req.Currency = info.Currency
	req.MarketCap = info.MarketCap * pow
	req.TrailingPE = info.TrailingPE
	req.ForwardPE = info.ForwardPE
	req.PEGRatio = info.PEGRatio
	req.FundFamily = info.FundFamily
	req.TotalAssetsFund = info.TotalAssetsFund * pow
	req.TotalAssets = info.TotalAssets * pow
	req.CurrentRatio = info.CurrentRatio
	req.QuickRatio = info.QuickRatio
	if info.Exchange != "" {
		req.Exchange = new(model.Exchange)
		if ok := model.StockExchangeList.Match(info.Exchange, req.Exchange); !ok {
			req.Exchange.ABBR = info.Exchange
		}
	}
	switch info.QuoteType {
	case "EQUITY":
		req.QuoteType = consts.QuoteTypeEquity
	case "ETF":
		req.QuoteType = consts.QuoteTypeETF
	case "INDEX":
		req.QuoteType = consts.QuoteTypeIndex
	}
	req.Categories = make([]string, 0, 2)
	if req.QuoteType == consts.QuoteTypeETF {
		req.Categories = append(req.Categories, info.Category)
	} else {
		if info.Sector != "" {
			req.Categories = append(req.Categories, info.Sector)
		}
		if info.Industry != "" {
			req.Categories = append(req.Categories, info.Industry)
		}
		if len(req.Categories) == 0 {
			req.Categories = nil
		}
	}
	return nil
}
