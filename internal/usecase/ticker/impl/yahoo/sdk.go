package yahoo

import (
	"sync"

	"github.com/bububa/elliot/internal/entity/consts"
)

var (
	once sync.Once
	sdk  *SDK
)

type SDK struct{}

func Instance() *SDK {
	once.Do(func() {
		sdk = new(SDK)
	})
	return sdk
}

func (s *SDK) Provider() consts.TickerProvider {
	return consts.TickerProviderYahook
}
