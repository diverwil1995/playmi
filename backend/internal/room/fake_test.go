package room

import (
	"slices"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// fakeGame records what the room tells it, so tests can check the room without a real game.
type fakeGame struct {
	tick time.Duration // if set, the match always has a deadline this far after the last event
}

func (fakeGame) MinPlayers() int { return 2 }

func (g fakeGame) Start(roster []game.Player, now time.Time, _ uint64) game.State {
	return fakeState{tick: g.tick, roster: roster, last: now}
}

type fakeState struct {
	tick     time.Duration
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
	Viewer string
	Roster []game.Player
	Events []game.Event
}

func (s fakeState) View(viewer string) any {
	return fakeView{Viewer: viewer, Roster: s.roster, Events: s.events}
}

func (s fakeState) Deadline() (time.Time, bool) {
	if s.tick == 0 || s.finished {
		return time.Time{}, false
	}
	return s.last.Add(s.tick), true
}

func (s fakeState) Finished() bool { return s.finished }
