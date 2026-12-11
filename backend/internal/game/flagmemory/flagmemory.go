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
	PrepareAtLeast  = 3 * time.Second
	PrepareAtMost   = 10 * time.Second
	LeaderboardSize = 5
	QuietRounds     = 3 // rounds in a row without elimination that end the match
)

// The owner's choices.
var (
	ShowMillis     = []int{1000, 1500, 2000}
	Loops          = []int{1, 2, 3}
	PickSeconds    = []int{15, 20, 30, 45, 60}
	MemorisedFlags = []int{6, 8, 10}
	RevealSeconds  = []int{10, 20, 30}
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

// Settings are the owner's choices for a match.
type Settings struct {
	ShowMs int `json:"showMs"` // milliseconds each memorised flag is on screen
	Loops  int `json:"loops"`  // times the memorised flags are shown in turn
	Pick   int `json:"pick"`   // seconds
	Flags  int `json:"flags"`  // how many flags to memorise
	Reveal int `json:"reveal"` // seconds
}

var defaults = Settings{ShowMs: 2000, Loops: 2, Pick: 30, Flags: 6, Reveal: 20}

// memorise is the length of the memorise phase: every flag shown for the same time in every loop, so no flag is
// seen more often than another.
func (s Settings) memorise() time.Duration {
	return time.Duration(s.Flags*s.ShowMs*s.Loops) * time.Millisecond
}

// Game is flag memory with a pool from LoadFlags.
type Game struct {
	Pool Pool
}

// ID names flag memory in messages and views.
func (Game) ID() string { return "flagmemory" }

// MinPlayers is the rulebook minimum.
func (Game) MinPlayers() int { return 2 }

// MaxPlayers is the room's limit: the rulebook sets none of its own.
func (Game) MaxPlayers() int { return 50 }

// Configure fills in the defaults for what raw leaves out and accepts only the rulebook's choices.
func (Game) Configure(raw json.RawMessage) (game.Settings, error) {
	s := defaults
	if raw != nil {
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("parse settings: %w", err)
		}
	}
	switch {
	case !slices.Contains(ShowMillis, s.ShowMs):
		return nil, fmt.Errorf("showMs %d is not one of %v", s.ShowMs, ShowMillis)
	case !slices.Contains(Loops, s.Loops):
		return nil, fmt.Errorf("loops %d is not one of %v", s.Loops, Loops)
	case !slices.Contains(PickSeconds, s.Pick):
		return nil, fmt.Errorf("pick %d is not one of %v", s.Pick, PickSeconds)
	case !slices.Contains(MemorisedFlags, s.Flags):
		return nil, fmt.Errorf("flags %d is not one of %v", s.Flags, MemorisedFlags)
	case !slices.Contains(RevealSeconds, s.Reveal):
		return nil, fmt.Errorf("reveal %d is not one of %v", s.Reveal, RevealSeconds)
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
func (g Game) Start(roster []game.Player, now time.Time, seed uint64, settings game.Settings, _ game.State) game.State {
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
	prepared  time.Time // when this round's prepare phase started
	phaseEnds time.Time // zero once finished
	draw      draw

	loaded     map[string]bool      // remaining players whose images are loaded, this round
	read       map[string]bool      // players of the round who are done with its reveal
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
	s.read = maps.Clone(s.read)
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
	s.prepared = at
	s.phaseEnds = at.Add(PrepareAtMost)
	s.draw = s.m.draw(round)
	s.loaded = map[string]bool{}
	s.read = map[string]bool{}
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
		s.phaseEnds = at.Add(s.m.settings.memorise())
	case PhaseMemorise:
		s.phase = PhasePick
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Pick) * time.Second)
	case PhasePick:
		s = s.score(at)
		s.phase = PhaseReveal
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Reveal) * time.Second)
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

// endEarly ends a phase before its deadline once everyone it waits for is done: the prepare phase once every
// online remaining player has loaded, but not before PrepareAtLeast, so it never just flashes by; the pick phase
// once every one has submitted; the reveal once every online player of the round has read it. With nobody online
// the phase runs to its deadline.
func (s state) endEarly(now time.Time) state {
	switch s.phase {
	case PhasePrepare:
		if !s.allOnline(s.remaining, func(id string) bool { return s.loaded[id] }) {
			// A player who comes back online without the images puts the maximum wait back.
			s.phaseEnds = s.prepared.Add(PrepareAtMost)
			return s
		}
		if earliest := s.prepared.Add(PrepareAtLeast); now.Before(earliest) {
			s.phaseEnds = earliest
			return s
		}
	case PhasePick:
		if !s.allOnline(s.remaining, func(id string) bool { _, ok := s.submitted[id]; return ok }) {
			return s
		}
	case PhaseReveal:
		if !s.allOnline(s.result.players(), func(id string) bool { return s.read[id] }) {
			return s
		}
	default:
		return s
	}
	return s.advance(now)
}

// allOnline reports whether every online player among ids is done, and at least one is online.
func (s state) allOnline(ids []string, done func(string) bool) bool {
	online := 0
	for _, id := range ids {
		if s.offline[id] {
			continue
		}
		online++
		if !done(id) {
			return false
		}
	}
	return online > 0
}

func (s state) act(a game.Action, now time.Time) state {
	if !s.inRound(a.Player) || !now.Before(s.phaseEnds) {
		return s
	}
	switch {
	case a.Type == "read" && s.phase == PhaseReveal:
		next := s.clone()
		next.read[a.Player] = true
		return next.endEarly(now)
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
