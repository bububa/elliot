package tiingo

import (
	"context"
	"strings"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/strutil"
	"github.com/bububa/elliot/pkg/tiingo"
)

func (s *SDK) Info(ctx context.Context, req *model.TickerRecord) error {
	switch req.Type {
	case consts.TickerTypeStock:
		var info tiingo.TickerMetadata
		if err := s.session.GetTickerMetadata(ctx, req.Symbol, &info); err != nil {
			return errors.ErrExternalAPI(err)
		}
		req.PriceHint = 2
		req.Type = consts.TickerTypeStock
		req.Name = info.Name
		if info.Exchange != "" {
			req.Exchange = new(model.Exchange)
			if ok := model.StockExchangeList.Match(info.Exchange, req.Exchange); !ok {
				req.Exchange.ABBR = info.Exchange
			}
		}
		req.Description = info.Description
	case consts.TickerTypeCrypto:
		var info tiingo.CryptoMetadata
		if err := s.session.GetCryptoMetadata(ctx, strings.ToLower(strutil.StringsJoin(req.Symbol, "USD")), &info); err != nil {
			return errors.ErrExternalAPI(err)
		}
		req.PriceHint = 2
		req.Type = consts.TickerTypeStock
		req.Name = info.Name
		req.Description = info.Description
	}
	return nil
}
