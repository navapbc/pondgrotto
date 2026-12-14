package impl

import (
	"database/sql"

	"github.com/navapbc/pondgrotto/grotto"
)

func (lake *Lake) Exec(stmt string, params ...grotto.Param) (sql.Result, error) {
	subst, err := grotto.Subst(stmt, params)
	if err != nil {
		return nil, err
	}
	res, err := lake.db.Exec(subst)
	if err != nil {
		return nil, err
	}
	return res, nil
}
