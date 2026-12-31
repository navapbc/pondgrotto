package quack

// I want one memory-based database with a quack server attached.
// I only ever want one.
// And, I want it to clean up reliably.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync/atomic"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/go-playground/validator/v10"
	"github.com/navapbc/pondgrotto/pkg/params"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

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
CALL quack_serve('quack:{{host}}:{{port}}', token = '{{token}}'{{allow_other_hostname}}{{disable_ssl_stmt}})
`

func Open(cfg Config) (*Quack, error) {

	if quacking.Load() {
		return theQuack, nil
	} else {

		err := validate.Struct(cfg)
		if err != nil {
			var validateErrs validator.ValidationErrors
			if errors.As(err, &validateErrs) {
				for _, e := range validateErrs {
					slog.Error("quack config validation failure", "field", e.Field(), "tag", e.Tag())
				}
			}
			return nil, err
		}

		q := &Quack{}
		q.cfg = cfg

		db, err := sql.Open("duckdb", ":memory:")
		if err != nil {
			return nil, errors.New("could not open in-memory db for quack server")
		}
		q.db = db

		// Possibly enable logging within the DuckDB engine
		err = duckdbLogging(q)
		if err != nil {
			return nil, err
		}

		// Load the ducklake extension
		err = duckdbExtensions(q)
		if err != nil {
			return nil, err
		}

		// Context for all quack server calls
		// Lets me cancel things as part of Close()
		ctx, cancel := context.WithCancel(context.Background())
		q.ctx = ctx
		q.cancel = cancel

		var allow_other_hostname string = ""
		if q.cfg.Host == "127.0.0.1" || q.cfg.Host == "localhost" {
			// pass
		} else {
			allow_other_hostname = ", allow_other_hostname = true"
		}

		// When running locally/containerized, we need to disable SSL.
		// TODO: run local containers with nginx and a self-signed cert.
		var disable_ssl_stmt string = ""
		if q.cfg.DisableSSL {
			disable_ssl_stmt = fmt.Sprintf(", disable_ssl = %t", q.cfg.DisableSSL)
		}

		stmt, err := params.Subst(quack_start_stmt,
			params.Param{Name: "host", Type: params.String, Value: q.cfg.Host},
			params.Param{Name: "port", Type: params.Int, Value: q.cfg.Port},
			params.Param{Name: "token", Type: params.String, Value: q.cfg.Token},
			params.Param{Name: "allow_other_hostname", Type: params.String, Value: allow_other_hostname},
			params.Param{Name: "disable_ssl_stmt", Type: params.String, Value: disable_ssl_stmt},
		)
		if err != nil {
			return nil, err
		}

		slog.Debug("quack_start", "stmt", stmt)

		_, err = q.db.Exec(stmt)
		if err != nil {
			return nil, err
		}

		q.isQuacking = true
		theQuack = q

		quacking.Store(true)
		return q, nil
	}
}

const quack_logging_stmt = `
CALL enable_logging(level = '{{level}}', storage = 'stdout');
`

func duckdbLogging(q *Quack) error {
	if slices.Contains([]string{"error", "warn", "info", "debug", "trace"}, q.cfg.LogLevel) {
		stmt, err := params.Subst(quack_logging_stmt,
			params.Param{Name: "level", Type: params.String, Value: q.cfg.LogLevel},
		)
		if err != nil {
			return err
		}
		_, err = q.db.Exec(stmt)
		if err != nil {
			return err
		}

		slog.Debug("quack db logging enabled", "stmt", stmt, "level", q.cfg.LogLevel)
	}
	return nil
}

func duckdbExtensions(q *Quack) error {
	// If we passed this value in the environment, we must want to load
	// extensions from a local source as opposed to over the net.
	if q.cfg.ExtensionsPath != "" {
		stmt, err := params.Subst(`LOAD '{{extensionsPath}}/ducklake.duckdb_extension';`,
			params.Param{Name: "extensionsPath", Type: params.String, Value: q.cfg.ExtensionsPath},
		)
		if err != nil {
			return err
		}
		_, err = q.db.Exec(stmt)
		if err != nil {
			return err
		}
	}
	return nil
}

const quack_stop_stmt = `
CALL quack_stop('quack:{{host}}')
`

func (q *Quack) Close() {
	// In some catestrophic situations, we never get to the point
	// that the entire init happened. This is bad boot sequences, etc.
	// most commonly found in local containerized testing.
	// If the DB was never initialized, exit.
	if q.db == nil {
		slog.Debug("short circuiting quack shutdown; db is nil")
		q.isQuacking = false
		quacking.Store(false)
		return
	}
	stmt, err := params.Subst(quack_stop_stmt,
		params.Param{Name: "host", Type: params.String, Value: q.cfg.Host},
	)
	if err != nil {
		slog.Error("could not substitute host in quack stop command")
	}
	slog.Debug("issuing quack_stop")
	_, err = q.db.Exec(stmt)
	if err != nil {
		slog.Error("could not stop quack server", "error", err.Error())
	}
	slog.Debug("quack stopped")

	// This sequence is important; flipping the order can lead
	// to resource leaks/things left on the stack. Unit tests
	// cover this, and make sure that no resources are leaked on multiple
	// open/close cycles.
	if q.cancel != nil {
		q.cancel()
	}
	if q.db != nil {
		q.db.Close()
	}
	q.db = nil
	q.isQuacking = false
	quacking.Store(false)
}
