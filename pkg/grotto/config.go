package grotto

import "log/slog"

// Config
// Parameters needed for setting up a lake.
type GrottoConfig struct {
	Port             int
	Persistent       bool
	CatalogDirectory string
	DataDirectory    string
	Logger           *slog.Logger
	Token            string
}

type LakeConfig struct {
	Name             string
	Token            string
	Port             int
	CatalogDirectory string
	DataDirectory    string
}
