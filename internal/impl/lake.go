package impl

import (
	"path"

	"github.com/navapbc/pondgrotto/internal/util"
)

const lakeExt string = ".ducklake"

const attach_stmt string = `
	ATTACH 'ducklake:{{catalogPath}}' AS {{lake}}
	(
		DATA_PATH '{{dataPath}}'
	);
`

const use_stmt string = `
	USE {{lake}};
`

const detach_stmt string = `
	DETACH {{lake}};
`

func (g *Grotto) GetLake(name string) (*Lake, error) {
	// Is this a pre-existing lake? If so, return it.
	if lake, ok := g.lakes[name]; ok {
		return lake, nil
	}
	// Otherwise, create a new lake.
	lake := &Lake{
		name:     name,
		grotto:   g,
		lockFile: nil,
		isLocked: false,
	}

	// Create a lockfile so it can be used
	lake.CreateLockfile()
	g.log(_debug, "created lockfile")

	// Attach the DuckLake. Don't use it yet.
	// This will now be persistent for the life of the app.
	// We have attached the lakehouse to the in-memory DB.
	_, err := lake.Exec(util.Replace(attach_stmt, map[string]string{
		"catalogPath": path.Join(g.catalogDir, name+lakeExt),
		"dataPath":    g.dataDir,
		"lake":        lake.name,
	}))
	if err != nil {
		return nil, err
	}
	return lake, nil
}

func (lake *Lake) Name() string {
	return lake.name
}

func (lake *Lake) Use() error {
	_, err := lake.Exec(util.Replace(use_stmt, map[string]string{
		"lake": lake.name,
	}))
	return err
}

func (lake *Lake) Release() error {
	_, err := lake.Exec(util.Replace(use_stmt, map[string]string{
		"lake": "memory",
	}))
	if err != nil {
		return err
	}
	_, err = lake.Exec(util.Replace(detach_stmt, map[string]string{
		"lake": lake.name,
	}))
	return err
}
