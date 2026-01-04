package usecase

import (
	usecase "github.com/bububa/elliot/internal/usecase/ticker"
)

func TickerUsecase() usecase.IUsecase {
	return usecase.Usecase()
}
