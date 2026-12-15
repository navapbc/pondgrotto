package impl

import (
	"database/sql"
	"fmt"
	"testing"

	sq "github.com/Masterminds/squirrel"
	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt/v2"
	"github.com/stretchr/testify/assert"
)

func TestTableExists(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t)
	cfg := grotto.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Error(err)
		return
	}

	defer g.Teardown()
	defer testsupport.CleanupTempDirs(temps)

	gg, err := g.GetLake("gichigami")
	if err != nil {
		t.Error(err)
		return
	}

	res, err := gg.Exec("CREATE TABLE IF NOT EXISTS schrodinger (cat TEXT);")
	if err != nil {
		t.Error(err)
		return
	}
	rows, err := res.RowsAffected()
	if err != nil {
		t.Error(err)
		return
	}

	assert.Equal(t, rows, int64(0))

	// Now, check the table exists
	exists, err := checkExists(gg, grotto.Param{
		Type:     grotto.String,
		Value:    "schrodinger",
		Location: 1,
	})
	if err != nil {
		t.Error(err)
		return
	}

	assert.True(t, exists)

}

// This does not need to be external facing.
// This supports testing, not anything else.
func checkExists(lake *Lake, params ...grotto.Param) (bool, error) {

	rows, err := lake.Query("SELECT * FROM duckdb_tables()")
	maps, _ := rowsToMaps(rows)
	for _, m := range maps {
		lake.grotto.log(_debug, "maps", "map", m)
	}

	v := (sq.Select("count(*) > 0 AS exists").
		From("duckdb_tables()").
		Where(
			sq.Eq{"table_name": ""},
		)).PlaceholderFormat(sq.Dollar)

	sql, _, err := v.ToSql()
	if err != nil {
		return false, err
	}

	row, err := lake.QueryRow(sql, params...)
	if err != nil {
		lake.grotto.log(_debug, "row error", "error", err.Error())
		return false, err
	}
	var exists bool
	err = row.Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func rowsToMaps(rows *sql.Rows) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]any

	for rows.Next() {
		// Create a slice of any and a slice of pointers to each element
		values := make([]any, len(cols))
		valuePtrs := make([]any, len(cols))
		for i := range cols {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]any, len(cols))
		for i, col := range cols {
			val := values[i]
			// Convert []byte (common for strings/text in MySQL/Postgres) to string
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		results = append(results, rowMap)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func TestQuerySubst(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t)
	cfg := grotto.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Error(err)
		return
	}

	defer g.Teardown()
	defer testsupport.CleanupTempDirs(temps)

	gg, err := g.GetLake("gichigami")
	if err != nil {
		t.Error(err)
		return
	}

	_, err = gg.Exec(`CREATE TABLE IF NOT EXISTS event (cluster TEXT, tags JSON NOT NULL, "data" JSON)`)
	if err != nil {
		t.Error(err)
		return
	}

	for i := range 10 {
		// sql, _, err := sq.
		// 	Insert("event").
		// 	Columns("cluster", "tags", "data").
		// 	Values("", "", "").
		// 	PlaceholderFormat(sq.Dollar).
		// 	ToSql()
		// if err != nil {
		// 	t.Error(err)
		// 	return
		// }
		sql := `INSERT INTO event (cluster, tags, "data") VALUES ($1, $2, $3)`
		_, err = gg.Exec(sql,
			grotto.Param{Type: grotto.String, Value: fmt.Sprintf("cluster-%d", i), Location: 1},
			grotto.Param{Type: grotto.JSON, Value: fmt.Sprintf(`["v1", "tag-%d"]`, i), Location: 2},
			grotto.Param{Type: grotto.JSON, Value: fmt.Sprintf(`{"counter": %d}`, i), Location: 3},
		)
		if err != nil {
			t.Error(err)
			return
		}
	}

	for i := range 10 {
		sql, _, err := sq.Select("*").From("event").Where(sq.Eq{"cluster": "$x"}).
			PlaceholderFormat(sq.Dollar).
			ToSql()
		if err != nil {
			t.Error(err)
			return
		}
		row, err := gg.QueryRow(sql, grotto.Param{Type: grotto.String, Value: fmt.Sprintf("cluster-%d", i), Location: 1})
		if err != nil {
			t.Error(err)
			return
		}

		var cluster string
		var tags any
		var data any
		err = row.Scan(&cluster, &tags, &data)
		if err != nil {
			t.Error(err)
			return
		}
		t.Log("FIRST ROW", cluster, tags, data)
		assert.Equal(t, fmt.Sprintf("cluster-%d", i), cluster)
	}

	for i := range 10 {
		sql := `SELECT * FROM event WHERE ("data"->'$.counter')::INT = $1 LIMIT 1`
		row, err := gg.QueryRow(sql,
			grotto.Param{
				Type:     grotto.Int64,
				Value:    i,
				Location: 1})
		if err != nil {
			t.Error(err)
			return
		}

		var cluster string
		var tags any
		var data any
		err = row.Scan(&cluster, &tags, &data)
		if err != nil {
			t.Error(err)
			return
		}
		t.Log("SECOND ROW", cluster, tags, data)
		assert.Equal(t, fmt.Sprintf("cluster-%d", i), cluster)
	}
}
