package grotto

import (
	"database/sql"
	"log/slog"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/pkg/params"
)

func (lake *Lake) Query(stmt string, ps ...params.Param) (*sql.Rows, error) {
	subst, err := params.Subst(stmt, ps...)
	if err != nil {
		return nil, err
	}
	res, err := lake.db.Query(subst)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (lake *Lake) QueryRow(stmt string, ps ...params.Param) (*sql.Row, error) {
	subst, err := params.Subst(stmt, ps...)
	if err != nil {
		return nil, err
	}

	slog.Debug("queryrow", "stmt", stmt, "params", ps, "subst", subst)

	row := lake.db.QueryRow(subst)
	if row.Err() != nil {
		return nil, row.Err()
	}
	return row, nil
}
