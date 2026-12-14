package pondgrotto

import (
	g "github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/impl"
)

type PondGrotto = impl.PondGrotto
type Lake = impl.Lake

// CheckExists(string) (bool, error)
// Exec(string, ...any) (sql.Result, error)
// QueryRow(string, ...any) (*sql.Row, error)
// Query(string, ...any) (*sql.Rows, error)

func New(cfg g.Config) PondGrotto {
	return impl.New(cfg)
}
