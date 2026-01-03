package impl

import (
	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/errors"
	usecase "github.com/bububa/elliot/internal/usecase/ticker"
	"github.com/bububa/elliot/internal/usecase/ticker/impl/yahoo"
)

type Usecase struct{}

func (uc Usecase) MustProvider(provider consts.TickerProvider) usecase.Provider {
	switch provider {
	case consts.TickerProviderYahook:
		return yahoo.Instance()
	}
	panic(errors.ErrNotImplemented)
}

func (uc Usecase) Provider(provider consts.TickerProvider) (usecase.Provider, error) {
	switch provider {
	case consts.TickerProviderYahook:
		return yahoo.Instance(), nil
	}
	return nil, errors.ErrNotImplemented
}

func init() {
	usecase.Setup(func() usecase.IUsecase {
		return new(Usecase)
	})
}
