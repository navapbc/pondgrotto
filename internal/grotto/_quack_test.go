package grotto

import (
	"database/sql"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
)

func TestQuack(t *testing.T) {
	cfg := GrottoConfig{
		Port: 12345,
	}
	g := New(cfg)
	// build does a quackInit.
	// this test needs to sneak around the back.
	// err := g.Build()
	// if err != nil {
	// 	t.Error(err)
	// }
	g.db, _ = sql.Open("duckdb", ":memory:")
	defer g.Teardown()
	err := quackInit(g)
	if err != nil {
		t.Error(err)
	}
}
