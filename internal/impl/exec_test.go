package impl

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
	temps := testsupport.MakeTempDirs([]string{"cat", "data"})
	log := slogt.New(t, slogt.JSON())
	cfg := grotto.Config{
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
	_, err = gichigami.Exec("INSERT INTO schrodinger (cat) VALUES ('alice'), ('bob')")
	if err != nil {
		t.Error(err)
		return
	}

	row, err := gichigami.QueryRow("select count(*) from schrodinger;")
	var count int64
	row.Scan(&count)

	//testsupport.CleanupTempDirs(temps)
	assert.Equal(t, count, int64(2))
}

func TestExecInsertSubst(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"cat", "data"})
	log := slogt.New(t, slogt.JSON())
	cfg := grotto.Config{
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
	_, err = gichigami.Exec("CREATE TABLE IF NOT EXISTS {{table}} (cat TEXT);",
		grotto.Param{
			Type:  grotto.String,
			Value: "phi",
			Name:  "table",
		})
	if err != nil {
		t.Error(err)
		return
	}
	_, err = gichigami.Exec("INSERT INTO {{table}} (cat) VALUES ('alice'), ('bob')",
		grotto.Param{
			Type:  grotto.String,
			Value: "phi",
			Name:  "table",
		})

	row, err := gichigami.QueryRow("select count(*) from {{table}};",
		grotto.Param{
			Type:  grotto.String,
			Value: "phi",
			Name:  "table",
		})
	var count int64
	row.Scan(&count)

	//testsupport.CleanupTempDirs(temps)
	assert.Equal(t, count, int64(2))
}
