package impl

import (
	sq "github.com/Masterminds/squirrel"
)

// const exists_query = `
// SELECT COUNT(*) > 0 AS table_exists
// FROM duckdb_tables()
// WHERE table_name = 'your_table_name'
//   AND schema_name = 'main';
// `

func (lake *Lake) CheckExists(tableName string) (bool, error) {
	v := (sq.Select("count(*) > 0 as exists").
		From("duckdb_tables()").
		Where(sq.And{
			sq.Eq{
				"table_name":  tableName,
				"schema_name": "main",
			},
		}))

	sql, args, err := v.ToSql()
	if err != nil {
		return false, err
	}

	lake.grotto.log(_debug, "CheckExists", "sql", sql, "args", args)

	row, err := lake.QueryRow(sql, args...)
	if err != nil {
		return false, err
	}
	var exists bool
	err = row.Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
