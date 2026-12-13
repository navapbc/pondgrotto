package pondgrotto

import (
	g "github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/impl"
)

type PondGrotto impl.PondGrotto
type Lake impl.Lake

func New(cfg g.Config) PondGrotto {
	return impl.New(cfg)
}
