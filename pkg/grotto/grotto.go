package grotto

import (
	"fmt"
	"log/slog"
	"path"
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

	// TODO: validate the values here.
	// Don't trust the user.
	// Make sure we have good values for all of th quack config
	// on top of the inbuilt validation.

	slog.Debug("config", "quack", cfg.Quack)

	if cfg.Quack.Serve {
		q, err := quack.Open(cfg.Quack)
		if err != nil {
			return nil, err
		}
		slog.Debug("quack opened")
		g.q = q
	} else {
		// We are not running a server, but are instead talking
		// to a remote instance. Leave the quack config as partial,
		// as we still need the host/port for connection.
		g.q = nil
	}

	g.cfg = cfg

	slog.Debug("grotto built", "cfg", g.cfg)
	return g, nil
}

func (g *Grotto) NewLake(name string) (*Lake, error) {
	// Only open one lake of each name.
	if found, ok := g.lakes.Load(name); ok {
		return found.(*Lake), nil
	}

	lakeDirectory := path.Join(g.cfg.DataDirectory, name)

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
		if dasLake != nil {
			err = dasLake.Close()
			if err != nil {
				return false
			}
			slog.Debug("closed lake", "lake", dasLake.Name())
		}
		return true
	})

	slog.Debug("closing the grotto quack connection")
	// Is it possible to be here with a null quacker?
	if g.q != nil {
		g.q.Close()
		slog.Debug("closed quack connection")
	}

	slog.Debug("grotto closed for the winter")
	return nil
}
