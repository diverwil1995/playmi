package flagmemory

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// Values from the rulebook.
const (
	Tiles           = 25 // flags in the pick phase
	Answers         = 5  // memorised flags that are among the tiles
	ShowEach        = 2 * time.Second
	PrepareFor      = 10 * time.Second
	RevealFor       = 8 * time.Second
	LeaderboardSize = 5
	QuietRounds     = 3 // rounds in a row without elimination that end the match
)

// The owner's choices.
var (
	MemoriseSeconds = []int{20, 30, 40}
	PickSeconds     = []int{15, 20, 30, 45, 60}
	MemorisedFlags  = []int{6, 8, 10}
)

// mostPerRound is how many different flags a round can need: the memorised flags that are not among the tiles,
// plus the tiles.
var mostPerRound = slices.Max(MemorisedFlags) - Answers + Tiles

// Phases, in the order a round goes through them.
const (
	PhasePrepare  = "prepare"
	PhaseMemorise = "memorise"
	PhasePick     = "pick"
	PhaseReveal   = "reveal"
	PhaseFinished = "finished"
)

// Settings are the owner's choices for a match. Times are in seconds.
type Settings struct {
	Memorise int `json:"memorise"`
	Pick     int `json:"pick"`
	Flags    int `json:"flags"` // how many flags to memorise
}

var defaults = Settings{Memorise: 30, Pick: 30, Flags: 6}

// Game is flag memory with a pool from LoadFlags.
type Game struct {
	Pool Pool
}

// ID names flag memory in messages and views.
func (Game) ID() string { return "flagmemory" }

// MinPlayers is the rulebook minimum.
func (Game) MinPlayers() int { return 2 }

// Configure fills in the defaults for what raw leaves out and accepts only the rulebook's choices.
func (Game) Configure(raw json.RawMessage) (game.Settings, error) {
	s := defaults
	if raw != nil {
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("parse settings: %w", err)
		}
	}
	switch {
	case !slices.Contains(MemoriseSeconds, s.Memorise):
		return nil, fmt.Errorf("memorise %d is not one of %v", s.Memorise, MemoriseSeconds)
	case !slices.Contains(PickSeconds, s.Pick):
		return nil, fmt.Errorf("pick %d is not one of %v", s.Pick, PickSeconds)
	case !slices.Contains(MemorisedFlags, s.Flags):
		return nil, fmt.Errorf("flags %d is not one of %v", s.Flags, MemorisedFlags)
	}
	return s, nil
}

// match holds what stays the same for a whole match, shared by every state of it.
type match struct {
	flags    []Flag
	names    map[string]map[string]string // by code, then language
	similar  map[string]map[string]bool
	settings Settings
	seed     uint64
	roster   []game.Player
}

// Start begins round 1 with everyone in the roster still in.
func (g Game) Start(roster []game.Player, now time.Time, seed uint64, settings game.Settings) game.State {
	set, ok := settings.(Settings)
	if !ok {
		set = defaults // the room passes what Configure returned, so this is only a safe fallback
	}
	m := &match{
		flags:    g.Pool.Flags,
		names:    make(map[string]map[string]string, len(g.Pool.Flags)),
		similar:  map[string]map[string]bool{},
		settings: set,
		seed:     seed,
		roster:   slices.Clone(roster),
	}
	for _, f := range g.Pool.Flags {
		m.names[f.Code] = f.Names
	}
	for _, group := range g.Pool.Similar {
		for _, a := range group {
			for _, b := range group {
				if a != b {
					if m.similar[a] == nil {
						m.similar[a] = map[string]bool{}
					}
					m.similar[a][b] = true
				}
			}
		}
	}
	remaining := make([]string, len(roster))
	for i, p := range roster {
		remaining[i] = p.ID
	}
	return state{m: m, remaining: remaining, offline: map[string]bool{}}.startRound(1, now)
}

// state is one moment of a match. Methods never write to a map or slice they received; anything that
// changes goes into a clone or a new slice.
type state struct {
	m         *match
	remaining []string // players still in, in roster order
	round     int      // 1-based
	phase     string
	phaseEnds time.Time // zero once finished
	draw      draw

	loaded     map[string]bool      // remaining players whose images are loaded, this round
	selections map[string][]string  // by player, this round
	submitted  map[string]time.Time // when each player's selection was locked, this round
	offline    map[string]bool      // roster players who are offline now; absent means online

	result  *result    // this round's outcome, from the reveal on
	out     [][]ranked // players eliminated in each round so far, best first
	quiet   int        // rounds in a row that eliminated nobody
	winners []string   // set once the match is decided
}

func (s state) clone() state {
	s.loaded = maps.Clone(s.loaded)
	s.selections = maps.Clone(s.selections)
	s.submitted = maps.Clone(s.submitted)
	s.offline = maps.Clone(s.offline)
	return s
}

func (s state) Deadline() (time.Time, bool) { return s.phaseEnds, !s.phaseEnds.IsZero() }

func (s state) Finished() bool { return s.phase == PhaseFinished }

func (s state) Apply(ev game.Event, now time.Time) game.State {
	switch ev := ev.(type) {
	case game.TimeUp:
		if s.Finished() || now.Before(s.phaseEnds) {
			return s // the room's timer only wakes the game; the deadline decides
		}
		return s.advance(s.phaseEnds)
	case game.Action:
		return s.act(ev, now)
	case game.Presence:
		if !slices.ContainsFunc(s.m.roster, func(p game.Player) bool { return p.ID == ev.Player }) {
			return s // spectators who joined late do not affect the match
		}
		next := s.clone()
		if ev.Online {
			delete(next.offline, ev.Player)
		} else {
			next.offline[ev.Player] = true
		}
		return next.endEarly(now)
	}
	return s
}

// startRound draws the round's flags and starts its prepare phase at the given time.
func (s state) startRound(round int, at time.Time) state {
	s.round = round
	s.phase = PhasePrepare
	s.phaseEnds = at.Add(PrepareFor)
	s.draw = s.m.draw(round)
	s.loaded = map[string]bool{}
	s.selections = map[string][]string{}
	s.submitted = map[string]time.Time{}
	s.result = nil
	return s
}

// advance ends the current phase at the given time, its deadline or the moment it ended early, and starts the
// next phase from that time, so a timer that fires late does not shorten the next phase.
func (s state) advance(at time.Time) state {
	switch s.phase {
	case PhasePrepare:
		s.phase = PhaseMemorise
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Memorise) * time.Second)
	case PhaseMemorise:
		s.phase = PhasePick
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Pick) * time.Second)
	case PhasePick:
		s = s.score(at)
		s.phase = PhaseReveal
		s.phaseEnds = at.Add(RevealFor)
	case PhaseReveal:
		if s.winners != nil {
			s.phase = PhaseFinished
			s.phaseEnds = time.Time{}
			return s
		}
		return s.startRound(s.round+1, at)
	}
	return s
}

// endEarly ends the prepare phase once every online remaining player has loaded, and the pick phase once every
// one has submitted. With nobody online the phase runs to its deadline.
func (s state) endEarly(now time.Time) state {
	var done func(string) bool
	switch s.phase {
	case PhasePrepare:
		done = func(id string) bool { return s.loaded[id] }
	case PhasePick:
		done = func(id string) bool { _, ok := s.submitted[id]; return ok }
	default:
		return s
	}
	online := 0
	for _, id := range s.remaining {
		if s.offline[id] {
			continue
		}
		online++
		if !done(id) {
			return s
		}
	}
	if online == 0 {
		return s
	}
	return s.advance(now)
}

func (s state) act(a game.Action, now time.Time) state {
	if !slices.Contains(s.remaining, a.Player) || !now.Before(s.phaseEnds) {
		return s
	}
	switch {
	case a.Type == "loaded" && s.phase == PhasePrepare:
		next := s.clone()
		next.loaded[a.Player] = true
		return next.endEarly(now)
	case a.Type == "select" && s.phase == PhasePick:
		var body struct {
			Flags []string `json:"flags"`
		}
		if json.Unmarshal(a.Payload, &body) != nil || !s.validSelection(body.Flags) {
			return s
		}
		if _, locked := s.submitted[a.Player]; locked {
			return s
		}
		next := s.clone()
		next.selections[a.Player] = body.Flags
		return next
	case a.Type == "submit" && s.phase == PhasePick:
		if _, locked := s.submitted[a.Player]; locked || len(s.selections[a.Player]) != Answers {
			return s
		}
		next := s.clone()
		next.submitted[a.Player] = now
		return next.endEarly(now)
	}
	return s
}

// validSelection accepts up to Answers different flags, all among this round's tiles.
func (s state) validSelection(flags []string) bool {
	if len(flags) > Answers {
		return false
	}
	for i, code := range flags {
		if !slices.Contains(s.draw.tiles, code) || slices.Contains(flags[:i], code) {
			return false
		}
	}
	return true
}
