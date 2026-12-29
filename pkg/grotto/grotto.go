package grotto

import (
	"fmt"
	"log/slog"
	"os"
	"path"
	"sync"
	"uuid"

	"github.com/navapbc/pondgrotto/internal/quack"
)

type Grotto struct {
	q     *quack.Quack
	cfg   GrottoConfig
	lakes sync.Map
}

func Open(cfg GrottoConfig) (*Grotto, error) {
	// The quack package presents a singleton interface.
	// Therefore, I am guaranteed only one quack server.
	// This means I can have multiple Grottos.

	// TODO: validate the values here.
	// Don't trust the user.
	qcfg := quack.Config{
		Host:  cfg.Quacker.Host,
		Token: cfg.Quacker.Token,
		Port:  cfg.Quacker.Port,
	}
	q, err := quack.Open(qcfg)
	if err != nil {
		return nil, err
	}

	// TODO: This should not be part of a production library
	// We always want a persistent store.
	if !cfg.Persistent {
		tmp := os.TempDir()
		grottoDir := uuid.NewV4().String()
		if len(cfg.CatalogDirectory) < 1 {
			cfg.CatalogDirectory = path.Join(tmp, "grotto", grottoDir, "catalog")
			cfg.DataDirectory = path.Join(tmp, "grotto", grottoDir, "data")
			slog.Debug("non-persistent directories", "catalog", cfg.CatalogDirectory, "data", cfg.DataDirectory)
		}
	}

	// TODO: Possibly also not part of production
	os.MkdirAll(cfg.CatalogDirectory, 0755)
	os.MkdirAll(cfg.DataDirectory, 0755)

	g := &Grotto{
		q:   q,
		cfg: cfg,
	}
	return g, nil
}

func (g *Grotto) NewLake(name string) (*Lake, error) {
	// Only open one lake of each name.
	if found, ok := g.lakes.Load(name); ok {
		return found.(*Lake), nil
	}

	lakeDirectory := path.Join(g.cfg.DataDirectory, name)
	if g.cfg.Persistent {
		os.MkdirAll(lakeDirectory, 0755)
	}
	// Otherwise, build a new lake
	cfg := LakeConfig{
		Name:             name,
		Token:            g.cfg.Token,
		Port:             g.cfg.Port,
		CatalogDirectory: g.cfg.CatalogDirectory,
		DataDirectory:    lakeDirectory,
	}
	new, err := OpenLake(cfg)
	if err != nil {
		return nil, err
	}
	// Connect that lake to the quack server.
	err = new.Attach()
	if err != nil {
		return nil, err
	}

	g.lakes.Store(name, new)

	return new, nil
}

func (g *Grotto) Close() error {
	var err error
	err = nil

	// Disconnect all of the lakes, and close their databases
	g.lakes.Range(func(k any, v any) bool {
		name := k.(string)
		dasLake, ok := v.(*Lake)
		if !ok {
			err = fmt.Errorf("did not find a lake for %s", name)
			return false
		}
		err = dasLake.Close()
		if err != nil {
			return false
		}
		slog.Debug("closed lake", "lake", dasLake.Name())
		return true
	})

	g.q.Close()

	return err
}
