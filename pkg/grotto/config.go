package grotto

import (
	"log/slog"

	"github.com/navapbc/pondgrotto/internal/quack"
)

// Config
// Parameters needed for setting up a lake.
type GrottoConfig struct {
	Quacker          quack.Config
	Port             int
	Persistent       bool
	CatalogDirectory string
	DataDirectory    string
	Logger           *slog.Logger
	Token            string
}

type LakeConfig struct {
	Name             string
	Host             string
	Token            string
	Port             int
	CatalogDirectory string
	DataDirectory    string
}
