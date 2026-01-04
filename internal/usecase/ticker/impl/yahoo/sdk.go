package yahoo

import (
	"sync"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/pkg/yfinance/session"
)

var (
	once sync.Once
	sdk  *SDK
)

type SDK struct {
	session *session.Session
}

func Instance() *SDK {
	once.Do(func() {
		sdk = new(SDK)
		sdk.session, _ = session.NewSession()
	})
	return sdk
}

func (s *SDK) Provider() consts.TickerProvider {
	return consts.TickerProviderYahoo
}
