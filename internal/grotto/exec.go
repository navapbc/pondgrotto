package grotto

import "database/sql"

func (lake *Lake) Exec(stmt string) (sql.Result, error) {
	err := lake.Lock()
	if err != nil {
		return nil, err
	}
	res, err := lake.grotto.db.Exec(stmt)
	if err != nil {
		return nil, err
	}
	err = lake.Unlock()
	if err != nil {
		return nil, err
	}
	return res, nil
}
