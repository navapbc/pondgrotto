package quack

// I want one memory-based database with a quack server attached.
// I only ever want one.
// And, I want it to clean up reliably.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync/atomic"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/internal/util"
)

type Quack struct {
	db         *sql.DB
	cfg        Config
	ctx        context.Context
	cancel     context.CancelFunc
	isQuacking bool
}

var theQuack *Quack
var quacking atomic.Bool

const quack_start_stmt = `
CALL quack_serve('quack:localhost:{{port}}', token='{{token}}')
`

func Open(cfg Config) (*Quack, error) {

	if quacking.Load() {
		return theQuack, nil
	} else {

		q := &Quack{}
		q.cfg = cfg

		db, err := sql.Open("duckdb", ":memory:")
		if err != nil {
			return nil, errors.New("could not open in-memory db for quack server")
		}
		q.db = db

		// Context for all quack server calls
		// Lets me cancel things as part of Close()
		ctx, cancel := context.WithCancel(context.Background())
		q.ctx = ctx
		q.cancel = cancel

		stmt, err := util.Subst(quack_start_stmt,
			util.Param{Name: "port", Type: util.Int, Value: q.cfg.Port},
			util.Param{Name: "token", Type: util.String, Value: q.cfg.Token},
		)
		if err != nil {
			return nil, errors.New("could not configure quack server")
		}
		_, err = q.db.ExecContext(ctx, stmt)
		if err != nil {
			return nil, errors.New("could not start quack server")
		}

		q.isQuacking = true
		theQuack = q

		quacking.Store(true)
		return q, nil
	}
}

const quack_stop_stmt = `
CALL quack_stop('quack:localhost')
`

func (q *Quack) Close() {
	_, err := q.db.ExecContext(q.ctx, quack_stop_stmt)
	if err != nil {
		slog.Error("could not stop quack server", "error", err.Error())
	}

	q.cancel()
	q.db.Close()
	q.db = nil
	q.isQuacking = false
	quacking.Store(false)
}
