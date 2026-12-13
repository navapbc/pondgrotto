package pondgrotto

import (
	g "github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/grotto"
)

func New(cfg g.Config) grotto.GrottoPond {
	return grotto.New(cfg)
}
