package flagmemory

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

var t0 = time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)

// tightPool has exactly mostPerRound flags that are certainly unlike each other: 40 flags, 10 of which are
// taken up by groups, so every draw of 10 memorised flags needs the bound LoadFlags promises.
func tightPool() Pool {
	pool := Pool{Similar: [][]string{
		{code(0), code(1), code(2), code(3), code(4), code(5)},
		{code(6), code(7), code(8), code(9), code(10)},
		{code(11), code(12)},
	}}
	for i := range mostPerRound + 10 {
		pool.Flags = append(pool.Flags, Flag{Code: code(i), Names: map[string]string{"en": fmt.Sprintf("name %d", i)}})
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

func startWith(t *testing.T, players int, seed uint64, settings Settings) state {
	t.Helper()
	s, ok := Game{Pool: tightPool()}.Start(roster(players), t0, seed, settings, nil).(state)
	if !ok {
		t.Fatal("not a flag memory state")
	}
	return s
}

func start(t *testing.T, players int) state { return startWith(t, players, 42, defaults) }

func apply(t *testing.T, s state, ev game.Event, now time.Time) state {
	t.Helper()
	next, ok := s.Apply(ev, now).(state)
	if !ok {
		t.Fatal("not a flag memory state")
	}
	return next
}

func act(t *testing.T, s state, player, typ, payload string, now time.Time) state {
	t.Helper()
	return apply(t, s, game.Action{Player: player, Type: typ, Payload: json.RawMessage(payload)}, now)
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

// toPick runs prepare and memorise to their deadlines.
func toPick(t *testing.T, s state) state {
	t.Helper()
	return timeUp(t, timeUp(t, s, PhaseMemorise), PhasePick)
}

// answers and wrong return n of the round's tiles that are, or are not, memorised answers.
func answers(s state, n int) []string { return pickTiles(s, n, true) }
func wrong(s state, n int) []string   { return pickTiles(s, n, false) }

func pickTiles(s state, n int, answer bool) []string {
	var out []string
	for _, code := range s.draw.tiles {
		if s.draw.answers[code] == answer && len(out) < n {
			out = append(out, code)
		}
	}
	return out
}

func selection(codes ...[]string) string {
	data, _ := json.Marshal(map[string][]string{"flags": slices.Concat(codes...)})
	return string(data)
}

// choose selects flags and, with exactly Answers of them, submits at the given time.
func choose(t *testing.T, s state, player string, flags []string, at time.Time) state {
	t.Helper()
	s = act(t, s, player, "select", selection(flags), at)
	if len(flags) == Answers {
		s = act(t, s, player, "submit", `{}`, at)
	}
	return s
}

func view(t *testing.T, s state, viewer string) View {
	t.Helper()
	v, ok := s.View(viewer).(View)
	if !ok {
		t.Fatal("not a flag memory view")
	}
	return v
}

func TestConfigure(t *testing.T) {
	got, err := Game{}.Configure(nil)
	if err != nil || got != defaults {
		t.Fatalf("defaults: %+v, %v", got, err)
	}
	got, err = Game{}.Configure(json.RawMessage(`{"flags": 8}`))
	if err != nil || got != (Settings{ShowMs: 2000, Loops: 2, Pick: 30, Flags: 8, Reveal: 20}) {
		t.Fatalf("partial settings: %+v, %v; want the rest filled in", got, err)
	}
	for _, raw := range []string{
		`{"showMs": 1200}`, `{"showMs": 2}`, `{"loops": 0}`, `{"loops": 4}`, `{"pick": 25}`, `{"flags": 5}`,
		`{"flags": 7}`, `{"reveal": 8}`, `{`, `[]`,
	} {
		if _, err := (Game{}).Configure(json.RawMessage(raw)); err == nil {
			t.Errorf("%s accepted", raw)
		}
	}
}

func TestDrawFollowsTheRules(t *testing.T) {
	for _, flags := range MemorisedFlags {
		for seed := range uint64(200) {
			settings := defaults
			settings.Flags = flags
			s := startWith(t, 2, seed, settings)
			for round := 1; round <= 3; round++ {
				d := s.m.draw(round)
				if len(d.memorised) != flags || len(d.tiles) != Tiles || !slices.IsSorted(d.tiles) {
					t.Fatalf("seed %d: %d memorised, %d tiles sorted %v", seed, len(d.memorised), len(d.tiles),
						slices.IsSorted(d.tiles))
				}
				all := slices.Concat(d.memorised, d.tiles)
				slices.Sort(all)
				all = slices.Compact(all)
				if len(all) != flags-Answers+Tiles {
					t.Fatalf("seed %d: %d different flags, want %d", seed, len(all), flags-Answers+Tiles)
				}
				shown := 0
				for _, code := range d.memorised {
					if slices.Contains(d.tiles, code) != d.answers[code] {
						t.Fatalf("seed %d: %s is an answer %v but among the tiles %v", seed, code, d.answers[code],
							!d.answers[code])
					}
					if d.answers[code] {
						shown++
					}
				}
				if shown != Answers {
					t.Fatalf("seed %d: %d memorised flags among the tiles, want %d", seed, shown, Answers)
				}
				for i, a := range all {
					for _, b := range all[i+1:] {
						if s.m.similar[a][b] {
							t.Fatalf("seed %d: similar flags %s and %s in one round", seed, a, b)
						}
					}
				}
			}
		}
	}
}

// The seed and the round decide everything random, so a match can be replayed, and the answers are not
// always shown first.
func TestDrawDependsOnSeedAndRound(t *testing.T) {
	a, b := startWith(t, 2, 7, defaults), startWith(t, 2, 7, defaults)
	if !slices.Equal(a.draw.memorised, b.draw.memorised) || !slices.Equal(a.tilesFor("p1"), b.tilesFor("p1")) {
		t.Fatal("the same seed drew differently")
	}
	if slices.Equal(a.draw.memorised, startWith(t, 2, 8, defaults).draw.memorised) {
		t.Fatal("another seed drew the same flags")
	}
	if slices.Equal(a.draw.memorised, a.m.draw(2).memorised) {
		t.Fatal("round 2 drew the same flags as round 1")
	}
	answersLast := false
	for seed := range uint64(20) {
		d := startWith(t, 2, seed, defaults).draw
		answersLast = answersLast || !d.answers[d.memorised[0]]
	}
	if !answersLast {
		t.Fatal("the first memorised flag was always an answer")
	}
}

func TestEachPlayerHasTheirOwnTileOrder(t *testing.T) {
	s := toPick(t, start(t, 3))
	p1, p2 := view(t, s, "p1").Tiles, view(t, s, "p2").Tiles
	if slices.Equal(p1, p2) {
		t.Fatal("two players got the same order")
	}
	for _, tiles := range [][]string{p1, p2} {
		sorted := slices.Sorted(slices.Values(tiles))
		if !slices.Equal(sorted, s.draw.tiles) {
			t.Fatalf("%v is not an order of the round's tiles", tiles)
		}
	}
	if got := view(t, s, "late").Tiles; !slices.Equal(got, s.draw.tiles) {
		t.Fatalf("a spectator sees %v, want them sorted", got)
	}
}

func TestPhasesFollowTheSettings(t *testing.T) {
	// 8 flags shown 1.5 seconds each, 3 times over: 36 seconds.
	s := startWith(t, 2, 1, Settings{ShowMs: 1500, Loops: 3, Pick: 45, Flags: 8, Reveal: 10})
	if s.phase != PhasePrepare || !s.phaseEnds.Equal(t0.Add(PrepareAtMost)) {
		t.Fatalf("starts in %s until %v", s.phase, s.phaseEnds)
	}
	if apply(t, s, game.TimeUp{}, s.phaseEnds.Add(-time.Millisecond)).phase != PhasePrepare {
		t.Fatal("an early TimeUp moved on")
	}
	s = timeUp(t, s, PhaseMemorise)
	if want := t0.Add(PrepareAtMost + 36*time.Second); !s.phaseEnds.Equal(want) {
		t.Fatalf("memorise ends %v, want %v", s.phaseEnds, want)
	}
	// A late timer does not stretch the next phase.
	s = apply(t, s, game.TimeUp{}, s.phaseEnds.Add(time.Second))
	if want := t0.Add(PrepareAtMost + 81*time.Second); s.phase != PhasePick || !s.phaseEnds.Equal(want) {
		t.Fatalf("%s ends %v, want pick until %v", s.phase, s.phaseEnds, want)
	}
	s = choose(t, s, "p1", answers(s, 5), s.phaseEnds.Add(-time.Second))
	s = timeUp(t, s, PhaseReveal)
	if want := t0.Add(PrepareAtMost + 91*time.Second); !s.phaseEnds.Equal(want) {
		t.Fatalf("reveal ends %v, want %v", s.phaseEnds, want)
	}
}

func TestPrepareEndsOnceEveryOnlinePlayerHasLoaded(t *testing.T) {
	s := start(t, 3)
	at := t0.Add(time.Second)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, at)
	s = act(t, s, "p1", "loaded", `{}`, at)
	s = act(t, s, "late", "loaded", `{}`, at) // a spectator does not count
	if s.phase != PhasePrepare || view(t, s, "p1").Loaded != 1 {
		t.Fatalf("%s with %d loaded, want prepare with 1", s.phase, view(t, s, "p1").Loaded)
	}
	// With nobody online, nobody is waited for, but the phase still runs to its deadline.
	s = apply(t, s, game.Presence{Player: "p1", Online: false}, at)
	if s = apply(t, s, game.Presence{Player: "p2", Online: false}, at); s.phase != PhasePrepare {
		t.Fatal("ended with nobody online")
	}
	s = apply(t, s, game.Presence{Player: "p2", Online: true}, at)
	s = apply(t, s, game.Presence{Player: "p1", Online: true}, at)
	// Everyone online has loaded after 4 seconds, past the minimum, so the memorise phase starts then.
	s = act(t, s, "p2", "loaded", `{}`, t0.Add(4*time.Second))
	if s.phase != PhaseMemorise || !s.phaseEnds.Equal(t0.Add(4*time.Second+defaults.memorise())) {
		t.Fatalf("%s until %v, want memorise from when p2 loaded", s.phase, s.phaseEnds)
	}
}

// Loading at once does not cut the prepare phase short of PrepareAtLeast, so it never just flashes by.
func TestPrepareLastsAtLeastItsMinimum(t *testing.T) {
	s := start(t, 3)
	at := t0.Add(time.Second)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, at)
	s = act(t, s, "p1", "loaded", `{}`, at)
	s = act(t, s, "p2", "loaded", `{}`, at)
	if s.phase != PhasePrepare || !s.phaseEnds.Equal(t0.Add(PrepareAtLeast)) {
		t.Fatalf("%s until %v, want prepare until the minimum", s.phase, s.phaseEnds)
	}
	// p3 comes back without the images: the phase waits for them again, up to the maximum.
	s = apply(t, s, game.Presence{Player: "p3", Online: true}, at.Add(time.Second))
	if !s.phaseEnds.Equal(t0.Add(PrepareAtMost)) {
		t.Fatalf("prepare until %v after p3 came back, want the maximum wait", s.phaseEnds)
	}
	s = act(t, s, "p3", "loaded", `{}`, at.Add(time.Second))
	if !s.phaseEnds.Equal(t0.Add(PrepareAtLeast)) {
		t.Fatalf("prepare until %v, want the minimum again", s.phaseEnds)
	}
	s = timeUp(t, s, PhaseMemorise)
	if !s.phaseEnds.Equal(t0.Add(PrepareAtLeast + defaults.memorise())) {
		t.Fatalf("memorise until %v", s.phaseEnds)
	}
}

func TestSelecting(t *testing.T) {
	s := toPick(t, start(t, 2))
	now := s.phaseEnds.Add(-10 * time.Second)
	sel := func(s state) []string { return view(t, s, "p1").Selection }

	s = act(t, s, "p1", "select", selection(answers(s, 3)), now)
	if !slices.Equal(sel(s), answers(s, 3)) {
		t.Fatalf("selection %v", sel(s))
	}
	s = act(t, s, "p1", "select", selection(answers(s, 2)), now) // unselecting sends the shorter list
	if len(sel(s)) != 2 {
		t.Fatalf("selection %v after unselecting", sel(s))
	}
	refused := map[string]string{
		"six flags":         selection(answers(s, 5), wrong(s, 1)),
		"a flag twice":      selection(answers(s, 1), answers(s, 1)),
		"not a tile":        selection([]string{"zz"}),
		"a memorised decoy": selection(slices.DeleteFunc(slices.Clone(s.draw.memorised), func(c string) bool { return s.draw.answers[c] })[:1]),
		"not JSON":          `{`,
	}
	for name, payload := range refused {
		if got := sel(act(t, s, "p1", "select", payload, now)); len(got) != 2 {
			t.Errorf("%s: selection became %v", name, got)
		}
	}
	if act(t, s, "p1", "submit", `{}`, now).submitted["p1"] != (time.Time{}) {
		t.Fatal("submitted with 2 flags")
	}
	s = choose(t, s, "p1", answers(s, 5), now)
	if !view(t, s, "p1").Submitted || view(t, s, "p2").Done != 1 {
		t.Fatal("submit not recorded")
	}
	if got := sel(act(t, s, "p1", "select", selection(wrong(s, 1)), now)); len(got) != 5 {
		t.Fatalf("a locked selection changed to %v", got)
	}
	if got := act(t, s, "p2", "select", selection(wrong(s, 1)), s.phaseEnds); got.selections["p2"] != nil {
		t.Fatal("selected at the deadline")
	}
}

func TestPickEndsOnceEveryOnlinePlayerHasSubmitted(t *testing.T) {
	s := toPick(t, start(t, 3))
	at := s.phaseEnds.Add(-20 * time.Second)
	s = apply(t, s, game.Presence{Player: "p3", Online: false}, at)
	s = choose(t, s, "p1", answers(s, 5), at)
	if s.phase != PhasePick {
		t.Fatal("ended before p2 submitted")
	}
	s = choose(t, s, "p2", wrong(s, 5), at.Add(time.Second))
	if s.phase != PhaseReveal || !s.phaseEnds.Equal(at.Add(time.Second+time.Duration(defaults.Reveal)*time.Second)) {
		t.Fatalf("%s until %v, want the reveal from p2's submission", s.phase, s.phaseEnds)
	}
}

// The reveal ends once every online player of the round has read it, those it eliminated included.
func TestRevealEndsOnceEveryOnlinePlayerHasRead(t *testing.T) {
	s := round(t, start(t, 4), play{5, 1}, play{4, 1}, play{3, 1}, play{2, 1}) // p3 and p4 go
	at := s.phaseEnds.Add(-10 * time.Second)
	s = apply(t, s, game.Presence{Player: "p2", Online: false}, at)
	s = act(t, s, "late", "read", `{}`, at) // a spectator who joined late does not count
	s = act(t, s, "p1", "read", `{}`, at)
	s = act(t, s, "p1", "read", `{}`, at) // reading twice counts once
	s = act(t, s, "p3", "read", `{}`, at)
	if v := view(t, s, "p4"); s.phase != PhaseReveal || v.Read != 2 || v.Online != 3 || v.YouRead {
		t.Fatalf("%s, p4 sees %d of %d read, read %v; want the reveal with 2 of 3", s.phase, v.Read, v.Online, v.YouRead)
	}
	if !view(t, s, "p1").YouRead {
		t.Fatal("p1 does not see they have read")
	}
	s = act(t, s, "p4", "read", `{}`, at)
	if s.phase != PhasePrepare || !s.prepared.Equal(at) {
		t.Fatalf("%s from %v, want the next round from when p4 read", s.phase, s.prepared)
	}
	if v := view(t, s, "p3"); v.Read != 0 || v.YouRead {
		t.Fatalf("the next round starts with %d read", v.Read)
	}
}

// Reading is only for the reveal, and a player who goes offline is not waited for.
func TestReadingOutsideTheRevealAndGoingOffline(t *testing.T) {
	s := toPick(t, start(t, 2))
	if s = act(t, s, "p1", "read", `{}`, s.phaseEnds.Add(-time.Second)); s.read["p1"] {
		t.Fatal("read counted in the pick phase")
	}
	s = round(t, start(t, 2), play{5, 1}, play{3, 1})
	if !slices.Equal(s.winners, []string{"p1"}) {
		t.Fatalf("winners %v", s.winners)
	}
	at := s.phaseEnds.Add(-5 * time.Second)
	s = act(t, s, "p1", "read", `{}`, at)
	if s = apply(t, s, game.Presence{Player: "p2", Online: false}, at); !s.Finished() {
		t.Fatalf("%s after the last reader went offline, want finished", s.phase)
	}
}

// play is what one remaining player does in a pick phase: select correct answers plus wrong flags to make
// Answers, and submit that long after the phase started. A negative correct selects nothing; after 0 never
// submits, so the selection is locked at the deadline.
type play struct {
	correct int
	after   time.Duration
}

// round plays one round to its reveal, the plays going to the remaining players in roster order.
func round(t *testing.T, s state, plays ...play) state {
	t.Helper()
	if s.phase == PhaseReveal {
		s = timeUp(t, s, PhasePrepare)
	}
	s = toPick(t, s)
	started := s.phaseEnds.Add(-time.Duration(s.m.settings.Pick) * time.Second)
	for i, p := range plays {
		id := s.remaining[i]
		if p.correct < 0 {
			continue
		}
		flags := slices.Concat(answers(s, p.correct), wrong(s, Answers-p.correct))
		if p.after == 0 {
			s = act(t, s, id, "select", selection(flags), started)
		} else {
			s = choose(t, s, id, flags, started.Add(p.after))
		}
	}
	if s.phase == PhasePick {
		s = timeUp(t, s, PhaseReveal)
	}
	return s
}

func ids(ranks []ranked) []string {
	out := make([]string, len(ranks))
	for i, r := range ranks {
		out[i] = r.id
	}
	return out
}

func TestTheLowerHalfIsEliminated(t *testing.T) {
	s := round(t, start(t, 5), play{1, 1}, play{5, 3}, play{3, 1}, play{5, 2}, play{0, 1})
	// p4 and p2 both have 5; p4 submitted first.
	if got := ids(s.result.ranking); !slices.Equal(got, []string{"p4", "p2", "p3", "p1", "p5"}) {
		t.Fatalf("ranking %v", got)
	}
	for i, r := range s.result.ranking {
		if r.place != i+1 {
			t.Fatalf("%s is placed %d, want %d: equal scores submitted apart do not share a place", r.id, r.place, i+1)
		}
	}
	if got := ids(s.result.eliminated); !slices.Equal(got, []string{"p1", "p5"}) {
		t.Fatalf("eliminated %v, want the 2 lowest of 5", got)
	}
	if !slices.Equal(s.remaining, []string{"p2", "p3", "p4"}) || s.winners != nil {
		t.Fatalf("remaining %v, winners %v", s.remaining, s.winners)
	}
	if v := view(t, s, "p1"); v.Spectator || v.YourCorrect == nil || *v.YourCorrect != 1 {
		t.Fatalf("p1, just eliminated, sees %+v", v)
	}
}

// Players who never submit are all locked at the deadline, so they tie exactly and all stay.
func TestExactTiesAtTheLineAllStay(t *testing.T) {
	s := round(t, start(t, 4), play{5, 1}, play{2, 0}, play{2, 0}, play{2, 0})
	if got := ids(s.result.eliminated); len(got) != 0 {
		t.Fatalf("eliminated %v, want nobody", got)
	}
	if s.result.ranking[1].place != 2 || s.result.ranking[3].place != 2 {
		t.Fatalf("places %+v, want the three tied sharing 2nd", s.result.ranking)
	}
	if s.quiet != 1 {
		t.Fatalf("quiet %d", s.quiet)
	}
}

func TestPlayersWithoutASelectionAreAllEliminated(t *testing.T) {
	s := round(t, start(t, 4), play{-1, 0}, play{0, 0}, play{-1, 0}, play{-1, 0})
	if got := ids(s.result.eliminated); !slices.Equal(got, []string{"p1", "p3", "p4"}) {
		t.Fatalf("eliminated %v, want the three who selected nothing, though that is more than half", got)
	}
	if !slices.Equal(s.winners, []string{"p2"}) {
		t.Fatalf("winners %v", s.winners)
	}
	if s.result.ranking[3].place != 2 || s.result.ranking[1].place != 2 {
		t.Fatalf("places %+v, want those without a selection sharing the last place", s.result.ranking)
	}
}

func TestNobodySelectingEndsTheMatch(t *testing.T) {
	s := round(t, start(t, 3), play{-1, 0}, play{-1, 0}, play{-1, 0})
	if len(s.result.eliminated) != 0 || !slices.Equal(s.winners, []string{"p1", "p2", "p3"}) {
		t.Fatalf("eliminated %v, winners %v; want a void round won by all", ids(s.result.eliminated), s.winners)
	}
	s = timeUp(t, s, PhaseFinished)
	if !s.Finished() || !s.phaseEnds.IsZero() {
		t.Fatal("not finished")
	}
}

func TestRoundsWithoutEliminationEndTheMatch(t *testing.T) {
	s := start(t, 2)
	for i := range QuietRounds {
		if s.winners != nil {
			t.Fatalf("decided after %d quiet rounds", i)
		}
		s = round(t, s, play{3, 0}, play{3, 0})
	}
	if !slices.Equal(s.winners, []string{"p1", "p2"}) {
		t.Fatalf("winners %v after %d tied finals", s.winners, QuietRounds)
	}

	// An elimination starts the count again.
	s = start(t, 4)
	s = round(t, s, play{3, 0}, play{3, 0}, play{3, 0}, play{3, 0})
	s = round(t, s, play{3, 0}, play{3, 0}, play{3, 0}, play{3, 0})
	s = round(t, s, play{5, 1}, play{3, 0}, play{3, 0}, play{1, 0})
	if s.quiet != 0 || len(s.remaining) != 3 {
		t.Fatalf("quiet %d, remaining %v", s.quiet, s.remaining)
	}
}

func TestFinalRanking(t *testing.T) {
	s := start(t, 5)
	// Round 1: p3 and p5 tie exactly below the line, so both go, sharing a place.
	s = round(t, s, play{5, 1}, play{4, 1}, play{1, 2}, play{5, 2}, play{1, 2})
	if got := ids(s.result.eliminated); !slices.Equal(got, []string{"p3", "p5"}) {
		t.Fatalf("round 1 eliminated %v", got)
	}
	// Round 2: p1, p2, p4 remain; one goes.
	s = round(t, s, play{2, 1}, play{5, 1}, play{3, 1})
	// Round 3: p2 beats p4.
	s = round(t, s, play{4, 1}, play{2, 1})
	if !slices.Equal(s.winners, []string{"p2"}) {
		t.Fatalf("winners %v", s.winners)
	}
	s = timeUp(t, s, PhaseFinished)

	want := []FinalRank{
		{Player: "p2", Name: "player 2", Place: 1},
		{Player: "p4", Name: "player 4", Place: 2, Round: 3},
		{Player: "p1", Name: "player 1", Place: 3, Round: 2},
		{Player: "p3", Name: "player 3", Place: 4, Round: 1},
		{Player: "p5", Name: "player 5", Place: 4, Round: 1},
	}
	if got := view(t, s, "p5").Final; !slices.Equal(got, want) {
		t.Fatalf("final\n got %+v\nwant %+v", got, want)
	}
}

func TestLeaderboardsShowTheTopAndTheViewer(t *testing.T) {
	plays := make([]play, 8)
	for i := range plays {
		plays[i] = play{5, time.Duration(i+1) * time.Second}
	}
	s := round(t, start(t, 8), plays...)
	if got := view(t, s, "p8").Ranking; len(got) != LeaderboardSize+1 || got[LeaderboardSize].Player != "p8" {
		t.Fatalf("p8 sees %+v", got)
	}
	if got := view(t, s, "p2").Ranking; len(got) != LeaderboardSize {
		t.Fatalf("p2, in the top, sees %d lines", len(got))
	}
}

// Decision 2: which flags are memorised reaches spectators only in the reveal, and nobody in the pick phase.
func TestMemorisedFlagsStayHidden(t *testing.T) {
	s := round(t, start(t, 4), play{5, 1}, play{4, 1}, play{-1, 0}, play{-1, 0}) // p3 and p4 go
	s = timeUp(t, s, PhasePrepare)
	if s = act(t, s, "p3", "loaded", `{}`, s.phaseEnds.Add(-time.Second)); s.loaded["p3"] {
		t.Fatal("an eliminated player's action counted")
	}
	for _, phase := range []string{PhasePrepare, PhaseMemorise, PhasePick} {
		for _, viewer := range []string{"p3", "late"} {
			v := view(t, s, viewer)
			if !v.Spectator || v.Preload != nil || v.Memorise != nil || v.Memorised != nil {
				t.Fatalf("%s: spectator %s sees %+v", phase, viewer, v)
			}
		}
		v := view(t, s, "p1")
		switch phase {
		case PhasePrepare:
			if len(v.Preload) != defaults.Flags-Answers+Tiles || !slices.IsSorted(v.Preload) {
				t.Fatalf("preload %v, want every image of the round, sorted", v.Preload)
			}
		case PhaseMemorise:
			if !slices.Equal(v.Memorise, s.draw.memorised) {
				t.Fatalf("memorise %v", v.Memorise)
			}
		case PhasePick:
			if v.Memorise != nil || v.Preload != nil || v.Memorised != nil {
				t.Fatalf("the pick phase repeats the memorised flags: %+v", v)
			}
			if got := view(t, s, "p3").Tiles; !slices.Equal(got, s.draw.tiles) {
				t.Fatalf("an eliminated player sees the tiles as %v, want them sorted", got)
			}
		}
		if phase != PhasePick {
			s = timeUp(t, s, map[string]string{PhasePrepare: PhaseMemorise, PhaseMemorise: PhasePick}[phase])
		}
	}
	s = timeUp(t, s, PhaseReveal)
	v := view(t, s, "late")
	marked := 0
	for _, f := range v.Memorised {
		if f.Names["en"] == "" {
			t.Fatalf("%s has no name", f.Code)
		}
		if f.Answer {
			marked++
		}
	}
	if len(v.Memorised) != defaults.Flags || marked != Answers {
		t.Fatalf("the reveal shows %d memorised flags, %d marked", len(v.Memorised), marked)
	}
}
