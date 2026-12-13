package grotto

import (
	"testing"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt"
	"github.com/stretchr/testify/assert"
)

func TestExecCreateTable(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())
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
	gichigami, err := g.GetLake("gichigami")
	if err != nil {
		t.Error(err)
		return
	}
	res, err := gichigami.Exec("CREATE TABLE IF NOT EXISTS schrodinger (cat TEXT);")
	if err != nil {
		t.Error(err)
		return
	}
	rows, err := res.RowsAffected()
	if err != nil {
		t.Error(err)
		return
	}
	testsupport.CleanupTempDirs(temps)
	assert.Equal(t, rows, int64(0))
}

func TestExecInsert(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())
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
	gichigami, err := g.GetLake("gichigami")
	if err != nil {
		t.Error(err)
		return
	}
	gichigami.Exec("CREATE TABLE IF NOT EXISTS schrodinger (cat TEXT);")
	res, err := gichigami.Exec("INSERT INTO schrodinger (cat) VALUES ('alice'), ('bob')")
	if err != nil {
		t.Error(err)
		return
	}
	rows, err := res.RowsAffected()
	if err != nil {
		t.Error(err)
		return
	}
	testsupport.CleanupTempDirs(temps)
	assert.Equal(t, rows, int64(2))
}
