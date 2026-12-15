package impl

import (
	"database/sql"
	"net"
	"os"
	"path"
	"strconv"

	"github.com/navapbc/pondgrotto/internal/util"
)

const lakeExt string = ".ducklake"

const attach_quack_stmt string = `
	ATTACH IF NOT EXISTS 'quack:localhost:{{port}}' as quack_{{lake}} (
		TOKEN '{{token}}'
	);
	CONNECT quack_{{lake}};
`

const attach_lake_stmt string = `
	ATTACH IF NOT EXISTS 'ducklake:{{catalogPath}}' AS {{lake}}
	(
		DATA_PATH '{{dataPath}}'
	);
`

const use_lake_stmt = `USE {{lake}};`

func isPortInUse(port string) bool {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return true
	}
	_ = ln.Close()
	return false
}

func (g *Grotto) GetLake(name string) (*Lake, error) {
	// Is this a pre-existing lake? If so, return it.
	if lake, ok := g.lakes[name]; ok {
		return lake, nil
	}
	// create a db to hang connections off of
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		return nil, err
	}

	// Otherwise, create a new lake.
	lake := &Lake{
		name:   name,
		grotto: g,
		db:     db,
		// lockFile: nil,
		// isLocked: false,
	}

	if isPortInUse("9494") {
		g.logger.Debug("i hear quacking elsewhere")
		_, err = lake.Exec(util.Replace(attach_quack_stmt, map[string]string{
			"catalogPath": path.Join(g.catalogDir, name+lakeExt),
			"port":        strconv.Itoa(g.port),
			"token":       g.token,
			"dataPath":    g.dataDir,
			"lake":        lake.name,
		}))
		if err != nil {
			g.logger.Debug("could not join the flock")
			return nil, err
		}
	}

	// If we're already quacking, then we need to figure out
	// if we need to attach the lake.
	if lake.isAttached {
		g.logger.Debug("using the lake we found")

	} else {
		g.logger.Debug("jumping in the lake")

		// Every lake needs its own data directory.
		// Make them under the dataDir.
		err := os.MkdirAll(path.Join(g.dataDir, name), 0755)
		if err != nil {
			g.logger.Error("could not create directory for lake", "lake", name)
			return nil, err
		}

		_, err = lake.Exec(util.Replace(attach_lake_stmt, map[string]string{
			"catalogPath": path.Join(g.catalogDir, name+lakeExt),
			"port":        strconv.Itoa(g.port),
			"token":       g.token,
			"dataPath":    path.Join(g.dataDir, name),
			"lake":        lake.name,
		}))
		if err != nil {
			// We could be a second process
			g.logger.Debug("could not attach to lake")
			// Falling through to see if we can use the lake.
			// return nil, err
		}
	}
	_, err = lake.Exec(util.Replace(use_lake_stmt, map[string]string{
		"catalogPath": path.Join(g.catalogDir, name+lakeExt),
		"port":        strconv.Itoa(g.port),
		"token":       g.token,
		"dataPath":    g.dataDir,
		"lake":        lake.name,
	}))
	if err != nil {
		g.logger.Debug("could not use")
		return nil, err
	}

	// Save it so we don't constantly reattach.
	g.lakes[name] = lake
	return lake, nil
}

func (lake *Lake) Name() string {
	return lake.name
}

// func (lake *Lake) Use() error {
// 	_, err := lake.Exec(util.Replace(use_stmt, map[string]string{
// 		"lake": lake.name,
// 	}))
// 	return err
// }

// func (lake *Lake) Release() error {
// 	_, err := lake.Exec(util.Replace(use_stmt, map[string]string{
// 		"lake": "memory",
// 	}))
// 	if err != nil {
// 		return err
// 	}
// 	_, err = lake.Exec(util.Replace(detach_stmt, map[string]string{
// 		"lake": lake.name,
// 	}))
// 	// Try to unlock, for good measure.
// 	lake.Unlock()
// 	return err
// }
