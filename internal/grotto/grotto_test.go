package grotto

import (
	"testing"

	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/navapbc/pondgrotto/models"
	"github.com/neilotoole/slogt"
	"github.com/stretchr/testify/assert"
)

func TestBuildSucceeds(t *testing.T) {
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())
	cfg := models.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Log(err)
	}
	// time.Sleep(50 * time.Second)
	g.Teardown()
	testsupport.CleanupTempDirs(temps)

	assert.True(t,
		(err == nil),
		"should succeed when the port is not in use",
	)

}
