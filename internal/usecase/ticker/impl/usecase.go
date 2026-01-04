package impl

import (
	"github.com/spf13/viper"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	usecase "github.com/bububa/elliot/internal/usecase/ticker"
	"github.com/bububa/elliot/internal/usecase/ticker/impl/yahoo"
)

type Usecase struct{}

func (uc Usecase) DefaultProvider(t consts.TickerType) usecase.Provider {
	switch t {
	case consts.TickerTypeStock:
		setting := consts.TickerProvider(viper.GetInt("provider.default_stock"))
		if setting == 0 {
			setting = consts.DefaultStockProvider
		}
		return uc.MustProvider(setting)
	}
	return nil
}

func (uc Usecase) MustProvider(provider consts.TickerProvider) usecase.Provider {
	ret, err := uc.Provider(provider)
	if err != nil {
		panic(errors.ErrNotImplemented)
	}
	return ret
}

func (uc Usecase) Provider(provider consts.TickerProvider) (usecase.Provider, error) {
	switch provider {
	case consts.TickerProviderYahoo:
		return yahoo.Instance(), nil
	case consts.TickerProviderTiingo:
		return yahoo.Instance(), nil
	}
	return nil, errors.ErrNotImplemented
}

func init() {
	usecase.Setup(func() usecase.IUsecase {
		return new(Usecase)
	})
}
