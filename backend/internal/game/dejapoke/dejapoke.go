package dejapoke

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
	GridSize        = 16 // cards to memorise, laid out 4 x 4
	SharedCards     = 2
	Picks           = HandSize - SharedCards
	PairingFor      = 5 * time.Second
	TiesToDecide    = 3 // tied hands in a row that end a series
	LeaderboardSize = 5
)

// The owner's choices.
var (
	MemoriseSeconds = []int{20, 30, 45, 60}
	PickSeconds     = []int{15, 20, 30, 45}
	BestOf          = []int{1, 3, 5}
	RevealSeconds   = []int{10, 20, 30}
)

// Phases. A round starts with pairing; each hand goes memorise, pick, reveal.
const (
	PhasePairing  = "pairing"
	PhaseMemorise = "memorise"
	PhasePick     = "pick"
	PhaseReveal   = "reveal"
	PhaseFinished = "finished"
)

// Settings are the owner's choices for a match. Times are in seconds.
type Settings struct {
	Memorise int `json:"memorise"`
	Pick     int `json:"pick"`
	BestOf   int `json:"bestOf"`
	Reveal   int `json:"reveal"`
}

var defaults = Settings{Memorise: 30, Pick: 30, BestOf: 3, Reveal: 20}

// Game is Deja Poke.
type Game struct{}

// ID names Deja Poke in messages and views.
func (Game) ID() string { return "dejapoke" }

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
	case !slices.Contains(MemoriseSeconds, s.Memorise):
		return nil, fmt.Errorf("memorise %d is not one of %v", s.Memorise, MemoriseSeconds)
	case !slices.Contains(PickSeconds, s.Pick):
		return nil, fmt.Errorf("pick %d is not one of %v", s.Pick, PickSeconds)
	case !slices.Contains(BestOf, s.BestOf):
		return nil, fmt.Errorf("bestOf %d is not one of %v", s.BestOf, BestOf)
	case !slices.Contains(RevealSeconds, s.Reveal):
		return nil, fmt.Errorf("reveal %d is not one of %v", s.Reveal, RevealSeconds)
	}
	return s, nil
}

// match holds what stays the same for a whole match, shared by every state of it.
type match struct {
	settings Settings
	seed     uint64
	roster   []game.Player
}

// Start begins round 1 with everyone in the roster.
func (Game) Start(roster []game.Player, now time.Time, seed uint64, settings game.Settings, _ game.State) game.State {
	set, ok := settings.(Settings)
	if !ok {
		set = defaults // the room passes what Configure returned, so this is only a safe fallback
	}
	m := &match{settings: set, seed: seed, roster: slices.Clone(roster)}
	remaining := make([]string, len(roster))
	for i, p := range roster {
		remaining[i] = p.ID
	}
	return state{m: m, remaining: remaining, hadBye: map[string]bool{}, offline: map[string]bool{}}.startRound(1, now)
}

// state is one moment of a match. Methods never write to a map or slice they received; anything that
// changes goes into a clone or a new slice.
type state struct {
	m         *match
	remaining []string        // players still in, in roster order
	hadBye    map[string]bool // players who have advanced without playing in an earlier round
	offline   map[string]bool // roster players who are offline now; absent means online

	round     int // 1-based
	pairs     []pair
	bye       string // the player who advances without playing this round, if any
	hand      int    // hands dealt this round, ties included; 0 during pairing
	phase     string
	phaseEnds time.Time // zero once finished
	deal      deal

	selections map[string][]int     // by player: positions in the player's own grid, this hand
	submitted  map[string]time.Time // when each player locked their selection, this hand
	read       map[string]bool      // players of this hand who are done with its reveal

	out    [][]string // players eliminated in each round so far
	winner string     // set once the match is over
}

func (s state) clone() state {
	s.selections = maps.Clone(s.selections)
	s.submitted = maps.Clone(s.submitted)
	s.read = maps.Clone(s.read)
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
		if s.rosterIndex(ev.Player) < 0 {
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

// advance ends the current phase at the given time, its deadline or the moment it ended early, and starts the
// next phase from that time, so a timer that fires late does not shorten the next phase.
func (s state) advance(at time.Time) state {
	switch s.phase {
	case PhasePairing:
		return s.startHand(at)
	case PhaseMemorise:
		s.phase = PhasePick
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Pick) * time.Second)
	case PhasePick:
		s = s.score(at)
		s.phase = PhaseReveal
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Reveal) * time.Second)
	case PhaseReveal:
		if slices.ContainsFunc(s.pairs, func(p pair) bool { return p.winner == "" }) {
			return s.startHand(at)
		}
		return s.endRound(at)
	}
	return s
}

// startHand deals a new hand to the pairings that are still undecided.
func (s state) startHand(at time.Time) state {
	s.hand++
	s.deal = s.m.deal(s.round, s.hand)
	s.selections = map[string][]int{}
	s.submitted = map[string]time.Time{}
	s.read = map[string]bool{}
	s.phase = PhaseMemorise
	s.phaseEnds = at.Add(time.Duration(s.m.settings.Memorise) * time.Second)
	return s
}

// endRound eliminates the losers of the round and starts the next one, or ends the match.
func (s state) endRound(at time.Time) state {
	var advanced, lost []string
	for _, id := range s.remaining {
		if p := s.pairOf(id); p == nil || p.winner == id {
			advanced = append(advanced, id) // the bye, or a winner
		} else {
			lost = append(lost, id)
		}
	}
	s.remaining = advanced
	s.out = append(slices.Clip(s.out), lost)
	if len(advanced) == 1 {
		s.winner = advanced[0]
		s.phase = PhaseFinished
		s.phaseEnds = time.Time{}
		return s
	}
	return s.startRound(s.round+1, at)
}

// playing reports whether a player is in this hand: in a pairing that is still undecided.
func (s state) playing(id string) bool {
	p := s.pairOf(id)
	return p != nil && p.winner == "" && s.hand > 0
}

// revealing reports whether a player played the hand being revealed, including a series it just decided.
func (s state) revealing(id string) bool {
	p := s.pairOf(id)
	return s.phase == PhaseReveal && p != nil && p.last != nil && p.last.hand == s.hand
}

// endEarly ends the pick phase once every online player in this hand has submitted, and the reveal once every
// online player of the hand has read it. With nobody online the phase runs to its deadline.
func (s state) endEarly(now time.Time) state {
	var in, done func(string) bool
	switch s.phase {
	case PhasePick:
		in = s.playing
		done = func(id string) bool { _, ok := s.submitted[id]; return ok }
	case PhaseReveal:
		in = s.revealing
		done = func(id string) bool { return s.read[id] }
	default:
		return s
	}
	online := 0
	for _, id := range s.remaining {
		if !in(id) || s.offline[id] {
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
	if !now.Before(s.phaseEnds) {
		return s
	}
	if a.Type == "read" && s.revealing(a.Player) {
		next := s.clone()
		next.read[a.Player] = true
		return next.endEarly(now)
	}
	if s.phase != PhasePick || !s.playing(a.Player) {
		return s
	}
	if _, locked := s.submitted[a.Player]; locked {
		return s
	}
	switch a.Type {
	case "select":
		var body struct {
			Positions []int `json:"positions"`
		}
		if json.Unmarshal(a.Payload, &body) != nil || !validSelection(body.Positions) {
			return s
		}
		next := s.clone()
		next.selections[a.Player] = body.Positions
		return next
	case "submit":
		if len(s.selections[a.Player]) != Picks {
			return s
		}
		next := s.clone()
		next.submitted[a.Player] = now
		return next.endEarly(now)
	}
	return s
}

// validSelection accepts up to Picks different positions in the grid.
func validSelection(positions []int) bool {
	if len(positions) > Picks {
		return false
	}
	for i, p := range positions {
		if p < 0 || p >= GridSize || slices.Contains(positions[:i], p) {
			return false
		}
	}
	return true
}

func (s state) rosterIndex(id string) int {
	return slices.IndexFunc(s.m.roster, func(p game.Player) bool { return p.ID == id })
}

func (s state) name(id string) string {
	if i := s.rosterIndex(id); i >= 0 {
		return s.m.roster[i].Name
	}
	return ""
}
