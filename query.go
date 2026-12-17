package grotto

import (
	"database/sql"
	"log/slog"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/internal/util"
)

func (lake *Lake) Query(stmt string, params ...util.Param) (*sql.Rows, error) {
	subst, err := util.Subst(stmt, params...)
	if err != nil {
		return nil, err
	}
	res, err := lake.db.Query(subst)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (lake *Lake) QueryRow(stmt string, params ...util.Param) (*sql.Row, error) {
	subst, err := util.Subst(stmt, params...)
	if err != nil {
		return nil, err
	}

	slog.Debug("queryrow", "stmt", stmt, "params", params, "subst", subst)

	row := lake.db.QueryRow(subst)
	if row.Err() != nil {
		return nil, row.Err()
	}
	return row, nil
}
