package room

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// fakeGame records what the room tells it, so tests can check the room without a real game.
type fakeGame struct {
	id   string        // "fake" if empty
	min  int           // minimum players; 2 if zero
	max  int           // maximum players; 50 if zero
	tick time.Duration // if set, the match always has a deadline this far after the last event
}

func (g fakeGame) ID() string {
	if g.id == "" {
		return "fake"
	}
	return g.id
}

func (g fakeGame) MinPlayers() int {
	if g.min == 0 {
		return 2
	}
	return g.min
}

func (g fakeGame) MaxPlayers() int {
	if g.max == 0 {
		return 50
	}
	return g.max
}

// fakeSettings has one number, Rounds, that defaults to 1 and must be positive.
type fakeSettings struct {
	Rounds int `json:"rounds"`
}

func (fakeGame) Configure(raw json.RawMessage) (game.Settings, error) {
	s := fakeSettings{Rounds: 1}
	if raw != nil && json.Unmarshal(raw, &s) != nil {
		return nil, errors.New("not JSON")
	}
	if s.Rounds < 1 {
		return nil, errors.New("rounds must be positive")
	}
	return s, nil
}

func (g fakeGame) Start(roster []game.Player, now time.Time, _ uint64, settings game.Settings, prev game.State) game.State {
	n := 1
	if p, ok := prev.(fakeState); ok {
		n = p.n + 1
	}
	return fakeState{tick: g.tick, game: g.ID(), n: n, settings: settings, roster: roster, last: now}
}

type fakeState struct {
	tick     time.Duration
	game     string
	n        int // counts this game's matches in the room, through the previous match Start receives
	settings game.Settings
	roster   []game.Player
	events   []game.Event
	last     time.Time
	finished bool
}

func (s fakeState) Apply(ev game.Event, now time.Time) game.State {
	s.events = append(slices.Clip(s.events), ev)
	s.last = now
	if a, ok := ev.(game.Action); ok && a.Type == "finish" {
		s.finished = true
	}
	return s
}

// fakeView is what fakeState shows every viewer.
type fakeView struct {
	Viewer   string
	Game     string
	N        int
	Settings game.Settings
	Roster   []game.Player
	Events   []game.Event
}

func (s fakeState) View(viewer string) any {
	return fakeView{Viewer: viewer, Game: s.game, N: s.n, Settings: s.settings, Roster: s.roster, Events: s.events}
}

func (s fakeState) Deadline() (time.Time, bool) {
	if s.tick == 0 || s.finished {
		return time.Time{}, false
	}
	return s.last.Add(s.tick), true
}

func (s fakeState) Finished() bool { return s.finished }

// fakeCatalog offers games, failing the test if they are not a valid catalog.
func fakeCatalog(t *testing.T, games ...game.Game) catalog {
	t.Helper()
	c, err := newCatalog(games)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
