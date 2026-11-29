package room

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"sync"

	"github.com/diverwil1995/playmi/internal/game"
)

// ErrNoCodes means every room code is in use.
var ErrNoCodes = errors.New("no free room code")

// Four-digit codes are quick to type on a phone; 9000 rooms is far more than one machine will hold.
const (
	minCode = 1000
	maxCode = 9999
)

// Registry maps room codes to rooms. Unlike a room it is guarded by a mutex instead of owning a goroutine:
// every operation is a quick map lookup, insert or delete, and nothing inside the lock waits on anything.
type Registry struct {
	cfg   Config
	games catalog

	mu    sync.Mutex
	rooms map[string]*Room
}

// NewRegistry returns an empty registry whose rooms use cfg and offer games, the first one selected in a new
// room. It fails if games is empty, two games share an ID or a game has no defaults, so a wiring mistake in
// main stops the server at startup instead of surfacing in a room.
func NewRegistry(cfg Config, games ...game.Game) (*Registry, error) {
	c, err := newCatalog(games)
	if err != nil {
		return nil, err
	}
	return &Registry{cfg: cfg, games: c, rooms: map[string]*Room{}}, nil
}

// catalog is the games a room offers, in lobby order, each with its default settings. It is built once and
// never changes, so every room and every view share it.
type catalog struct {
	games    []game.Game
	ids      []string
	defaults []game.Settings
}

func newCatalog(games []game.Game) (catalog, error) {
	if len(games) == 0 {
		return catalog{}, errors.New("no games")
	}
	var c catalog
	for _, g := range games {
		if c.find(g.ID()) >= 0 {
			return catalog{}, fmt.Errorf("two games with ID %q", g.ID())
		}
		settings, err := g.Configure(nil)
		if err != nil {
			return catalog{}, fmt.Errorf("game %q has no defaults: %w", g.ID(), err)
		}
		c.games = append(c.games, g)
		c.ids = append(c.ids, g.ID())
		c.defaults = append(c.defaults, settings)
	}
	return c, nil
}

// find returns the index of the game with id, or -1.
func (c catalog) find(id string) int {
	for i, have := range c.ids {
		if have == id {
			return i
		}
	}
	return -1
}

// Create opens a room with an unused code and starts its goroutine.
func (rg *Registry) Create() (*Room, error) {
	rg.mu.Lock()
	defer rg.mu.Unlock()

	if len(rg.rooms) > maxCode-minCode {
		return nil, ErrNoCodes
	}
	var code string
	for {
		code = strconv.Itoa(minCode + rand.IntN(maxCode-minCode+1))
		if _, taken := rg.rooms[code]; !taken {
			break
		}
	}

	rm := &Room{code: code, inbox: make(chan any), done: make(chan struct{})}
	rg.rooms[code] = rm
	go rm.run(newState(code, rg.games, rg.cfg), rg.cfg, func() { rg.remove(code, rm) })
	return rm, nil
}

// Get returns the open room with code, if any.
func (rg *Registry) Get(code string) (*Room, bool) {
	rg.mu.Lock()
	defer rg.mu.Unlock()
	rm, ok := rg.rooms[code]
	return rm, ok
}

// remove deletes the room, but only if the code still points to that room.
func (rg *Registry) remove(code string, rm *Room) {
	rg.mu.Lock()
	defer rg.mu.Unlock()
	if rg.rooms[code] == rm {
		delete(rg.rooms, code)
	}
}
