package quiz

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

var t0 = time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)

// testPool has QuestionsPerMatch questions whose correct option is always "right".
func testPool() []Question {
	pool := make([]Question, QuestionsPerMatch)
	for i := range pool {
		pool[i] = Question{
			Text:    fmt.Sprintf("question %d", i),
			Options: [Options]string{"right", "wrong 1", "wrong 2", "wrong 3"},
			Answer:  0,
		}
	}
	return pool
}

func roster(n int) []game.Player {
	players := make([]game.Player, n)
	for i := range players {
		players[i] = game.Player{ID: fmt.Sprintf("p%d", i+1), Name: fmt.Sprintf("player %d", i+1)}
	}
	return players
}

func start(players int) state {
	return startWith(Game{Pool: testPool()}, players, 42)
}

func startWith(g Game, players int, seed uint64) state {
	s, ok := g.Start(roster(players), t0, seed, Settings{}, nil).(state)
	if !ok {
		panic("not a quiz state")
	}
	return s
}

func apply(t *testing.T, s state, ev game.Event, now time.Time) state {
	t.Helper()
	next, ok := s.Apply(ev, now).(state)
	if !ok {
		t.Fatal("not a quiz state")
	}
	return next
}

// toAnswer advances from the prepare phase to the answer phase.
func toAnswer(t *testing.T, s state) state {
	t.Helper()
	if s.phase != PhasePrepare {
		t.Fatalf("phase = %s, want prepare", s.phase)
	}
	return apply(t, s, game.TimeUp{}, s.phaseEnds)
}

func choose(t *testing.T, s state, player string, choice int, now time.Time) state {
	t.Helper()
	return apply(t, s, game.Action{Player: player, Type: "answer", Payload: fmt.Appendf(nil, `{"choice":%d}`, choice)}, now)
}

func correct(s state) int { return s.questions[s.index].Answer }
func wrong(s state) int   { return (correct(s) + 1) % Options }

func view(t *testing.T, s state, viewer string) View {
	t.Helper()
	v, ok := s.View(viewer).(View)
	if !ok {
		t.Fatal("not a quiz view")
	}
	return v
}

func TestLoadQuestionsRejectsBadContent(t *testing.T) {
	valid := testPool()
	tests := map[string]func([]Question) []Question{
		"too few":          func(p []Question) []Question { return p[:QuestionsPerMatch-1] },
		"empty text":       func(p []Question) []Question { p[0].Text = ""; return p },
		"answer too large": func(p []Question) []Question { p[0].Answer = Options; return p },
		"negative answer":  func(p []Question) []Question { p[0].Answer = -1; return p },
		"empty option":     func(p []Question) []Question { p[0].Options[2] = ""; return p },
		"same option":      func(p []Question) []Question { p[0].Options[2] = p[0].Options[1]; return p },
		"same question":    func(p []Question) []Question { p[1].Text = p[0].Text; return p },
	}
	for name, breakIt := range tests {
		data, err := json.Marshal(breakIt(slices.Clone(valid)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := LoadQuestions(data); err == nil {
			t.Errorf("%s: loaded without an error", name)
		}
	}
	if _, err := LoadQuestions([]byte(`[`)); err == nil {
		t.Error("broken JSON loaded without an error")
	}
	data, err := json.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadQuestions(data); err != nil {
		t.Errorf("a valid pool failed: %v", err)
	}
}

// The seed decides everything random, so a match can be replayed.
func TestSameSeedSameMatch(t *testing.T) {
	pool := append(testPool(), testPool()...) // more questions than one match uses
	for i := range pool {
		pool[i].Text = fmt.Sprintf("question %d", i)
	}
	g := Game{Pool: pool}
	a, b := startWith(g, 2, 7), startWith(g, 2, 7)
	if !slices.Equal(a.questions, b.questions) {
		t.Fatal("the same seed drew different questions")
	}
	c := startWith(g, 2, 8)
	if slices.Equal(a.questions, c.questions) {
		t.Fatal("a different seed drew the same questions in the same order")
	}
}

func TestShuffledOptionsKeepTheAnswer(t *testing.T) {
	s := start(2)
	moved := false
	for _, q := range s.questions {
		if q.Options[q.Answer] != "right" {
			t.Fatalf("%q: answer points at %q", q.Text, q.Options[q.Answer])
		}
		moved = moved || q.Answer != 0
	}
	if !moved {
		t.Fatal("the correct option is first in every question; options were not shuffled")
	}
}

func TestPhasesFollowTheClock(t *testing.T) {
	s := start(2)
	now := t0
	for i := range QuestionsPerMatch {
		for _, step := range []struct {
			phase string
			lasts time.Duration
		}{{PhasePrepare, PrepareFor}, {PhaseAnswer, AnswerFor}, {PhaseReveal, RevealFor}} {
			if s.phase != step.phase || s.index != i {
				t.Fatalf("question %d: phase %s, want %s", s.index+1, s.phase, step.phase)
			}
			now = now.Add(step.lasts)
			if d, ok := s.Deadline(); !ok || !d.Equal(now) {
				t.Fatalf("question %d %s: deadline %v, want %v", i+1, s.phase, d, now)
			}
			if early := apply(t, s, game.TimeUp{}, now.Add(-time.Millisecond)); early.phase != s.phase {
				t.Fatal("an early TimeUp changed the phase")
			}
			s = apply(t, s, game.TimeUp{}, now)
		}
	}
	if !s.Finished() || s.phase != PhaseFinished {
		t.Fatalf("phase = %s after the last question, want finished", s.phase)
	}
	if _, ok := s.Deadline(); ok {
		t.Fatal("a finished match still has a deadline")
	}
}

// A timer that fires late must not move the following deadlines.
func TestLateTimerDoesNotShiftTheSchedule(t *testing.T) {
	s := start(2)
	s = apply(t, s, game.TimeUp{}, t0.Add(PrepareFor+2*time.Second))
	if want := t0.Add(PrepareFor + AnswerFor); !s.phaseEnds.Equal(want) {
		t.Fatalf("answer ends %v, want %v", s.phaseEnds, want)
	}
}

func TestScoring(t *testing.T) {
	s := toAnswer(t, start(4))
	opened := t0.Add(PrepareFor)
	s = choose(t, s, "p1", correct(s), opened)                  // all the time left
	s = choose(t, s, "p2", correct(s), opened.Add(AnswerFor/2)) // half left
	s = choose(t, s, "p3", wrong(s), opened)                    // wrong
	s = choose(t, s, "p4", correct(s), opened.Add(AnswerFor))   // too late
	want := map[string]int{"p1": 1000, "p2": 750, "p3": 0}
	for id, points := range want {
		if a, ok := s.answers[id]; !ok || a.points != points {
			t.Errorf("%s: %+v, want %d points", id, s.answers[id], points)
		}
	}
	if _, ok := s.answers["p4"]; ok {
		t.Error("an answer at the deadline was accepted")
	}
}

func TestAnswersAreFinal(t *testing.T) {
	s := toAnswer(t, start(2))
	now := t0.Add(PrepareFor)
	s = choose(t, s, "p1", wrong(s), now)
	s = choose(t, s, "p1", correct(s), now)
	if s.answers["p1"].choice != wrong(s) {
		t.Fatal("a second answer replaced the first")
	}
}

func TestOnlyPlayersAnswerAndOnlyInTime(t *testing.T) {
	s := start(2)
	if got := choose(t, s, "p1", 0, t0); len(got.answers) != 0 {
		t.Fatal("an answer during prepare was accepted")
	}
	s = toAnswer(t, s)
	now := t0.Add(PrepareFor)
	for _, ev := range []game.Action{
		{Player: "spectator", Type: "answer", Payload: []byte(`{"choice":0}`)},
		{Player: "p1", Type: "answer", Payload: []byte(`{"choice":4}`)},
		{Player: "p1", Type: "answer", Payload: []byte(`{"choice":-1}`)},
		{Player: "p1", Type: "answer", Payload: []byte(`{}`)},
		{Player: "p1", Type: "answer", Payload: []byte(`not json`)},
		{Player: "p1", Type: "other", Payload: []byte(`{"choice":0}`)},
	} {
		if got := apply(t, s, ev, now); len(got.answers) != 0 {
			t.Errorf("%s %s was accepted", ev.Player, ev.Payload)
		}
	}
}

func TestRevealsEarlyWhenEveryOnlinePlayerAnswered(t *testing.T) {
	now := t0.Add(PrepareFor + time.Second)
	s := toAnswer(t, start(3))
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, now)
	s = choose(t, s, "p1", 0, now)
	if s.phase != PhaseAnswer {
		t.Fatal("revealed before p2 answered")
	}
	s = choose(t, s, "p2", 0, now)
	if s.phase != PhaseReveal || !s.phaseEnds.Equal(now.Add(RevealFor)) {
		t.Fatalf("phase %s until %v, want reveal until %v", s.phase, s.phaseEnds, now.Add(RevealFor))
	}
}

// The last player who has not answered leaves: nobody is left to wait for.
func TestRevealsWhenLastUnansweredPlayerLeaves(t *testing.T) {
	now := t0.Add(PrepareFor + time.Second)
	s := toAnswer(t, start(2))
	s = choose(t, s, "p1", 0, now)
	s = apply(t, s, game.Presence{Player: "p2", Online: false}, now)
	if s.phase != PhaseReveal {
		t.Fatalf("phase = %s, want reveal", s.phase)
	}
}

func TestNobodyOnlineWaitsForTheDeadline(t *testing.T) {
	now := t0.Add(PrepareFor + time.Second)
	s := toAnswer(t, start(2))
	s = apply(t, s, game.Presence{Player: "p1", Online: false}, now)
	s = apply(t, s, game.Presence{Player: "p2", Online: false}, now)
	if s.phase != PhaseAnswer {
		t.Fatalf("phase = %s with nobody online, want answer until the deadline", s.phase)
	}
}

func TestSpectatorPresenceDoesNotEndTheQuestion(t *testing.T) {
	now := t0.Add(PrepareFor + time.Second)
	s := toAnswer(t, start(2))
	s = choose(t, s, "p1", 0, now)
	s = apply(t, s, game.Presence{Player: "spectator", Online: false}, now)
	if s.phase != PhaseAnswer {
		t.Fatal("a spectator going offline ended the question")
	}
	if v := view(t, s, "p1"); v.Online != 2 {
		t.Fatalf("online = %d, want 2: a spectator was counted as a player", v.Online)
	}
}

// Decision 2: nothing about the answer leaves the server before the reveal.
func TestAnswerStaysHiddenUntilReveal(t *testing.T) {
	s := start(2)
	if v := view(t, s, "p1"); v.Question != nil {
		t.Fatal("the question was shown during prepare")
	}
	s = toAnswer(t, s)
	now := t0.Add(PrepareFor)
	s = choose(t, s, "p1", wrong(s), now)

	for _, viewer := range []string{"p1", "p2", "spectator"} {
		v := view(t, s, viewer)
		if v.Correct != nil || v.YourPoints != nil || v.Leaderboard != nil || v.Counts != nil || v.Ahead != nil || v.Streak != nil {
			t.Fatalf("%s sees the answer or scores before the reveal: %+v", viewer, v)
		}
		if v.Question == nil || v.Answered != 1 || v.Online != 2 {
			t.Fatalf("%s: %+v, want the question and 1 of 2 answered", viewer, v)
		}
		if viewer != "p1" && v.YourChoice != nil {
			t.Fatalf("%s sees p1's choice", viewer)
		}
	}
	if v := view(t, s, "p1"); v.YourChoice == nil || *v.YourChoice != wrong(s) {
		t.Fatal("p1 does not see their own choice")
	}
}

func TestRevealShowsAnswerPointsAndRanking(t *testing.T) {
	s := toAnswer(t, start(3))
	opened := t0.Add(PrepareFor)
	s = choose(t, s, "p1", correct(s), opened.Add(AnswerFor/2))
	s = choose(t, s, "p2", correct(s), opened.Add(AnswerFor/2))
	s = choose(t, s, "p3", correct(s), opened)

	v := view(t, s, "p2")
	if v.Phase != PhaseReveal || v.Correct == nil || *v.Correct != correct(s) || v.YourPoints == nil || *v.YourPoints != 750 {
		t.Fatalf("view = %+v, want the reveal with 750 points", v)
	}
	want := []Rank{
		{Player: "p3", Name: "player 3", Score: 1000, Place: 1},
		{Player: "p1", Name: "player 1", Score: 750, Place: 2},
		{Player: "p2", Name: "player 2", Score: 750, Place: 2}, // a tie shares the place
	}
	if !slices.Equal(v.Leaderboard, want) {
		t.Fatalf("leaderboard = %+v, want %+v", v.Leaderboard, want)
	}
	if sv := view(t, s, "spectator"); sv.YourPoints != nil || !sv.Spectator {
		t.Fatalf("spectator view = %+v", sv)
	}
}

func TestRevealCountsChoicesWithoutNamingThem(t *testing.T) {
	s := toAnswer(t, start(3))
	opened := t0.Add(PrepareFor)
	s = choose(t, s, "p1", correct(s), opened)
	s = choose(t, s, "p2", correct(s), opened)
	s = choose(t, s, "p3", wrong(s), opened)

	want := make([]int, Options)
	want[correct(s)] = 2
	want[wrong(s)] = 1
	for _, viewer := range []string{"p1", "spectator"} {
		if got := view(t, s, viewer).Counts; !slices.Equal(got, want) {
			t.Fatalf("%s sees counts %v, want %v", viewer, got, want)
		}
	}
}

func TestAheadIsTheNearestHigherScore(t *testing.T) {
	s := toAnswer(t, start(3))
	opened := t0.Add(PrepareFor)
	s = choose(t, s, "p1", correct(s), opened.Add(AnswerFor/2)) // 750
	s = choose(t, s, "p2", correct(s), opened.Add(AnswerFor/2)) // 750, tied with p1
	s = choose(t, s, "p3", correct(s), opened)                  // 1000

	// p2 is level with p1, so the player to catch is p3, not the tied player listed just above.
	if got := view(t, s, "p2").Ahead; got == nil || *got != (Ahead{Name: "player 3", Place: 1, Gap: 250}) {
		t.Fatalf("p2 ahead = %+v, want player 3 in first place, 250 points away", got)
	}
	if got := view(t, s, "p3").Ahead; got != nil {
		t.Fatalf("the leader sees %+v ahead, want nobody", got)
	}
	if got := view(t, s, "spectator").Ahead; got != nil {
		t.Fatalf("a spectator sees %+v ahead", got)
	}
}

func TestStreakCountsCorrectAnswersInARow(t *testing.T) {
	s := start(2)
	// p1 answers right, right, wrong, right, then not at all; p2 always answers so questions end early.
	plan := []int{1, 1, 0, 1, -1}
	want := []int{1, 2, 0, 1, 0}
	for i, right := range plan {
		s = toAnswer(t, s)
		opened := s.phaseEnds.Add(-AnswerFor)
		switch right {
		case 1:
			s = choose(t, s, "p1", correct(s), opened)
		case 0:
			s = choose(t, s, "p1", wrong(s), opened)
		}
		s = choose(t, s, "p2", wrong(s), opened)
		if s.phase != PhaseReveal {
			s = apply(t, s, game.TimeUp{}, s.phaseEnds)
		}
		if got := view(t, s, "p1").Streak; got == nil || *got != want[i] {
			t.Fatalf("question %d: streak = %v, want %d", i+1, got, want[i])
		}
		s = apply(t, s, game.TimeUp{}, s.phaseEnds) // the reveal ends
	}
}

func TestLeaderboardIsTopFivePlusViewer(t *testing.T) {
	s := toAnswer(t, start(7))
	opened := t0.Add(PrepareFor)
	for i := 1; i <= 6; i++ {
		s = choose(t, s, fmt.Sprintf("p%d", i), correct(s), opened.Add(time.Duration(i)*time.Second))
	}
	s = choose(t, s, "p7", wrong(s), opened)

	ids := func(ranks []Rank) []string {
		var out []string
		for _, r := range ranks {
			out = append(out, r.Player)
		}
		return out
	}
	if got := ids(view(t, s, "p7").Leaderboard); !slices.Equal(got, []string{"p1", "p2", "p3", "p4", "p5", "p7"}) {
		t.Fatalf("p7 sees %v, want the top five and p7", got)
	}
	if got := ids(view(t, s, "p2").Leaderboard); !slices.Equal(got, []string{"p1", "p2", "p3", "p4", "p5"}) {
		t.Fatalf("p2 sees %v, want only the top five", got)
	}
	if got := ids(view(t, s, "spectator").Leaderboard); len(got) != LeaderboardSize {
		t.Fatalf("a spectator sees %v, want the top five", got)
	}
}

func TestScoresAddUpOverTheMatch(t *testing.T) {
	s := start(2)
	for range QuestionsPerMatch {
		s = toAnswer(t, s)
		s = choose(t, s, "p1", correct(s), s.phaseEnds.Add(-AnswerFor)) // 1000 each
		s = choose(t, s, "p2", wrong(s), s.phaseEnds.Add(-AnswerFor))
		s = apply(t, s, game.TimeUp{}, s.phaseEnds) // reveal ends
	}
	if !s.Finished() {
		t.Fatalf("phase = %s, want finished", s.phase)
	}
	v := view(t, s, "p2")
	if v.Question != nil || len(v.Leaderboard) != 2 || v.Leaderboard[0].Score != 1000*QuestionsPerMatch {
		t.Fatalf("final view = %+v, want p1 first with %d", v, 1000*QuestionsPerMatch)
	}
}

// Old states never change, so a view built from one may be read by another goroutine.
func TestApplyLeavesTheOldStateAlone(t *testing.T) {
	s := toAnswer(t, start(2))
	now := t0.Add(PrepareFor)
	before := s
	s = choose(t, s, "p1", correct(s), now)
	if len(before.answers) != 0 {
		t.Fatal("answering changed the previous state's answers")
	}
	s = choose(t, s, "p2", correct(s), now)
	revealed := s
	s = apply(t, s, game.TimeUp{}, s.phaseEnds)
	if revealed.scores["p1"] != 0 || len(revealed.answers) != 2 || revealed.streaks["p1"] != 0 {
		t.Fatal("moving on changed the revealed state's scores, answers or streaks")
	}
	offline := apply(t, s, game.Presence{Player: "p1", Online: false}, now)
	if s.offline["p1"] || !offline.offline["p1"] {
		t.Fatal("presence changed the previous state")
	}
}
