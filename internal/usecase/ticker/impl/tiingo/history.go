package tiingo

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/strutil"
	"github.com/bububa/elliot/pkg/tiingo"
)

func (s *SDK) History(ctx context.Context, req *model.TickerRecordListRequest, ret *model.ListResponse[model.TickerRecord]) error {
	if !s.SupportTimeWindow(req) {
		return errors.ErrBadRequest(fmt.Sprintf("tiingo does not support time window: %s", req.TimeWindow.String()), nil)
	}
	switch req.Type {
	case consts.TickerTypeStock:
		priceReq := tiingo.PriceHistoryRequest{
			StartDate:    req.StartTime,
			EndDate:      req.EndTime,
			ResampleFreq: ConvertInterval(req),
		}
		prices, err := s.session.GetDailyPrices(ctx, req.Symbol, &priceReq)
		if err != nil {
			return errors.ErrExternalAPI(err)
		}
		ret.List = make([]model.TickerRecord, 0, len(prices))
		var (
			currency        = "USD"
			priceHint int64 = 2
		)
		pow := math.Pow10(int(priceHint))
		for _, v := range prices {
			ticker := model.TickerRecord{
				TickerProfile: model.TickerProfile{
					Symbol:    req.Symbol,
					Currency:  currency,
					PriceHint: priceHint,
					Type:      consts.TickerTypeStock,
				},
				Time:       v.Date.Time(),
				TimeWindow: req.TimeWindow,
				OpenPrice:  int64(v.Open * pow),
				ClosePrice: int64(v.Close * pow),
				HighPrice:  int64(v.High * pow),
				LowPrice:   int64(v.Low * pow),
				Volume:     v.Volume,
			}
			ret.List = append(ret.List, ticker)
		}
	case consts.TickerTypeCrypto:
		priceReq := tiingo.CryptoPriceHistoryRequest{
			StartDate:    req.StartTime,
			EndDate:      req.EndTime,
			ResampleFreq: ConvertInterval(req),
		}
		tickets, err := s.session.GetCryptoPrices(ctx, strings.ToLower(strutil.StringsJoin(req.Symbol, "usd")), &priceReq)
		if err != nil {
			return errors.ErrExternalAPI(err)
		}
		if len(tickets) == 0 {
			return nil
		}
		ret.List = make([]model.TickerRecord, 0, len(tickets[0].PriceData))
		var (
			currency        = "USD"
			priceHint int64 = 2
		)
		pow := math.Pow10(int(priceHint))
		for _, v := range tickets[0].PriceData {
			ticker := model.TickerRecord{
				TickerProfile: model.TickerProfile{
					Symbol:    req.Symbol,
					Currency:  currency,
					PriceHint: priceHint,
					Type:      consts.TickerTypeStock,
				},
				Time:       v.Date.Time(),
				TimeWindow: req.TimeWindow,
				OpenPrice:  int64(v.Open * pow),
				ClosePrice: int64(v.Close * pow),
				HighPrice:  int64(v.High * pow),
				LowPrice:   int64(v.Low * pow),
				Volume:     v.Volume,
			}
			ret.List = append(ret.List, ticker)
		}
	}
	return nil
}
