package impl

import (
	"context"
	"database/sql"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/grotto"
)

func (lake *Lake) Query(stmt string, params ...grotto.Param) (*sql.Rows, error) {
	subst, err := grotto.Subst(stmt, params...)
	if err != nil {
		return nil, err
	}
	res, err := lake.db.QueryContext(context.Background(), subst)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (lake *Lake) QueryRow(stmt string, params ...grotto.Param) (*sql.Row, error) {
	subst, err := grotto.Subst(stmt, params...)
	if err != nil {
		return nil, err
	}

	lake.grotto.log(_debug, "queryrow", "stmt", stmt, "params", params, "subst", subst)

	row := lake.db.QueryRowContext(context.Background(), subst)
	if row.Err() != nil {
		return nil, row.Err()
	}
	return row, nil
}
