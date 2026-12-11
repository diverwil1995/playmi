package quackcluck

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

var t0 = time.Date(2026, 12, 11, 20, 0, 0, 0, time.UTC)

// pool returns mild prompts w0___, w1___, ... followed by spicy ones s0___, s1___, ...
func pool(mild, spicy int) []Prompt {
	var p []Prompt
	for i := range mild {
		p = append(p, Prompt{Before: fmt.Sprintf("w%d", i)})
	}
	for i := range spicy {
		p = append(p, Prompt{After: fmt.Sprintf("s%d", i), Spicy: true})
	}
	return p
}

func roster(n int) []game.Player {
	players := make([]game.Player, n)
	for i := range players {
		players[i] = game.Player{ID: fmt.Sprintf("p%d", i+1), Name: fmt.Sprintf("player %d", i+1)}
	}
	return players
}

func startWith(t *testing.T, g Game, players int, seed uint64, settings Settings, prev game.State) state {
	t.Helper()
	s, ok := g.Start(roster(players), t0, seed, settings, prev).(state)
	if !ok {
		t.Fatal("not a Quack & Cluck state")
	}
	return s
}

func start(t *testing.T, players int) state {
	return startWith(t, Game{Pool: pool(MinPool, 10)}, players, 42, defaults, nil)
}

func apply(t *testing.T, s state, ev game.Event, now time.Time) state {
	t.Helper()
	next, ok := s.Apply(ev, now).(state)
	if !ok {
		t.Fatal("not a Quack & Cluck state")
	}
	return next
}

func submit(t *testing.T, s state, player, text string, now time.Time) state {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"answer": text})
	if err != nil {
		t.Fatal(err)
	}
	return apply(t, s, game.Action{Player: player, Type: "submit", Payload: payload}, now)
}

func read(t *testing.T, s state, player string, now time.Time) state {
	t.Helper()
	return apply(t, s, game.Action{Player: player, Type: "read"}, now)
}

// timeUp moves to the next phase at its deadline.
func timeUp(t *testing.T, s state, want string) state {
	t.Helper()
	next := apply(t, s, game.TimeUp{}, s.phaseEnds)
	if next.phase != want {
		t.Fatalf("after %s came %s, want %s", s.phase, next.phase, want)
	}
	return next
}

func viewOf(t *testing.T, s state, viewer string) View {
	t.Helper()
	v, ok := s.View(viewer).(View)
	if !ok {
		t.Fatal("not a Quack & Cluck view")
	}
	return v
}

// answerAll has player i submit answers[i] one second apart; an empty answer submits nothing.
func answerAll(t *testing.T, s state, answers ...string) state {
	t.Helper()
	for i, a := range answers {
		if a != "" {
			s = submit(t, s, fmt.Sprintf("p%d", i+1), a, t0.Add(time.Duration(i+1)*time.Second))
		}
	}
	return s
}

func TestLoadPromptsAcceptsAPool(t *testing.T) {
	data, err := json.Marshal(pool(MinPool, 3))
	if err != nil {
		t.Fatal(err)
	}
	p, err := LoadPrompts(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != MinPool+3 || !p[MinPool].Spicy {
		t.Fatalf("loaded %d prompts, want %d with the spicy ones last", len(p), MinPool+3)
	}
}

func TestLoadPromptsRejects(t *testing.T) {
	// Every case has enough mild prompts, so only the check it is named after can reject it.
	enough := pool(MinPool, 0)
	tests := []struct {
		name   string
		extra  []Prompt
		remove int
	}{
		{"both sides empty", []Prompt{{}}, 0},
		{"both sides filled", []Prompt{{Before: "a", After: "b"}}, 0},
		{"spaces around the word", []Prompt{{Before: " x"}}, 0},
		{"a duplicate", []Prompt{{Before: "w0"}}, 0},
		{"a duplicate that differs only in spice", []Prompt{{Before: "w0", Spicy: true}}, 0},
		{"too few mild prompts", []Prompt{{Before: "x", Spicy: true}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(append(slices.Clone(enough[tt.remove:]), tt.extra...))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := LoadPrompts(data); err == nil {
				t.Fatal("accepted")
			}
		})
	}
	if _, err := LoadPrompts([]byte("[")); err == nil {
		t.Fatal("accepted a file that is not JSON")
	}
}

func TestConfigure(t *testing.T) {
	got, err := Game{}.Configure(nil)
	if err != nil || got != defaults {
		t.Fatalf("defaults %+v, %v; want %+v", got, err, defaults)
	}
	got, err = Game{}.Configure(json.RawMessage(`{"rounds":5,"spicy":true}`))
	if want := (Settings{Answer: 30, Rounds: 5, Reveal: 15, Spicy: true}); err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	for _, raw := range []string{`{"answer":25}`, `{"rounds":7}`, `{"reveal":0}`, `{`} {
		if _, err := (Game{}).Configure(json.RawMessage(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

// u builds a string from code points, so this file stays ASCII (archtest) whatever the formatter does to escapes.
func u(runes ...rune) string { return string(runes) }

func TestNormalize(t *testing.T) {
	tests := []struct {
		a, b string
		why  string
	}{
		{"Cat", "cat", "case"},
		{u(0xFF23, 0xFF41, 0xFF54), "cat", "full-width letters"},
		{"hot dog", "hotdog", "inner space"},
		{"hot" + u(0x3000) + "dog", "hotdog", "ideographic space"},
		{u(0x8CD3, 0x679C, 0xFF01), u(0x8CD3, 0x679C), "full-width exclamation mark"},
		{u(0xFF76), u(0x30AB), "half-width katakana"},
	}
	for _, tt := range tests {
		if normalize(tt.a) != normalize(tt.b) {
			t.Errorf("%s: %q and %q normalize to %q and %q, want the same", tt.why, tt.a, tt.b, normalize(tt.a), normalize(tt.b))
		}
	}
	// No Traditional and Simplified folding, and typos stay different.
	for _, pair := range [][2]string{{u(0x9EDE), u(0x70B9)}, {"cat", "cta"}} {
		if normalize(pair[0]) == normalize(pair[1]) {
			t.Errorf("%q and %q count as the same", pair[0], pair[1])
		}
	}
}

func TestSubmitChecksTheAnswer(t *testing.T) {
	s := start(t, 3)
	at := t0.Add(time.Second)
	for _, bad := range []string{"", "   ", "?!", u(0xFF01, 0x3002), strings.Repeat("a", MaxAnswerLen+1), "a\nb"} {
		if next := submit(t, s, "p1", bad, at); len(next.answers) != 0 {
			t.Errorf("accepted %q", bad)
		}
	}
	long := strings.Repeat(u(0x9D28), MaxAnswerLen) // 12 characters, 36 bytes
	s = submit(t, s, "p1", "  "+long+"  ", at)
	if got := s.answers["p1"].text; got != long {
		t.Fatalf("stored %q, want it trimmed to %q", got, long)
	}
	if s = submit(t, s, "p1", "other", at); s.answers["p1"].text != long {
		t.Fatal("a second submission replaced the first; an answer is final once submitted")
	}
	if s = submit(t, s, "spectator", "x", at); len(s.answers) != 1 {
		t.Fatal("a spectator's answer was accepted")
	}
	if s = submit(t, s, "p2", "late", s.phaseEnds); len(s.answers) != 1 {
		t.Fatal("an answer at the deadline was accepted")
	}
}

func TestAnswerPhaseEndsOnceEveryOnlinePlayerSubmitted(t *testing.T) {
	s := start(t, 3)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, t0)
	s = answerAll(t, s, "a", "b")
	if s.phase != PhaseReveal {
		t.Fatalf("phase %s, want reveal: the offline player does not hold it up", s.phase)
	}
	if want := t0.Add(2*time.Second + 15*time.Second); !s.phaseEnds.Equal(want) {
		t.Fatalf("reveal ends %v, want %v: it starts when the last answer arrived", s.phaseEnds, want)
	}
}

func TestReturningPlayerMayStillAnswer(t *testing.T) {
	s := start(t, 3)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, t0)
	s = submit(t, s, "p1", "a", t0.Add(time.Second))
	s = apply(t, s, game.Presence{Player: "p3", Online: true}, t0.Add(2*time.Second))
	s = submit(t, s, "p2", "b", t0.Add(3*time.Second))
	if s.phase != PhaseAnswer {
		t.Fatal("the answer phase ended while a returning player had not answered")
	}
	s = submit(t, s, "p3", "c", t0.Add(4*time.Second))
	if s.phase != PhaseReveal || len(s.answers) != 3 {
		t.Fatalf("phase %s with %d answers, want the reveal with all three", s.phase, len(s.answers))
	}
}

func TestScoringAndRevealOrder(t *testing.T) {
	// p1 and p5 match as two (3 points each), p2, p3 and p6 as three (1 each), p4 alone (0), p7 does not answer.
	s := start(t, 7)
	s = answerAll(t, s, "Cat", "dog", "DOG", "fish", "cat!", "d o g", "")
	s = timeUp(t, s, PhaseReveal)

	v := viewOf(t, s, "p1")
	type line struct {
		answer  string
		players string
		points  int
	}
	var got []line
	for _, g := range v.Groups {
		var ids []string
		for _, p := range g.Players {
			ids = append(ids, p.Player)
		}
		got = append(got, line{g.Answer, strings.Join(ids, " "), g.Points})
	}
	want := []line{{"Cat", "p1 p5", PairPoints}, {"dog", "p2 p3 p6", CrowdPoints}, {"fish", "p4", 0}}
	if !slices.Equal(got, want) {
		t.Fatalf("groups %v, want %v", got, want)
	}
	if len(v.Missing) != 1 || v.Missing[0].Player != "p7" {
		t.Fatalf("missing %v, want p7", v.Missing)
	}
	wantTotals := map[string]int{"p1": 3, "p5": 3, "p2": 1, "p3": 1, "p6": 1, "p4": 0, "p7": 0}
	var order []string
	for _, st := range v.Standings {
		order = append(order, fmt.Sprintf("%s:%d/%d@%d", st.Player, st.Total, st.Round, st.Place))
		if st.Total != wantTotals[st.Player] || st.Round != wantTotals[st.Player] {
			t.Errorf("%s has %d total, %d this round; want %d", st.Player, st.Total, st.Round, wantTotals[st.Player])
		}
	}
	if want := "p1:3/3@1 p5:3/3@1 p2:1/1@3 p3:1/1@3 p6:1/1@3 p4:0/0@6 p7:0/0@6"; strings.Join(order, " ") != want {
		t.Fatalf("standings %s, want %s", strings.Join(order, " "), want)
	}
}

func TestAnswersStayHiddenUntilTheReveal(t *testing.T) {
	s := start(t, 3)
	s = submit(t, s, "p1", "secret", t0.Add(time.Second))
	for _, viewer := range []string{"p1", "p2", "spectator"} {
		v := viewOf(t, s, viewer)
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if viewer != "p1" && strings.Contains(string(data), "secret") {
			t.Errorf("%s sees another player's answer before the reveal: %s", viewer, data)
		}
		if len(v.Submitted) != 1 || v.Submitted[0].Player != "p1" {
			t.Errorf("%s sees submitted %v, want p1", viewer, v.Submitted)
		}
	}
	if v := viewOf(t, s, "p1"); v.YourAnswer != "secret" {
		t.Fatalf("p1 sees their answer as %q", v.YourAnswer)
	}
	if v := viewOf(t, s, "spectator"); !v.Spectator || v.Prompt == nil {
		t.Fatalf("spectator view %+v, want a spectator who sees the prompt", v)
	}
}

func TestRevealEndsOnceEveryOnlinePlayerRead(t *testing.T) {
	s := start(t, 3)
	s = answerAll(t, s, "a", "b", "c")
	at := t0.Add(5 * time.Second)
	s = read(t, s, "spectator", at)
	s = read(t, s, "p1", at)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, at)
	if s.phase != PhaseReveal || viewOf(t, s, "p2").Read != 1 {
		t.Fatalf("phase %s, read %d; want the reveal with p1 done", s.phase, viewOf(t, s, "p2").Read)
	}
	s = read(t, s, "p2", at)
	if s.phase != PhaseAnswer || s.round != 2 {
		t.Fatalf("phase %s round %d, want round 2's answer phase", s.phase, s.round)
	}
}

func TestMatchLastsTheChosenRounds(t *testing.T) {
	g := Game{Pool: pool(MinPool, 0)}
	s := startWith(t, g, 3, 1, Settings{Answer: 20, Rounds: 5, Reveal: 10}, nil)
	for round := 1; round <= 5; round++ {
		if s.round != round {
			t.Fatalf("round %d, want %d", s.round, round)
		}
		s = timeUp(t, s, PhaseReveal)
		if round < 5 {
			s = timeUp(t, s, PhaseAnswer)
		}
	}
	s = timeUp(t, s, PhaseFinished)
	if !s.Finished() {
		t.Fatal("not finished after 5 rounds")
	}
	if _, ok := s.Deadline(); ok {
		t.Fatal("a finished match has a deadline")
	}
}

func TestTooFewOnlineEndsTheMatch(t *testing.T) {
	s := start(t, 3)
	s = answerAll(t, s, "a", "a", "b")
	s = apply(t, s, game.Presence{Player: "p2", Online: false}, t0.Add(5*time.Second))
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, t0.Add(5*time.Second))
	s = timeUp(t, s, PhaseFinished)
	v := viewOf(t, s, "p1")
	if v.Standings[0].Total != PairPoints || v.Standings[1].Total != PairPoints {
		t.Fatalf("standings %+v, want the totals kept", v.Standings)
	}
}

func TestBestPartners(t *testing.T) {
	s := start(t, 4)
	// Round 1: p1 and p2 match. Round 2: p3 and p4 match. Round 3: p1 and p2 again. Round 4: nobody.
	for _, answers := range [][]string{{"a", "a", "b", "c"}, {"a", "b", "c", "c"}, {"x", "x", "y", "z"}, {"a", "b", "c", "d"}} {
		s = answerAll(t, s, answers...)
		s = timeUp(t, s, PhaseAnswer)
	}
	s.m.settings.Rounds = s.round // end after this round
	s = timeUp(t, s, PhaseReveal)
	s = timeUp(t, s, PhaseFinished)
	v := viewOf(t, s, "p3")
	if len(v.BestPartners) != 1 || v.BestPartners[0].Players[0].Player != "p1" || v.BestPartners[0].Players[1].Player != "p2" ||
		v.BestPartners[0].Times != 2 {
		t.Fatalf("best partners %+v, want p1 and p2 twice", v.BestPartners)
	}
}

func TestBestPartnersTiedAndNone(t *testing.T) {
	g := Game{Pool: pool(MinPool, 0)}
	short := Settings{Answer: 20, Rounds: 5, Reveal: 10}
	s := startWith(t, g, 4, 1, short, nil)
	s.m.settings.Rounds = 1
	s = answerAll(t, s, "a", "a", "b", "b") // everyone answered, so the reveal has started
	s = timeUp(t, s, PhaseFinished)
	if v := viewOf(t, s, "p1"); len(v.BestPartners) != 2 || v.BestPartners[1].Players[0].Player != "p3" {
		t.Fatalf("best partners %+v, want both pairs, p1 and p2 first", v.BestPartners)
	}

	s = startWith(t, g, 3, 1, short, nil)
	s.m.settings.Rounds = 1
	s = answerAll(t, s, "a", "a", "a") // everyone answered, so the reveal has started
	s = timeUp(t, s, PhaseFinished)
	if v := viewOf(t, s, "p1"); len(v.BestPartners) != 0 {
		t.Fatalf("best partners %+v, want none: three of a kind is not a pair", v.BestPartners)
	}
}

// playThrough runs every round of a match to its deadlines and returns the finished state and its prompts.
func playThrough(t *testing.T, s state) (state, []int) {
	t.Helper()
	var drawn []int
	for !s.Finished() {
		if s.phase == PhaseAnswer {
			drawn = append(drawn, s.prompt)
		}
		s = apply(t, s, game.TimeUp{}, s.phaseEnds)
	}
	return s, drawn
}

func TestDeckCarriesOverBetweenMatches(t *testing.T) {
	g := Game{Pool: pool(12, 5)} // smaller than a real pool, so the deck runs out
	set := Settings{Answer: 20, Rounds: 5, Reveal: 10}
	var all []int
	var prev game.State
	for match := range 3 {
		s, drawn := playThrough(t, startWith(t, g, 3, uint64(match), set, prev))
		all = append(all, drawn...)
		prev = s
	}
	// 15 draws from 12 mild prompts: the first 12 are all different, then the deck is reshuffled.
	first := slices.Clone(all[:12])
	slices.Sort(first)
	if !slices.Equal(slices.Compact(first), []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}) {
		t.Fatalf("first 12 draws %v, want every mild prompt once", all[:12])
	}
	rest := all[12:]
	if len(slices.Compact(slices.Sorted(slices.Values(rest)))) != len(rest) {
		t.Fatalf("draws after the reshuffle %v repeat", rest)
	}
}

func TestSpicyPromptsOnlyWhenIncluded(t *testing.T) {
	g := Game{Pool: pool(MinPool, 30)}
	_, mild := playThrough(t, startWith(t, g, 3, 7, Settings{Answer: 20, Rounds: 15, Reveal: 10}, nil))
	for _, i := range mild {
		if g.Pool[i].Spicy {
			t.Fatalf("drew spicy prompt %d with spicy prompts off", i)
		}
	}
	spicy := 0
	for seed := range uint64(5) {
		_, drawn := playThrough(t, startWith(t, g, 3, seed, Settings{Answer: 20, Rounds: 15, Reveal: 10, Spicy: true}, nil))
		for _, i := range drawn {
			if g.Pool[i].Spicy {
				spicy++
			}
		}
	}
	if spicy == 0 {
		t.Fatal("never drew a spicy prompt with spicy prompts on")
	}
}

func TestSameSeedSameMatch(t *testing.T) {
	g := Game{Pool: pool(MinPool, 10)}
	_, a := playThrough(t, startWith(t, g, 3, 9, defaults, nil))
	_, b := playThrough(t, startWith(t, g, 3, 9, defaults, nil))
	if !slices.Equal(a, b) {
		t.Fatalf("same seed drew %v and %v", a, b)
	}
}
