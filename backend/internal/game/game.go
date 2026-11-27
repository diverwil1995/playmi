package game

import (
	"encoding/json"
	"time"
)

// Player is a competitor in a match. ID is stable and public; it is never the secret token from the cookie.
type Player struct {
	ID   string
	Name string
}

// Game describes one kind of game. It holds no match data itself.
type Game interface {
	MinPlayers() int
	// Start begins a match with the players who are online. seed is the match's only source of randomness,
	// so the same roster, time, seed and events always produce the same match.
	Start(roster []Player, now time.Time, seed uint64) State
}

// State is one match. Implementations never modify the receiver; Apply returns the next state. Because old
// states never change, a view built from one can be handed to another goroutine without copying.
type State interface {
	Apply(ev Event, now time.Time) State
	// View is what one viewer may see (decision 2). An ID that is not in the roster is a spectator.
	View(viewer string) any
	// Deadline is when the room should send TimeUp next, if ever.
	Deadline() (time.Time, bool)
	Finished() bool
}

// Event is something that happens to a match: Action, TimeUp or Presence.
//
//sumtype:decl
type Event interface{ isEvent() }

// Action is a message a player sent. The game decodes Payload itself, because each game has its own messages.
type Action struct {
	Player  string
	Type    string
	Payload json.RawMessage
}

// TimeUp means a deadline may have passed. The room's timer is only a wake-up call: the game compares now
// with its own deadline and ignores a TimeUp that arrives early.
type TimeUp struct{}

// Presence means a player went online or offline. Every player in the roster starts online, because a match
// starts with whoever is online. The game decides what it changes, for example who "everyone" is when ending
// a question early.
type Presence struct {
	Player string
	Online bool
}

func (Action) isEvent()   {}
func (TimeUp) isEvent()   {}
func (Presence) isEvent() {}
