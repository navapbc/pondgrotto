package grotto

import (
	"fmt"
	"log/slog"
	"os"
	"path"
	"slices"
	"sync"

	"github.com/navapbc/pondgrotto/pkg/quack"
)

type Grotto struct {
	q     *quack.Quack
	cfg   GrottoConfig
	lakes sync.Map
	local bool
}

func Open(cfg GrottoConfig) (*Grotto, error) {
	// The quack package presents a singleton interface.
	// Therefore, I am guaranteed only one quack server.
	// This means I can have multiple Grottos on a given host.
	// They will all point to the same quack instance/server.
	g := &Grotto{}
	// Begin by configuring if we are asking for a local or remote quack intance.
	if slices.Contains([]string{"localhost", "127.0.0.1"}, cfg.Quack.Host) {
		g.local = true
	} else {
		g.local = false
	}

	// TODO: validate the values here.
	// Don't trust the user.
	// Make sure we have good values for all of th quack config
	// on top of the inbuilt validation.

	if g.local {
		q, err := quack.Open(cfg.Quack)
		if err != nil {
			// TODO: Possibly also not part of production
			// The library should definitely not create directories.
			// That is up to the user to provide/create/manage.
			// os.MkdirAll(cfg.CatalogDirectory, 0755)
			// os.MkdirAll(cfg.DataDirectory, 0755)
			return nil, err
		}
		g.q = q
	} else {
		// We'll be talking to a remote quack instance.
		// Do not configure a local instance, and set the reference
		// to nil.
		g.q = nil
	}

	g.cfg = cfg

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
		Quack:            g.cfg.Quack,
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
