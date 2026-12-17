package pondgrotto

import (
	"testing"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt"
)

func TestPondGrotto(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t)
	cfg := grotto.Config{
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	pg := New(cfg)
	err := pg.Teardown()
	if err != nil {
		t.Error(err)
	}
	testsupport.CleanupTempDirs(temps)
}

func TestBuildLake(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())

	cfg := grotto.Config{
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	pg := New(cfg)
	err := pg.Build()
	if err != nil {
		t.Error(err)
		return
	}
	lake, err := pg.GetLake("gichigami")
	if err != nil {
		t.Error(err)
		return
	}
	t.Log("got lake", lake.Name())

	// err = lake.Use()
	// if err != nil {
	// 	t.Error(err)
	// 	return
	// }

	err = pg.Teardown()
	if err != nil {
		t.Error(err)
	}
	testsupport.CleanupTempDirs(temps)
}
