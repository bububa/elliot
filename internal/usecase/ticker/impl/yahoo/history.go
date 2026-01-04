package yahoo

import (
	"context"
	"math"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/yfinance"
	yfModel "github.com/bububa/elliot/pkg/yfinance/models"
)

func (s *SDK) History(ctx context.Context, req *model.TickerRecordListRequest, ret *model.ListResponse[model.TickerRecord]) error {
	tickerAPI := yfinance.NewTickerWithSession(req.Symbol, s.session)
	chartData, err := tickerAPI.History(ctx, &yfModel.HistoryOptions{
		Start:      req.StartTime,
		End:        req.EndTime,
		Interval:   ConvertInterval(req.TimeWindow),
		AdjustOHLC: true,
	})
	if err != nil {
		return errors.ErrExternalAPI(err)
	}
	ret.List = make([]model.TickerRecord, 0, len(chartData.DataPoints))
	var (
		currency        = "USD"
		priceHint int64 = 2
		exchange  *model.Exchange
	)
	if chartData.Metadata != nil {
		currency = chartData.Metadata.Currency
	}
	pow := math.Pow10(int(priceHint))
	if chartData.Exchange != "" {
		exchange = new(model.Exchange)
		if ok := model.StockExchangeList.Match(chartData.Exchange, exchange); !ok {
			exchange.ABBR = chartData.Exchange
		}
	}
	for _, v := range chartData.DataPoints {
		ticker := model.TickerRecord{
			TickerProfile: model.TickerProfile{
				Symbol:    chartData.Symbol,
				Exchange:  exchange,
				Currency:  currency,
				PriceHint: priceHint,
				Type:      consts.TickerTypeStock,
			},
			Time:       v.Timestamp,
			TimeWindow: req.TimeWindow,
			OpenPrice:  int64(v.Open * pow),
			ClosePrice: int64(v.Close * pow),
			HighPrice:  int64(v.High * pow),
			LowPrice:   int64(v.Low * pow),
			Volume:     v.Volume,
		}
		ret.List = append(ret.List, ticker)
	}
	return nil
}
