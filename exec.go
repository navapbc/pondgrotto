package grotto

import (
	"database/sql"
	"log/slog"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/navapbc/pondgrotto/pkg/params"
)

func (lake *Lake) Exec(stmt string, ps ...params.Param) (sql.Result, error) {
	subst, err := params.Subst(stmt, ps...)
	if err != nil {
		slog.Error("subst", "err", err.Error())
		return nil, err
	}
	slog.Debug("exec", "lake", lake.Name(), "stmt", stmt)
	res, err := lake.db.Exec(subst)
	if err != nil {
		slog.Error("exec", "sql", subst)
		return nil, err
	}

	// Ducklake does not support drivers this way.
	// https://ducklake.select/docs/stable/duckdb/advanced_features/data_change_feed
	// rows, err := res.RowsAffected()
	// if err != nil {
	// 	slog.Debug("no rows affected")
	// }
	// id, err := res.LastInsertId()
	// if err != nil {
	// 	slog.Debug("no id from exec")
	// }
	// slog.Debug("result", "id", id, "rows", rows)

	return res, nil
}
