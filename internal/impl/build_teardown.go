package impl

import (
	"context"
	"database/sql"
	"log/slog"
	"strconv"
	"sync"
	"uuid"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/util"
)

var TheGrotto *Grotto
var theOneGrotto sync.Once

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
	var g *Grotto

	theOneGrotto.Do(func() {
		// create a db to hang connections off of
		db, err := sql.Open("duckdb", ":memory:")
		if err != nil {
			slog.Error("could not open in-memory db for grotto")
			panic("grotto: " + g.uuid)
		}
		g = &Grotto{
			uuid:       uuid.NewV7().String(),
			port:       cfg.Port,
			token:      token,
			lockDir:    cfg.LockDir,
			catalogDir: cfg.CatalogDir,
			dataDir:    cfg.DataDir,
			logger:     cfg.Logger,
		}
		g.db = db
		ctx, cancel := context.WithCancel(context.Background())
		g.ctx = ctx
		g.cancel = cancel

		TheGrotto = g
		slog.Debug("new grotto", "uuid", g.uuid)
	})

	directories(g)

	if !g.isQuacking {
		g.sem.Lock()
		err := g.QuackStart()
		defer g.sem.Unlock()
		if err != nil {
			slog.Error("could not start quacking")
			panic(err)
		}
	}
	return TheGrotto
}

func directories(g *Grotto) error {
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
	return nil
}

func (g *Grotto) Build() error {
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
	g.logger.Info("started quacking", "uuid", g.uuid)
	return nil
}

const quack_stop_stmt = `
CALL quack_stop('quack:localhost:{{port}}')
`

func (g *Grotto) QuackStop() error {
	if g.isQuacking {
		// Once we build a pondgrotto, we need to launch a quack server.
		_, err := g.db.ExecContext(context.Background(), util.Replace(quack_stop_stmt, map[string]string{
			"port": strconv.Itoa(g.port),
		}))
		if err != nil {
			return err
		}
		g.isQuacking = false
		g.logger.Info("stopped quacking", "uuid", g.uuid)
	}
	return nil
}

func (g *Grotto) Teardown() error {
	g.sem.Lock()
	defer g.sem.Unlock()

	g.lakes.Range(func(n any, l any) bool {
		lake, ok := l.(*Lake)
		if !ok {
			slog.Error("could not unmarshal lake")
			return false
		}
		if lake.db != nil {
			slog.Debug("closing db for lake", "name", lake.name, "uuid", lake.uuid)
			lake.cancel()
			lake.db.Close()
		}
		return true
	})

	if g.isQuacking {
		err := g.QuackStop()
		if err != nil {
			slog.Error("could not stop quacking")
			return err
		}
		slog.Debug("done quacking", "uuid", g.uuid)
	}

	// if the db is nil, we don't need to close it
	if g.db != nil {
		slog.Debug("closing grotto", "uuid", g.uuid)
		g.cancel()
		err := g.db.Close()
		if err != nil {
			slog.Debug("could not close the grotto!")
			return err
		}
	}

	g.lakes.Range(func(n any, l any) bool {
		slog.Debug("deleting lake address", "name", n.(string), "uuid", l.(*Lake).uuid)
		g.lakes.Delete(n)
		return true
	})

	return nil
}
