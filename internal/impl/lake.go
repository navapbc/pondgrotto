package impl

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"os"
	"path"
	"strconv"
	"uuid"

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
	// g.sem.Lock()
	// defer g.sem.Unlock()

	// Is this a pre-existing lake? If so, return it.
	g.sem.Lock()
	if lake, ok := g.lakes.Load(name); ok {
		g.sem.Unlock()
		return lake.(*Lake), nil
	}
	// create a db to hang connections off of
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		return nil, err
	}
	g.sem.Unlock()

	// Create a new lake.
	lake := &Lake{
		uuid:   uuid.NewV7().String(),
		name:   name,
		grotto: g,
		db:     db,
	}
	ctx, cancel := context.WithCancel(g.ctx)
	lake.ctx = ctx
	lake.cancel = cancel

	if isPortInUse(strconv.Itoa(g.port)) {
		slog.Debug("i hear quacking elsewhere")
		if !lake.isQuacking {
			slog.Debug("i join the quacking")
			g.sem.Lock()
			_, err = lake.Exec(util.Replace(attach_quack_stmt, map[string]string{
				"catalogPath": path.Join(g.catalogDir, name+lakeExt),
				"port":        strconv.Itoa(g.port),
				"token":       g.token,
				"dataPath":    g.dataDir,
				"lake":        lake.name,
			}))
			g.sem.Unlock()
			if err != nil {
				slog.Debug("could not quack")
				return nil, err
			}
			lake.isQuacking = true
		}
	}

	// // If we're already quacking, then we need to figure out
	// // if we need to attach the lake.
	// if lake.isAttached {
	// 	slog.Debug("using the lake we found", "lake", lake.name)
	// } else {
	// 	slog.Debug("jumping in the lake", "lake", lake.name)
	// 	// Every lake needs its own data directory.
	// 	// Make them under the dataDir.
	err = os.MkdirAll(path.Join(g.dataDir, name), 0755)
	if err != nil {
		slog.Error("could not create directory for lake", "lake", name)
		return nil, err
	}
	g.sem.Lock()
	_, err = lake.Exec(util.Replace(attach_lake_stmt, map[string]string{
		"catalogPath": path.Join(g.catalogDir, name+lakeExt),
		"port":        strconv.Itoa(g.port),
		"token":       g.token,
		"dataPath":    path.Join(g.dataDir, name),
		"lake":        lake.name,
	}))
	g.sem.Unlock()
	if err != nil {
		// We could be a second process
		slog.Debug("another processes jumping in", "lake", lake.name, "uuid", lake.uuid)
		// Falling through to see if we can use the lake.
	}
	// else {
	// 	g.sem.Lock()
	// 	// _, err = lake.Exec(util.Replace(use_lake_stmt, map[string]string{
	// 	// 	"catalogPath": path.Join(g.catalogDir, name+lakeExt),
	// 	// 	"port":        strconv.Itoa(g.port),
	// 	// 	"token":       g.token,
	// 	// 	"dataPath":    g.dataDir,
	// 	// 	"lake":        lake.name,
	// 	// }))
	// 	g.sem.Unlock()
	// 	if err != nil {
	// 		g.logger.Debug("could not use", "lake", lake.name, "uuid", lake.uuid)
	// 		return nil, err
	// 	}
	// }
	//lake.isAttached = true
	//}

	// Save it so we don't constantly reattach.
	slog.Debug("storing lake", "lake", lake.name, "uuid", lake.uuid)
	g.lakes.Store(name, lake)
	return lake, nil
}

func (lake *Lake) Name() string {
	return lake.name
}

func (lake *Lake) UUID() string {
	return lake.uuid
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
