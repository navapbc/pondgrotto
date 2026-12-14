package impl

import "database/sql"

func (lake *Lake) Query(stmt string, args ...any) (*sql.Rows, error) {
	err := lake.Lock()
	if err != nil {
		return nil, err
	}
	res, err := lake.grotto.db.Query(stmt, args...)
	if err != nil {
		return nil, err
	}
	err = lake.Unlock()
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (lake *Lake) QueryRow(stmt string, args ...any) (*sql.Row, error) {
	err := lake.Lock()
	if err != nil {
		return nil, err
	}
	row := lake.grotto.db.QueryRow(stmt, args...)
	if row.Err() != nil {
		return nil, row.Err()
	}
	err = lake.Unlock()
	if err != nil {
		return nil, err
	}
	return row, nil
}
