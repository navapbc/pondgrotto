package grotto

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/pkg/params"
)

type Lake struct {
	cfg        LakeConfig
	db         *sql.DB
	isAttached atomic.Bool
	mu         sync.Mutex
}

func OpenLake(cfg LakeConfig) (*Lake, error) {
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		return nil, err
	}

	cfg.Name = cleanAlphanumeric(cfg.Name)
	lake := &Lake{
		cfg: cfg,
		db:  db,
	}
	lake.isAttached.Store(false)
	return lake, nil
}

func cleanAlphanumeric(s string) string {
	return strings.Map(func(r rune) rune {
		// if unicode.IsLetter(r) || unicode.IsNumber(r)
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		// Drop the character
		return -1
	}, s)
}

const attach_quack_stmt string = `
	ATTACH IF NOT EXISTS 'quack:{{host}}:{{port}}' AS quack_{{lake}} (
		TOKEN '{{token}}'{{disable_ssl_stmt}}
	);
`

const remote_persistent_lake_stmt string = `
	ATTACH IF NOT EXISTS 'ducklake:{{catalogDirectory}}/{{lake}}.ducklake' AS lake_{{lake}} (
		DATA_PATH '{{dataDirectory}}'
	)
`

func (lake *Lake) Attach() error {
	if lake.isAttached.Load() {
		return nil
	}

	// When running locally/containerized, we need to disable SSL.
	// TODO: run local containers with nginx and a self-signed cert.
	var disable_ssl_stmt string = ""
	if lake.cfg.Quack.DisableSSL {
		disable_ssl_stmt = fmt.Sprintf(", DISABLE_SSL %t", lake.cfg.Quack.DisableSSL)
	}

	// First, attach to the quack server
	stmt, err := params.Subst(attach_quack_stmt,
		params.Param{Name: "host", Type: params.String, Value: lake.cfg.Quack.Host},
		params.Param{Name: "token", Type: params.String, Value: lake.cfg.Quack.Token},
		params.Param{Name: "port", Type: params.Int, Value: lake.cfg.Quack.Port},
		params.Param{Name: "lake", Type: params.String, Value: lake.cfg.Name},
		params.Param{Name: "disable_ssl_stmt", Type: params.String, Value: disable_ssl_stmt},
	)
	if err != nil {
		return err
	}

	slog.Debug("attach quack statement", "stmt", stmt)

	_, err = lake.db.Exec(stmt)
	if err != nil {
		return err
	}

	// Then, issue a CONNECT, which routes all traffic to the quack server
	_, err = lake.db.Exec(`CONNECT quack_` + lake.cfg.Name)
	if err != nil {
		return err
	}

	// Finally, attach to the remote lake.
	stmt, err = params.Subst(remote_persistent_lake_stmt,
		params.Param{Name: "catalogDirectory", Type: params.String, Value: lake.cfg.CatalogDirectory},
		params.Param{Name: "dataDirectory", Type: params.String, Value: lake.cfg.DataDirectory},
		params.Param{Name: "lake", Type: params.String, Value: lake.cfg.Name},
	)
	if err != nil {
		return err
	}
	slog.Debug("attach lake statement", "stmt", stmt)
	_, err = lake.db.Exec(stmt)
	if err != nil {
		return err
	}

	// Now, use that lake.
	_, err = lake.db.Exec(`USE lake_` + lake.cfg.Name)
	if err != nil {
		return err
	}

	// Store that we are attached.
	// If this lake gets reused, we return the already attached lake.
	lake.isAttached.Store(true)
	slog.Debug("attached", "lake", lake.cfg.Name)
	return nil
}

func (lake *Lake) Detach() error {
	if !lake.isAttached.Load() {
		return nil
	}

	// Switch to in-memory
	_, err := lake.db.Exec(`USE memory`)
	if err != nil {
		return err
	}

	// This is in reverse order of setup.
	// First, we detach from the remote lakehouse
	stmt, err := params.Subst(`DETACH lake_{{lake}}`,
		params.Param{Name: "lake", Type: params.String, Value: lake.cfg.Name},
	)
	if err != nil {
		return err
	}
	slog.Debug("detach from lake statement", "stmt", stmt)
	_, err = lake.db.Exec(stmt)
	if err != nil {
		return err
	}

	// Then, we disconnect from the remote Quack server
	// This stops routing all SQL to the remote.
	slog.Debug("Disconnecting.")
	_, err = lake.db.Exec("DISCONNECT")
	if err != nil {
		return err
	}

	// Finally, we DETACH from the quack. This ends the connection.
	stmt, err = params.Subst(`DETACH quack_{{lake}}`,
		params.Param{Name: "lake", Type: params.String, Value: lake.cfg.Name},
	)
	if err != nil {
		return err
	}

	slog.Debug("Detaching from quack")
	slog.Debug("detach from quack server statement", "stmt", stmt)
	_, err = lake.db.Exec(stmt)
	if err != nil {
		return err
	}

	// We are no longer attached.
	lake.isAttached.Store(false)
	slog.Debug("detached", "lake", lake.cfg.Name)
	return err
}

func (lake *Lake) Close() error {
	// if the lake is attached, first detach
	if lake.isAttached.Load() {
		slog.Debug("detaching", "lake", lake.cfg.Name)
		err := lake.Detach()
		if err != nil {
			return err
		}
	}

	// If the DB is not nil, close it.
	if lake.db != nil {
		slog.Debug("closing", "lake", lake.cfg.Name)
		err := lake.db.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (lake *Lake) Name() string {
	return lake.cfg.Name
}
