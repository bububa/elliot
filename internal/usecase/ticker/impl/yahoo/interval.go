package yahoo

import (
	"math"
	"strconv"
	"time"

	"github.com/bububa/elliot/internal/entity/model"
	"github.com/bububa/elliot/pkg/strutil"
)

func (s *SDK) SupportTimeWindow(*model.TickerRecordListRequest) bool {
	return true
}

func ConvertInterval(du time.Duration) string {
	if du < 1*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Minutes())), 1)), "m")
	} else if du < 24*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours())), 1)), "h")
	} else if du < 7*24*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours()/24)), 1)), "d")
	} else if du < 30*24*time.Hour {
		return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours()/24/7)), 1)), "wk")
	}
	return strutil.StringsJoin(strconv.Itoa(max(int(math.Floor(du.Hours()/24/30)), 1)), "mo")
}
