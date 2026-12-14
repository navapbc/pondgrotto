package impl

import (
	"database/sql"
	"log/slog"
	"os"
)

// PondGrotto
// The interface keeps users honest.
// Given what we have to manage, we don't want them
// directly manipulating the struct.
type PondGrotto interface {
	Build() error
	Teardown() error
	GetLake(string) (*Lake, error)
}

// Grotto
// holds everything we want in terms of state
// for managing the Quack server and operations.
type Grotto struct {
	// internal port Quack is served on
	port int
	// are we quacking?
	isQuacking bool
	// pointer for the in-memory DB
	// This is where we hang the quack server
	db *sql.DB
	// an internal, shared secret for the quack instance
	token string
	// path to where lakehouse catalogs are stored
	catalogDir string
	// path to where lakehoues data is stored
	dataDir string
	// a path to where a shared lock can live
	lockDir string
	// optional logger
	logger *slog.Logger
	// all the lakes
	lakes map[string]*Lake
}

type Lake struct {
	name string
	// Lakes carry a DB as well.
	// This is where we attach sessions to the quack server
	db *sql.DB
	// the parent grotto
	grotto *Grotto
	// lockfile locker
	lockFile     *os.File
	isLocked     bool
	SafeToDelete bool
}

type logLevel int

const (
	_debug logLevel = iota
	_info
	_warn
	_error
)
