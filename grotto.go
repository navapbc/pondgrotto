package grotto

import (
	"fmt"
	"log/slog"
	"os"
	"path"
	"sync"

	"github.com/navapbc/pondgrotto/internal/lake"
	"github.com/navapbc/pondgrotto/internal/quack"
)

type Grotto struct {
	q     *quack.Quack
	cfg   Config
	lakes sync.Map
}

func Open(cfg Config) (*Grotto, error) {
	// The quack package presents a singleton interface.
	// Therefore, I am guaranteed only one quack server.
	// This means I can have multiple Grottos.
	qcfg := quack.Config{
		Token: cfg.Token,
		Port:  cfg.Port,
	}
	q, err := quack.Open(qcfg)
	if err != nil {
		return nil, err
	}

	os.MkdirAll(cfg.CatalogDirectory, 0755)
	os.MkdirAll(cfg.DataDirectory, 0755)

	g := &Grotto{
		q:   q,
		cfg: cfg,
	}
	return g, nil
}

func (g *Grotto) New(name string) (*lake.Lake, error) {
	// Only open one lake of each name.
	if found, ok := g.lakes.Load(name); ok {
		return found.(*lake.Lake), nil
	}

	lakeDirectory := path.Join(g.cfg.DataDirectory, name)
	os.MkdirAll(lakeDirectory, 0755)
	// Otherwise, build a new lake
	cfg := lake.Config{
		Name:             name,
		Token:            g.cfg.Token,
		Port:             g.cfg.Port,
		CatalogDirectory: g.cfg.CatalogDirectory,
		DataDirectory:    lakeDirectory,
	}
	new, err := lake.Open(cfg)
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
		dasLake, ok := v.(*lake.Lake)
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
