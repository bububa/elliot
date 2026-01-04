package ticker

import (
	"sync"

	"github.com/bububa/elliot/internal/entity/consts"
)

type IUsecase interface {
	DefaultProvider(consts.TickerType) Provider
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
