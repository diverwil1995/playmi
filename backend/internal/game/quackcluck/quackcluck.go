package quackcluck

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/diverwil1995/playmi/internal/game"
)

// Values from the rulebook.
const (
	MinPool      = 120 // drawable prompts with spicy prompts off
	MaxAnswerLen = 12  // characters, after trimming
	PairPoints   = 3   // each, for exactly two players with the same answer
	CrowdPoints  = 1   // each, for three or more
	MinOnline    = 2   // with fewer players online as a round would start, the match ends
)

// The owner's choices.
var (
	AnswerSeconds = []int{20, 30, 45}
	RoundCounts   = []int{5, 10, 15}
	RevealSeconds = []int{10, 15, 20}
)

// Phases, in the order a round goes through them.
const (
	PhaseAnswer   = "answer"
	PhaseReveal   = "reveal"
	PhaseFinished = "finished"
)

// Prompt is a word with a blank before or after it: exactly one of Before and After is empty.
type Prompt struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Spicy  bool   `json:"spicy,omitempty"` // drawn only when the owner includes spicy prompts
}

// LoadPrompts parses and checks a prompt pool in the content file format.
func LoadPrompts(data []byte) ([]Prompt, error) {
	var pool []Prompt
	if err := json.Unmarshal(data, &pool); err != nil {
		return nil, fmt.Errorf("parse prompts: %w", err)
	}
	seen := map[Prompt]bool{}
	mild := 0
	for i, p := range pool {
		if err := p.check(); err != nil {
			return nil, fmt.Errorf("prompt %d: %w", i+1, err)
		}
		key := Prompt{Before: p.Before, After: p.After}
		if seen[key] {
			return nil, fmt.Errorf("prompt %d: duplicate %q___%q", i+1, p.Before, p.After)
		}
		seen[key] = true
		if !p.Spicy {
			mild++
		}
	}
	if mild < MinPool {
		return nil, fmt.Errorf("%d prompts without spicy ones, need at least %d", mild, MinPool)
	}
	return pool, nil
}

func (p Prompt) check() error {
	if (p.Before == "") == (p.After == "") {
		return errors.New("exactly one of before and after must be empty, so the blank is first or last")
	}
	word := p.Before + p.After
	if strings.TrimSpace(word) != word {
		return errors.New("spaces around the word")
	}
	return nil
}

// Settings are the owner's choices for a match.
type Settings struct {
	Answer int  `json:"answer"` // seconds
	Rounds int  `json:"rounds"`
	Reveal int  `json:"reveal"` // seconds
	Spicy  bool `json:"spicy"`  // spicy prompts are shuffled in with the rest
}

var defaults = Settings{Answer: 30, Rounds: 10, Reveal: 15}

// Game is Quack & Cluck with a pool from LoadPrompts.
type Game struct {
	Pool []Prompt
}

// ID names Quack & Cluck in messages and views.
func (Game) ID() string { return "quackcluck" }

// MinPlayers is the rulebook minimum.
func (Game) MinPlayers() int { return 3 }

// MaxPlayers is the rulebook maximum: with more players, "exactly two" gets rare and "three or more" common.
func (Game) MaxPlayers() int { return 8 }

// Configure fills in the defaults for what raw leaves out and accepts only the rulebook's choices.
func (Game) Configure(raw json.RawMessage) (game.Settings, error) {
	s := defaults
	if raw != nil {
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("parse settings: %w", err)
		}
	}
	switch {
	case !slices.Contains(AnswerSeconds, s.Answer):
		return nil, fmt.Errorf("answer %d is not one of %v", s.Answer, AnswerSeconds)
	case !slices.Contains(RoundCounts, s.Rounds):
		return nil, fmt.Errorf("rounds %d is not one of %v", s.Rounds, RoundCounts)
	case !slices.Contains(RevealSeconds, s.Reveal):
		return nil, fmt.Errorf("reveal %d is not one of %v", s.Reveal, RevealSeconds)
	}
	return s, nil
}

// match holds what stays the same for a whole match, shared by every state of it.
type match struct {
	pool     []Prompt
	settings Settings
	seed     uint64
	roster   []game.Player
}

// Start begins round 1. The deck carries over from prev, this room's last match of Quack & Cluck, so prompts
// do not repeat from one match to the next.
func (g Game) Start(roster []game.Player, now time.Time, seed uint64, settings game.Settings, prev game.State) game.State {
	set, ok := settings.(Settings)
	if !ok {
		set = defaults // the room passes what Configure returned, so this is only a safe fallback
	}
	used := map[int]bool{}
	if p, ok := prev.(state); ok && len(p.m.pool) == len(g.Pool) {
		used = p.used
	}
	m := &match{pool: g.Pool, settings: set, seed: seed, roster: slices.Clone(roster)}
	s := state{m: m, used: used, offline: map[string]bool{}, totals: map[string]int{}, pairs: map[pair]int{}}
	return s.startRound(1, now)
}

// state is one moment of a match. Methods never write to a map or slice they received; anything that
// changes goes into a clone or a new one.
type state struct {
	m         *match
	round     int // 1-based
	phase     string
	phaseEnds time.Time // zero once finished
	prompt    int       // index into the pool

	used    map[int]bool      // the deck: prompts drawn since it was last reshuffled, this match and earlier ones
	answers map[string]answer // by player, this round
	read    map[string]bool   // players done with this round's reveal
	offline map[string]bool   // roster players who are offline now; absent means online

	result *result        // this round's outcome, in the reveal
	totals map[string]int // by player
	pairs  map[pair]int   // times each pair of players matched as exactly two
}

// answer is one player's submission.
type answer struct {
	text string // as typed, trimmed
	key  string // normalized: answers with the same key are the same
	at   time.Time
}

func (s state) clone() state {
	s.answers = maps.Clone(s.answers)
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
		if !s.inRoster(ev.Player) {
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

// startRound draws the round's prompt and starts its answer phase at the given time.
func (s state) startRound(round int, at time.Time) state {
	s.round = round
	s.phase = PhaseAnswer
	s.phaseEnds = at.Add(time.Duration(s.m.settings.Answer) * time.Second)
	s.prompt, s.used = s.draw()
	s.answers = map[string]answer{}
	s.read = map[string]bool{}
	s.result = nil
	return s
}

// advance ends the current phase at the given time, its deadline or the moment it ended early, and starts the
// next phase from that time, so a timer that fires late does not shorten the next phase.
func (s state) advance(at time.Time) state {
	switch s.phase {
	case PhaseAnswer:
		s = s.score()
		s.phase = PhaseReveal
		s.phaseEnds = at.Add(time.Duration(s.m.settings.Reveal) * time.Second)
	case PhaseReveal:
		if s.round >= s.m.settings.Rounds || s.online() < MinOnline {
			s.phase = PhaseFinished
			s.phaseEnds = time.Time{}
			s.result = nil
			return s
		}
		return s.startRound(s.round+1, at)
	}
	return s
}

// endEarly ends the answer phase once every online player has submitted, and the reveal once every online
// player has read it. With nobody online the phase runs to its deadline.
func (s state) endEarly(now time.Time) state {
	var done func(string) bool
	switch s.phase {
	case PhaseAnswer:
		done = func(id string) bool { _, ok := s.answers[id]; return ok }
	case PhaseReveal:
		done = func(id string) bool { return s.read[id] }
	default:
		return s
	}
	online := 0
	for _, p := range s.m.roster {
		if s.offline[p.ID] {
			continue
		}
		online++
		if !done(p.ID) {
			return s
		}
	}
	if online == 0 {
		return s
	}
	return s.advance(now)
}

func (s state) act(a game.Action, now time.Time) state {
	if !s.inRoster(a.Player) || s.Finished() || !now.Before(s.phaseEnds) {
		return s
	}
	switch {
	case a.Type == "read" && s.phase == PhaseReveal:
		next := s.clone()
		next.read[a.Player] = true
		return next.endEarly(now)
	case a.Type == "submit" && s.phase == PhaseAnswer:
		if _, done := s.answers[a.Player]; done {
			return s // final once submitted
		}
		var body struct {
			Answer string `json:"answer"`
		}
		if json.Unmarshal(a.Payload, &body) != nil {
			return s
		}
		text, ok := validAnswer(body.Answer)
		if !ok {
			return s
		}
		next := s.clone()
		next.answers[a.Player] = answer{text: text, key: normalize(text), at: now}
		return next.endEarly(now)
	}
	return s
}

// validAnswer trims an answer and accepts it when it is 1 to MaxAnswerLen printable characters with something
// left after normalizing, so an answer of only punctuation is refused.
func validAnswer(raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(text)
	if n < 1 || n > MaxAnswerLen || normalize(text) == "" {
		return "", false
	}
	for _, r := range text {
		if !unicode.IsGraphic(r) {
			return "", false
		}
	}
	return text, true
}

// online counts the roster players who are online.
func (s state) online() int {
	n := 0
	for _, p := range s.m.roster {
		if !s.offline[p.ID] {
			n++
		}
	}
	return n
}

func (s state) inRoster(id string) bool { return s.rosterIndex(id) >= 0 }

func (s state) rosterIndex(id string) int {
	return slices.IndexFunc(s.m.roster, func(p game.Player) bool { return p.ID == id })
}

func (s state) name(id string) string {
	if i := s.rosterIndex(id); i >= 0 {
		return s.m.roster[i].Name
	}
	return ""
}
