package impl

import "database/sql"

func (lake *Lake) Exec(stmt string, args ...any) (sql.Result, error) {
	err := lake.Lock()
	if err != nil {
		return nil, err
	}
	res, err := lake.grotto.db.Exec(stmt, args...)
	if err != nil {
		return nil, err
	}
	err = lake.Unlock()
	if err != nil {
		return nil, err
	}
	return res, nil
}
