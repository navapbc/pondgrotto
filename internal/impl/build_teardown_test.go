package impl

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt"
	"github.com/stretchr/testify/assert"
	"go.uber.org/goleak"
)

func TestBuildSucceeds(t *testing.T) {
	defer goleak.VerifyNone(t)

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
		t.Log(err)
	}
	g.Teardown()
	testsupport.CleanupTempDirs(temps)
	assert.True(t,
		(err == nil),
		"should succeed when the port is not in use",
	)
}

var LogLevel slog.LevelVar

func TestParallelBuilds(t *testing.T) {
	defer goleak.VerifyNone(t)
	LogLevel.Set(slog.LevelInfo)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: &LogLevel,
	}))
	slog.SetDefault(logger)
	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	cfg := grotto.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     slog.Default(),
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Log(err)
	}

	fun := func(n int, wg *sync.WaitGroup, g *Grotto) func() {
		return func() {
			slog.Debug("hi", "wg", wg)
			defer wg.Done()
			g.GetLake(fmt.Sprintf("g%d", n))
		}
	}

	var wg sync.WaitGroup
	const funs = 50
	wg.Add(funs)
	for n := range funs {
		go fun(n, &wg, g)()
	}
	wg.Wait()
	g.Teardown()

	testsupport.CleanupTempDirs(temps)
}
