package tiingo

import (
	"math"
	"strconv"
	"time"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/strutil"
)

func (s *SDK) SupportTimeWindow(req *model.TickerRecordListRequest) bool {
	if req.Type == consts.TickerTypeStock {
		return req.TimeWindow == 24*time.Hour || req.TimeWindow == 7*24*time.Hour || req.TimeWindow == 30*24*time.Hour || req.TimeWindow == 365*24*time.Hour
	}
	return true
}

func ConvertInterval(req *model.TickerRecordListRequest) string {
	if req.Type == consts.TickerTypeStock {
		switch req.TimeWindow {
		case 24 * time.Hour:
			return "daily"
		case 7 * 24 * time.Hour:
			return "weekly"
		case 30 * 24 * time.Hour:
			return "monthly"
		case 365 * 24 * time.Hour:
			return "annually"
		}
	}
	du := req.TimeWindow
	if du < 1*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Minutes())), 1)), "min")
	} else if du < 24*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours())), 1)), "hour")
	}
	return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours()/24)), 1)), "day")
}
