package ticker

import (
	"context"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/model"
)

type Provider interface {
	Provider() consts.TickerProvider
	History(context.Context, *model.TickerRecordListRequest, *model.ListResponse[model.TickerRecord]) error
	SupportTimeWindow(*model.TickerRecordListRequest) bool
}
