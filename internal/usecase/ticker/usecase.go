package ticker

import (
	"sync"

	"github.com/bububa/elliot/internal/entity/consts"
	"github.com/bububa/elliot/internal/entity/model"
)

type Provider interface {
	Provider() consts.TickerProvider
	History(*model.TickerRecordListRequest, model.ListResponse[model.TickerRecord]) error
}

type IUsecase interface {
	MustProvider(consts.TickerProvider) Provider
	Provider(consts.TickerProvider) (Provider, error)
}

type SetupFn func() IUsecase

var (
	setupFn   SetupFn
	usecase   IUsecase
	onceSetup sync.Once
	onceCase  sync.Once
)

func Setup(fn SetupFn) {
	onceSetup.Do(func() {
		setupFn = fn
	})
}

func Usecase() IUsecase {
	onceCase.Do(func() {
		usecase = setupFn()
	})
	return usecase
}
