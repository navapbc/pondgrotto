package impl

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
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
	uuid string
	// internal port Quack is served on
	port int
	// are we quacking?
	isQuacking bool
	// pointer for the in-memory DB
	// This is where we hang the quack server
	db     *sql.DB
	ctx    context.Context
	cancel context.CancelFunc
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
	lakes sync.Map
	// protect the lake
	sem sync.Mutex
}

type Lake struct {
	uuid string
	name string
	// Lakes carry a DB as well.
	// This is where we attach sessions to the quack server
	db     *sql.DB
	ctx    context.Context
	cancel context.CancelFunc
	// the parent grotto
	grotto *Grotto
	// Are we quacking?
	isQuacking bool
	// Are we attached?
	isAttached bool
	sem        sync.Mutex
}

type logLevel int

const (
	_debug logLevel = iota
	_info
	_warn
	_error
)

// Because I can't use a sync.Map in a slice.
type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func (s *SafeMap) Set(key string, val int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = val
}

func (s *SafeMap) Get(key string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.m[key]
	return val, ok
}
