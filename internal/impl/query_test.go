package impl

import (
	"testing"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt/v2"
	"github.com/stretchr/testify/assert"
)

func TestTableExists(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t)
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

	log.Info("testing")

	defer g.Teardown()
	defer testsupport.CleanupTempDirs(temps)

	gichigami, err := g.GetLake("gichi")
	if err != nil {
		t.Error(err)
		return
	}

	err = gichigami.Use()
	if err != nil {
		t.Error(err)
		return
	}
	defer gichigami.Release()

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

	assert.Equal(t, rows, int64(0))

	// Now, check the table exists
	exists, err := gichigami.CheckExists("schrodinger")
	if err != nil {
		t.Error(err)
		return
	}

	assert.True(t, exists)

}
