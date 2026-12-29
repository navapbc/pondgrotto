package grotto

import (
	"log/slog"

	"github.com/navapbc/pondgrotto/pkg/quack"
)

// Config
// Parameters needed for setting up a lake.
type GrottoConfig struct {
	Quack            quack.Config
	Persistent       bool
	CatalogDirectory string
	DataDirectory    string
	Logger           *slog.Logger
}

type LakeConfig struct {
	Quack quack.Config
	Name  string
	// Host             string
	// Token            string
	// Port             int
	CatalogDirectory string
	DataDirectory    string
}
