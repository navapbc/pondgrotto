package testing

import (
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/navapbc/pondgrotto/pkg/grotto"
	"github.com/navapbc/pondgrotto/pkg/quack"
	"github.com/stretchr/testify/assert"
	"go.uber.org/goleak"
)

func TestLake(t *testing.T) {
	defer goleak.VerifyNone(t)
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	qcfg := quack.Config{
		Host:       "localhost",
		Port:       9494,
		Token:      "mysterious-token-mysterious-token-mysterious-token",
		DisableSSL: true,
		Serve:      true,
	}

	os.MkdirAll("/tmp/grotto/catalog", 0755)
	os.MkdirAll("/tmp/grotto/data", 0755)

	cfg := grotto.GrottoConfig{
		Quack:            qcfg,
		CatalogDirectory: "/tmp/grotto/catalog",
		DataDirectory:    "/tmp/grotto/data",
	}
	g, err := grotto.Open(cfg)
	if err != nil {
		t.Error(err)
		return
	}
	gg, err := g.NewLake("gichigami")
	e, err := g.NewLake("erie")
	assert.NotNil(t, gg)
	assert.NotNil(t, e)
	assert.Equal(t, "erie", e.Name())
	assert.Equal(t, "gichigami", gg.Name())

	// Close everything.
	g.Close()
}

func TestManyAttachDetach(t *testing.T) {
	defer goleak.VerifyNone(t)
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	qcfg := quack.Config{
		Host:       "localhost",
		Port:       9494,
		Token:      "mysterious-token-mysterious-token-mysterious-token",
		DisableSSL: true,
		Serve:      true,
	}

	os.MkdirAll("/tmp/grotto/catalog", 0755)
	os.MkdirAll("/tmp/grotto/data", 0755)

	cfg := grotto.GrottoConfig{
		Quack:            qcfg,
		CatalogDirectory: "/tmp/grotto/catalog",
		DataDirectory:    "/tmp/grotto/data",
	}
	g, err := grotto.Open(cfg)
	if err != nil {
		t.Error(err)
		return
	}

	// If I create 100 lakes, things go sideways.
	// This is probably because of RAM/connection issues
	// with the Quack server. That suggests there are a limit
	// to how many simultaneous connections can be sustained.
	for range 20 {
		name := cleanAlphanumeric(uuid.NewV7().String())
		lk, err := g.NewLake(name)
		if err != nil {
			t.Error(err)
			return
		}
		assert.Equal(t, name, lk.Name())

		err = lk.Attach()
		if err != nil {
			t.Error(err)
			return
		}
		time.Sleep(100 * time.Millisecond)
		err = lk.Detach()
		if err != nil {
			t.Error(err)
			return
		}
		slog.Debug("here")
	}

	// Should close all of the lakes
	g.Close()
}

func cleanAlphanumeric(s string) string {
	return strings.Map(func(r rune) rune {
		// if unicode.IsLetter(r) || unicode.IsNumber(r)
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		// Drop the character
		return -1
	}, s)
}

func TestInsert(t *testing.T) {
	defer goleak.VerifyNone(t)
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	qcfg := quack.Config{
		Host:       "localhost",
		Port:       9494,
		Token:      "mysterious-token-mysterious-token-mysterious-token",
		DisableSSL: true,
		Serve:      true,
	}

	os.MkdirAll("/tmp/grotto/catalog", 0755)
	os.MkdirAll("/tmp/grotto/data", 0755)

	cfg := grotto.GrottoConfig{
		Quack:            qcfg,
		CatalogDirectory: "/tmp/grotto/catalog",
		DataDirectory:    "/tmp/grotto/data",
	}
	g, err := grotto.Open(cfg)
	if err != nil {
		t.Error(err)
		return
	}
	gg, err := g.NewLake("gichigami")
	assert.Equal(t, "gichigami", gg.Name())

	_, err = gg.Exec("CREATE TABLE IF NOT EXISTS puppers (name TEXT, color TEXT)")
	if err != nil {
		t.Error(err)
		return
	}

	_, err = gg.Exec("INSERT INTO puppers (name, color) VALUES ('sammy', 'toasty')")
	if err != nil {
		t.Error(err)
		return
	}

	rows, err := gg.Query("SELECT * FROM puppers")
	if err != nil {
		t.Error(err)
		return
	}
	for rows.Next() {
		var name string
		var color string
		rows.Scan(&name, &color)
		slog.Debug("row", "name", name, "color", color)
	}

	// Close everything.
	g.Close()
}
