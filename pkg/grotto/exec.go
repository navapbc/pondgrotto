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
		slog.Error("subst error", "stmt", stmt, "ps", ps, "err", err.Error())
		return nil, err
	}
	slog.Debug("exec to execute", "lake", lake.Name(), "stmt", stmt, "ps", ps)

	// Parallel writes from within a single process/host can run into each-other
	lake.mu.Lock()
	defer lake.mu.Unlock()
	res, err := lake.db.Exec(subst)
	if err != nil {
		slog.Error("exec error", "sql", subst)
		return nil, err
	}

	return res, nil
}
