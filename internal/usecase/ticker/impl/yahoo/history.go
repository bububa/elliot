package yahoo

import "github.com/bububa/elliot/internal/entity/model"

func (s *SDK) History(*model.TickerRecordListRequest, model.ListResponse[model.TickerRecord]) error {
	return nil
}
