package pondgrotto

import "github.com/navapbc/pondgrotto/internal/grotto"

func New(cfg grotto.Config) grotto.GrottoPond {
	return grotto.New(cfg)
}
