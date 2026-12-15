package impl

import (
	"database/sql"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/grotto"
)

func (lake *Lake) Exec(stmt string, params ...grotto.Param) (sql.Result, error) {
	subst, err := grotto.Subst(stmt, params)
	if err != nil {
		return nil, err
	}

	lake.grotto.log(_debug, "exec", "stmt", stmt, "params", params, "subst", subst)

	res, err := lake.db.Exec(subst)
	if err != nil {
		return nil, err
	}
	return res, nil
}
