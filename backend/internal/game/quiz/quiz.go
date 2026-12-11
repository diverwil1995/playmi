// Package quiz implements the rules in docs/games/quiz.md.
package quiz

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// Defaults from the rulebook.
const (
	QuestionsPerMatch = 10
	PrepareFor        = 3 * time.Second
	AnswerFor         = 15 * time.Second
	RevealFor         = 5 * time.Second
	LeaderboardSize   = 5
	Options           = 4
	basePoints        = 500 // for any correct answer
	speedPoints       = 500 // scaled by the fraction of time left
)

// Phases, in the order a question goes through them.
const (
	PhasePrepare  = "prepare"
	PhaseAnswer   = "answer"
	PhaseReveal   = "reveal"
	PhaseFinished = "finished"
)

// Question is one question as it is stored. Answer is the index of the correct option.
type Question struct {
	Text    string          `json:"text"`
	Options [Options]string `json:"options"`
	Answer  int             `json:"answer"`
}

// LoadQuestions parses and checks a question pool in the content file format.
func LoadQuestions(data []byte) ([]Question, error) {
	var pool []Question
	if err := json.Unmarshal(data, &pool); err != nil {
		return nil, fmt.Errorf("parse questions: %w", err)
	}
	if len(pool) < QuestionsPerMatch {
		return nil, fmt.Errorf("%d questions, need at least %d", len(pool), QuestionsPerMatch)
	}
	seen := map[string]bool{}
	for i, q := range pool {
		if err := q.check(); err != nil {
			return nil, fmt.Errorf("question %d: %w", i+1, err)
		}
		if seen[q.Text] {
			return nil, fmt.Errorf("question %d: duplicate %q", i+1, q.Text)
		}
		seen[q.Text] = true
	}
	return pool, nil
}

func (q Question) check() error {
	if q.Text == "" {
		return errors.New("empty text")
	}
	if q.Answer < 0 || q.Answer >= Options {
		return fmt.Errorf("answer %d is not an option index", q.Answer)
	}
	seen := map[string]bool{}
	for _, o := range q.Options {
		if o == "" || seen[o] {
			return errors.New("options must be non-empty and different")
		}
		seen[o] = true
	}
	return nil
}

// Game is the quiz with a question pool.
type Game struct {
	Pool []Question
}

// ID names the quiz in messages and views.
func (Game) ID() string { return "quiz" }

// MinPlayers is the rulebook minimum.
func (Game) MinPlayers() int { return 2 }

// MaxPlayers is the room's limit: the rulebook sets none of its own.
func (Game) MaxPlayers() int { return 50 }

// Settings is empty: the rulebook gives the owner nothing to choose yet.
type Settings struct{}

// Configure accepts any settings, since there are none to check.
func (Game) Configure(json.RawMessage) (game.Settings, error) { return Settings{}, nil }

// Start draws the match's questions and shuffles their options, all from seed, and announces question 1.
func (g Game) Start(roster []game.Player, now time.Time, seed uint64, _ game.Settings, _ game.State) game.State {
	rng := rand.New(rand.NewPCG(seed, seed))
	order := rng.Perm(len(g.Pool))
	questions := make([]Question, 0, QuestionsPerMatch)
	for _, i := range order[:min(QuestionsPerMatch, len(order))] {
		questions = append(questions, shuffleOptions(g.Pool[i], rng))
	}
	roster = slices.Clone(roster)
	scores := make(map[string]int, len(roster))
	for _, p := range roster {
		scores[p.ID] = 0
	}
	return state{
		roster:    roster,
		questions: questions,
		phase:     PhasePrepare,
		phaseEnds: now.Add(PrepareFor),
		answers:   map[string]answer{},
		scores:    scores,
		streaks:   map[string]int{},
		offline:   map[string]bool{},
	}
}

func shuffleOptions(q Question, rng *rand.Rand) Question {
	perm := rng.Perm(Options) // perm[new position] = old position
	var out Question
	out.Text = q.Text
	for to, from := range perm {
		out.Options[to] = q.Options[from]
		if from == q.Answer {
			out.Answer = to
		}
	}
	return out
}

type answer struct {
	choice int
	points int
}

// state is one match. Methods never write to a map they received; anything that changes goes into a clone.
// roster and questions never change after Start, so clones share them.
type state struct {
	roster    []game.Player
	questions []Question
	index     int // the current question, 0-based
	phase     string
	phaseEnds time.Time         // zero once finished
	answers   map[string]answer // to the current question, by player ID
	scores    map[string]int    // totals before the current question
	streaks   map[string]int    // correct answers in a row before the current question
	offline   map[string]bool   // roster players who are offline now; absent means online
}

func (s state) clone() state {
	s.answers = maps.Clone(s.answers)
	s.scores = maps.Clone(s.scores)
	s.streaks = maps.Clone(s.streaks)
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
		return s.advance()
	case game.Action:
		if ev.Type != "answer" {
			return s
		}
		var body struct {
			Choice *int `json:"choice"`
		}
		if json.Unmarshal(ev.Payload, &body) != nil || body.Choice == nil {
			return s
		}
		return s.answer(ev.Player, *body.Choice, now)
	case game.Presence:
		if !s.inRoster(ev.Player) {
			return s // spectators do not affect the match
		}
		next := s.clone()
		if ev.Online {
			delete(next.offline, ev.Player)
		} else {
			next.offline[ev.Player] = true
		}
		return next.endAnswerIfDone(now)
	}
	return s
}

// advance moves to the next phase once the current one's time is up. It starts the next phase at the
// deadline rather than at now, so a timer that fires late does not shorten or stretch the next phase.
func (s state) advance() state {
	next := s.clone()
	switch s.phase {
	case PhasePrepare:
		next.phase = PhaseAnswer
		next.phaseEnds = s.phaseEnds.Add(AnswerFor)
	case PhaseAnswer:
		next = next.reveal(s.phaseEnds)
	case PhaseReveal:
		for id, a := range next.answers {
			next.scores[id] += a.points
		}
		for _, p := range s.roster {
			next.streaks[p.ID] = s.streak(p.ID)
		}
		next.answers = map[string]answer{}
		if s.index+1 >= len(s.questions) {
			next.phase = PhaseFinished
			next.phaseEnds = time.Time{}
		} else {
			next.index++
			next.phase = PhasePrepare
			next.phaseEnds = s.phaseEnds.Add(PrepareFor)
		}
	}
	return next
}

func (s state) reveal(at time.Time) state {
	s.phase = PhaseReveal
	s.phaseEnds = at.Add(RevealFor)
	return s
}

// answer records a player's choice. Answers are final, and the time is when the server received the answer.
func (s state) answer(player string, choice int, now time.Time) state {
	if s.phase != PhaseAnswer || !now.Before(s.phaseEnds) || !s.inRoster(player) {
		return s
	}
	if _, done := s.answers[player]; done || choice < 0 || choice >= Options {
		return s
	}
	points := 0
	if choice == s.questions[s.index].Answer {
		left := s.phaseEnds.Sub(now)
		points = basePoints + int(int64(speedPoints)*int64(left)/int64(AnswerFor))
	}
	next := s.clone()
	next.answers[player] = answer{choice: choice, points: points}
	return next.endAnswerIfDone(now)
}

// endAnswerIfDone reveals early once every online player has answered. With nobody online the question
// runs to its deadline.
func (s state) endAnswerIfDone(now time.Time) state {
	if s.phase != PhaseAnswer {
		return s
	}
	online := 0
	for _, p := range s.roster {
		if s.offline[p.ID] {
			continue
		}
		online++
		if _, done := s.answers[p.ID]; !done {
			return s
		}
	}
	if online == 0 {
		return s
	}
	return s.reveal(now)
}

// streak is how many questions in a row the player has answered correctly, counting the current one once it
// has been answered; a wrong or missing answer resets it.
func (s state) streak(player string) int {
	a, ok := s.answers[player]
	if !ok || a.choice != s.questions[s.index].Answer {
		return 0
	}
	return s.streaks[player] + 1
}

func (s state) inRoster(id string) bool {
	return slices.ContainsFunc(s.roster, func(p game.Player) bool { return p.ID == id })
}
