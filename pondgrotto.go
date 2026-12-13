package pondgrotto

import (
	"github.com/navapbc/pondgrotto/internal/grotto"
	"github.com/navapbc/pondgrotto/models"
)

func New(cfg models.Config) grotto.GrottoPond {
	return grotto.New(cfg)
}
