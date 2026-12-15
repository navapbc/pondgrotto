package grotto

import "log/slog"

// Config
// Parameters needed for setting up a lake.
type Config struct {
	Port       int
	LockDir    string
	CatalogDir string
	DataDir    string
	Logger     *slog.Logger
	Token      string
}
