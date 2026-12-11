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
	// ID names the game in messages and views, such as "quiz"; the page finds the game's title and screens by
	// it. It never changes once players may have seen it.
	ID() string
	MinPlayers() int
	// MaxPlayers counts every online member at the start, spectators included, because they all join the
	// roster. A game without a limit of its own returns the room's, 50.
	MaxPlayers() int
	// Configure checks the settings the owner chose in the lobby and returns them complete, filling in what
	// raw leaves out. A nil raw asks for the defaults, which must always succeed.
	Configure(raw json.RawMessage) (Settings, error)
	// Start begins a match with the players who are online and settings from Configure. seed is the match's
	// only source of randomness, so the same roster, time, seed, settings, previous match and events always
	// produce the same match. prev is this room's last finished match of this game, nil if none, so a game
	// can carry something such as a deck of prompts from one match to the next; the room keeps it without
	// reading it.
	Start(roster []Player, now time.Time, seed uint64, settings Settings, prev State) State
}

// Settings is one game's match settings, such as how long a phase lasts. Only the game knows its fields: the
// room keeps what Configure returned, shows it to everyone in the lobby and passes it to Start. Like a
// State, a Settings value never changes once returned, so views can share it between goroutines.
type Settings = any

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
