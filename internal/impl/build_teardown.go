package impl

import (
	"database/sql"
	"strconv"
	"uuid"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/util"
)

func New(cfg grotto.Config) *Grotto {
	if cfg.Port < 1024 {
		cfg.Port = 9494
	}

	// Multiple instances need the same token
	// Otherwise, generate a random token.
	var token string
	if cfg.Token != "" {
		token = cfg.Token
	} else {
		token = uuid.NewV4().String()
	}

	g := &Grotto{
		port:       cfg.Port,
		token:      token,
		lockDir:    cfg.LockDir,
		catalogDir: cfg.CatalogDir,
		dataDir:    cfg.DataDir,
		logger:     cfg.Logger,
		lakes:      make(map[string]*Lake, 0),
	}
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

	// If a port is not defined, then use 9494
	err = g.QuackStart()

	return nil
}

const quack_start_stmt = `
CALL quack_serve('quack:localhost:{{port}}', token='{{token}}')
`

func (g *Grotto) QuackStart() error {
	// Once we build a pondgrotto, we need to launch a quack server.
	_, err := g.db.Exec(util.Replace(quack_start_stmt, map[string]string{
		"port":  strconv.Itoa(g.port),
		"token": g.token,
	}))
	if err != nil {
		return err
	}
	g.isQuacking = true
	return nil
}

const quack_stop_stmt = `
CALL quack_stop('quack:localhost:{{port}}')
`

func (g *Grotto) QuackStop() error {
	// Once we build a pondgrotto, we need to launch a quack server.
	_, err := g.db.Exec(util.Replace(quack_stop_stmt, map[string]string{
		"port": strconv.Itoa(g.port),
	}))
	if err != nil {
		return err
	}
	g.isQuacking = false
	return nil
}

func (g *Grotto) Teardown() error {
	if g.isQuacking {
		g.QuackStop()
	}
	// if the db is nil, we don't need to close it
	if g.db != nil {
		err := g.db.Close()
		return err
	}
	g.lakes = nil
	return nil
}
