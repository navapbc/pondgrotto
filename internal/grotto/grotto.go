package grotto

import (
	"database/sql"
	"uuid"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/util"
)

// Only allow one grotto per application/memory space
// var singleton *Grotto

func New(cfg grotto.Config) *Grotto {
	// if singleton != nil {
	// 	return singleton
	// }

	g := &Grotto{
		port:       cfg.Port,
		token:      uuid.NewV4().String(),
		lockDir:    cfg.LockDir,
		catalogDir: cfg.CatalogDir,
		dataDir:    cfg.DataDir,
	}
	// singleton = g
	// return singleton
	return g
}

func (g *Grotto) Build() error {
	// Make sure the data paths exist
	ex, err := util.PathExists(g.catalogDir)
	if err != nil || !ex {
		return err
	}
	ex, err = util.PathExists(g.dataDir)
	if err != nil || !ex {
		return err
	}
	// Is the lockDir available?
	// This is non-negotiable.
	ex, err = util.PathExists(g.lockDir)
	if err != nil || !ex {
		return err
	}

	// create a db to hang connections off of
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		return err
	}
	g.db = db

	return nil
}

func (g *Grotto) Teardown() error {
	// if the db is nil, we don't need to close it
	if g.db != nil {
		err := g.db.Close()
		return err
	}
	g.lakes = nil
	return nil
}

func (g *Grotto) log(lvl logLevel, msg string, args ...any) {
	if g.logger != nil {
		switch lvl {
		case _debug:
			g.logger.Debug("pondgrotto: "+msg, args...)
		case _info:
			g.logger.Info("pondgrotto: "+msg, args...)
		case _warn:
			g.logger.Warn("pondgrotto: "+msg, args...)
		case _error:
			g.logger.Error("pondgrotto: "+msg, args...)
		default:
			g.logger.Debug("pondgrotto: "+msg, args...)
		}
	}
}
