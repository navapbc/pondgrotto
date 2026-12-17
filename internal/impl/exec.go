package impl

import (
	"database/sql"
	"log/slog"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/grotto"
)

func (lake *Lake) Exec(stmt string, params ...grotto.Param) (sql.Result, error) {
	lake.sem.Lock()
	defer lake.sem.Unlock()

	subst, err := grotto.Subst(stmt, params...)
	if err != nil {
		slog.Error("subst", "err", err.Error())
		return nil, err
	}
	res, err := lake.db.Exec(subst)
	if err != nil {
		slog.Error("exec", "sql", subst)
		return nil, err
	}
	return res, nil
}
