package grotto

import "log/slog"

// Config
// Parameters needed for setting up a lake.
type Config struct {
	Port             int
	CatalogDirectory string
	DataDirectory    string
	Logger           *slog.Logger
	Token            string
}
