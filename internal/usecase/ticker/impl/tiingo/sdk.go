package tiingo

import (
	"sync"

	"github.com/spf13/viper"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/pkg/tiingo"
)

var (
	once sync.Once
	sdk  *SDK
)

type SDK struct {
	session *tiingo.Client
}

func Instance() *SDK {
	once.Do(func() {
		sdk = new(SDK)
		sdk.session = tiingo.NewClient(viper.GetString("provider.ttingo.apikey"))
	})
	return sdk
}

func (s *SDK) Provider() consts.TickerProvider {
	return consts.TickerProviderTiingo
}
