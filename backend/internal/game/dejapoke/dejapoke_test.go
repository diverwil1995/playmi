package dejapoke

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

var t0 = time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)

func roster(n int) []game.Player {
	players := make([]game.Player, n)
	for i := range players {
		players[i] = game.Player{ID: fmt.Sprintf("p%d", i+1), Name: fmt.Sprintf("player %d", i+1)}
	}
	return players
}

func start(t *testing.T, players int, seed uint64, settings Settings) state {
	t.Helper()
	s, ok := Game{}.Start(roster(players), t0, seed, settings, nil).(state)
	if !ok {
		t.Fatal("Start did not return a state")
	}
	return s
}

func apply(t *testing.T, s state, ev game.Event, now time.Time) state {
	t.Helper()
	next, ok := s.Apply(ev, now).(state)
	if !ok {
		t.Fatal("Apply did not return a state")
	}
	return next
}

func view(t *testing.T, s state, viewer string) View {
	t.Helper()
	v, ok := s.View(viewer).(View)
	if !ok {
		t.Fatal("View did not return a View")
	}
	return v
}

// timeUp ends the current phase at its deadline.
func timeUp(t *testing.T, s state) state {
	t.Helper()
	end, ok := s.Deadline()
	if !ok {
		t.Fatal("no deadline")
	}
	return apply(t, s, game.TimeUp{}, end)
}

// toPick moves from the start of a round or the end of a reveal to the pick phase of the next hand.
func toPick(t *testing.T, s state) state {
	t.Helper()
	for s.phase != PhasePick {
		if s.Finished() {
			t.Fatal("match finished before the next pick phase")
		}
		s = timeUp(t, s)
	}
	return s
}

func action(t *testing.T, player, kind string, body any) game.Action {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return game.Action{Player: player, Type: kind, Payload: payload}
}

// pickAt selects positions and submits them a millisecond into the pick phase.
func pickAt(t *testing.T, s state, player string, positions []int, after time.Duration) state {
	t.Helper()
	now := s.phaseEnds.Add(-time.Duration(s.m.settings.Pick)*time.Second + after)
	s = apply(t, s, action(t, player, "select", map[string][]int{"positions": positions}), now)
	return apply(t, s, action(t, player, "submit", nil), now)
}

// extreme returns the positions in a player's own grid that make the strongest (or weakest) hand with the
// shared cards, trying all 560 choices of 3.
func extreme(t *testing.T, s state, player string, strongest bool) []int {
	t.Helper()
	layout := s.layout(player)
	var best []int
	var bestHand Hand
	for a := 0; a < GridSize; a++ {
		for b := a + 1; b < GridSize; b++ {
			for c := b + 1; c < GridSize; c++ {
				cards := [HandSize]Card{s.deal.shared[0], s.deal.shared[1]}
				for i, pos := range []int{a, b, c} {
					cards[SharedCards+i] = s.deal.grid[layout[pos]]
				}
				h, err := Evaluate(cards)
				if err != nil {
					t.Fatal(err)
				}
				if order := Compare(h, bestHand); best == nil || (strongest && order > 0) || (!strongest && order < 0) {
					best, bestHand = []int{a, b, c}, h
				}
			}
		}
	}
	return best
}

// win plays one hand of a pairing so that winner beats loser.
func win(t *testing.T, s state, winner, loser string) state {
	t.Helper()
	s = pickAt(t, s, winner, extreme(t, s, winner, true), time.Millisecond)
	return pickAt(t, s, loser, extreme(t, s, loser, false), time.Millisecond)
}

func TestConfigure(t *testing.T) {
	got, err := Game{}.Configure(nil)
	if err != nil || got != defaults {
		t.Fatalf("defaults: got %v, %v", got, err)
	}
	got, err = Game{}.Configure(json.RawMessage(`{"bestOf":5}`))
	if err != nil || got != (Settings{Memorise: 30, Pick: 30, BestOf: 5, Reveal: 20}) {
		t.Fatalf("partial settings: got %v, %v", got, err)
	}
	for _, raw := range []string{`{"bestOf":2}`, `{"memorise":10}`, `{"pick":60}`, `{"reveal":8}`, `nope`} {
		if _, err := (Game{}).Configure(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: want an error", raw)
		}
	}
}

func TestPhasesAndHiddenCards(t *testing.T) {
	s := start(t, 2, 1, defaults)
	if s.phase != PhasePairing || !s.phaseEnds.Equal(t0.Add(PairingFor)) {
		t.Fatalf("got phase %s ending %v, want pairing ending after %v", s.phase, s.phaseEnds, PairingFor)
	}
	if v := view(t, s, "p1"); v.Opponent == nil || v.Opponent.Player != "p2" || len(v.Pairings) != 1 || v.Cards != nil {
		t.Fatalf("pairing view: %+v", v)
	}

	s = timeUp(t, s)
	if s.phase != PhaseMemorise || s.hand != 1 {
		t.Fatalf("got phase %s hand %d, want memorise hand 1", s.phase, s.hand)
	}
	p1, p2, late := view(t, s, "p1"), view(t, s, "p2"), view(t, s, "late")
	if len(p1.Cards) != GridSize || p1.Shared != nil {
		t.Fatalf("memorise: players see the 16 cards and not the shared ones: %+v", p1)
	}
	if slices.Equal(p1.Cards, p2.Cards) {
		t.Error("both players have the same layout")
	}
	if !sameCardsAs(p1.Cards, p2.Cards) {
		t.Error("the two players should get the same 16 cards")
	}
	if late.Cards != nil || late.Status != StatusSpectator {
		t.Errorf("a spectator should not see the cards while memorising: %+v", late)
	}

	s = timeUp(t, s)
	if v := view(t, s, "p1"); s.phase != PhasePick || v.Cards != nil || len(v.Shared) != SharedCards {
		t.Fatalf("pick: no faces, the shared cards: %+v", v)
	}
	s = timeUp(t, s)
	v := view(t, s, "p1")
	if s.phase != PhaseReveal || !sameCardsAs(v.Cards, p1.Cards) || v.Result == nil {
		t.Fatalf("reveal: faces and the result: %+v", v)
	}
	if lv := view(t, s, "late"); len(lv.Cards) != GridSize || lv.Result != nil {
		t.Errorf("a spectator sees the faces but no result of their own at the reveal: %+v", lv)
	}
}

func sameCardsAs(a, b []CardView) bool {
	if len(a) != len(b) {
		return false
	}
	for _, c := range a {
		if !slices.Contains(b, c) {
			return false
		}
	}
	return true
}

func TestBestOfThree(t *testing.T) {
	s := toPick(t, start(t, 2, 2, defaults))
	s = win(t, s, "p1", "p2")
	if s.phase != PhaseReveal {
		t.Fatalf("the pick should end once both submitted, got %s", s.phase)
	}
	if v := view(t, s, "p1"); v.Wins != 1 || v.Result.Outcome != "win" || v.Series != "" {
		t.Fatalf("after hand 1: %+v %+v", v, v.Result)
	}
	s = win(t, toPick(t, s), "p2", "p1")
	s = win(t, toPick(t, s), "p1", "p2")
	if v := view(t, s, "p2"); v.Wins != 1 || v.Losses != 2 || v.Series != "lost" || v.Result.Outcome != "loss" {
		t.Fatalf("after hand 3: %+v", v)
	}
	s = timeUp(t, s)
	if !s.Finished() || s.winner != "p1" {
		t.Fatalf("got phase %s winner %q, want p1 to win", s.phase, s.winner)
	}
	final := view(t, s, "p2").Final
	if len(final) != 2 || final[0].Player != "p1" || final[1] != (FinalRank{Player: "p2", Name: "player 2", Place: 2, Round: 1}) {
		t.Fatalf("final ranking: %+v", final)
	}
}

func TestBestOfOne(t *testing.T) {
	s := toPick(t, start(t, 2, 3, Settings{Memorise: 30, Pick: 30, BestOf: 1}))
	s = timeUp(t, win(t, s, "p2", "p1"))
	if !s.Finished() || s.winner != "p2" {
		t.Fatalf("got phase %s winner %q, want p2 after one hand", s.phase, s.winner)
	}
}

func TestIncompleteHand(t *testing.T) {
	s := toPick(t, start(t, 2, 4, defaults))
	s = pickAt(t, s, "p1", extreme(t, s, "p1", false), time.Millisecond)
	now := s.phaseEnds.Add(-time.Second)
	s = apply(t, s, action(t, "p2", "select", map[string][]int{"positions": {0, 1}}), now)
	s = timeUp(t, s)
	if v := view(t, s, "p2"); v.Result.Outcome != "loss" || v.Result.YourHand != "" || v.Result.YourPick != nil {
		t.Fatalf("fewer than 3 cards should lose even to the weakest hand: %+v", v.Result)
	}
}

func TestUnsubmittedSelectionCounts(t *testing.T) {
	s := toPick(t, start(t, 2, 5, defaults))
	now := s.phaseEnds.Add(-time.Second)
	s = apply(t, s, action(t, "p1", "select", map[string][]int{"positions": extreme(t, s, "p1", true)}), now)
	s = timeUp(t, s)
	if v := view(t, s, "p1"); v.Result.Outcome != "win" {
		t.Fatalf("a selection of 3 is submitted when time runs out: %+v", v.Result)
	}
}

func TestTies(t *testing.T) {
	s := toPick(t, start(t, 2, 6, defaults))
	for hand := 1; hand <= TiesToDecide; hand++ {
		// The strongest hand from the same 18 cards is the same for both, so they tie. p2 submits first in
		// the last hand.
		first, second := time.Millisecond, 2*time.Millisecond
		if hand == TiesToDecide {
			first, second = second, first
		}
		s = pickAt(t, s, "p1", extreme(t, s, "p1", true), first)
		s = pickAt(t, s, "p2", extreme(t, s, "p2", true), second)
		v := view(t, s, "p1")
		if v.Result.Outcome != "tie" || v.Wins != 0 || v.Losses != 0 {
			t.Fatalf("hand %d: want a tie that does not count: %+v", hand, v.Result)
		}
		if hand < TiesToDecide {
			if v.Series != "" {
				t.Fatalf("hand %d: decided too early", hand)
			}
			s = toPick(t, s)
		}
	}
	if v := view(t, s, "p2"); v.Series != "won" || !v.Result.ByTies {
		t.Fatalf("after %d ties the first to submit advances: %+v", TiesToDecide, v)
	}
}

func TestTiesWithoutPicksDrawAWinner(t *testing.T) {
	winners := map[string]bool{}
	for seed := range uint64(20) {
		s := start(t, 2, seed, defaults)
		for !s.Finished() {
			s = timeUp(t, s) // nobody picks: every hand is a tie
		}
		if s.hand != TiesToDecide {
			t.Fatalf("seed %d: decided after %d hands, want %d", seed, s.hand, TiesToDecide)
		}
		winners[s.winner] = true
	}
	if len(winners) != 2 {
		t.Errorf("the draw should pick either player, got %v", winners)
	}
}

// The reveal lasts as the owner set it, and ends once every online player of the hand has read it. In a round
// where one pairing is decided, its players still read the hand that decided it; the others' taps do not count.
func TestRevealEndsOnceEveryOnePlayerOfTheHandHasRead(t *testing.T) {
	settings := defaults
	settings.Reveal = 10
	s := start(t, 5, 8, settings)
	a, b := s.pairs[0].players, s.pairs[1].players
	s = toPick(t, s)
	submitted := s.phaseEnds.Add(-time.Duration(settings.Pick)*time.Second + time.Millisecond) // as win submits
	s = win(t, win(t, s, a[0], a[1]), b[0], b[1])
	if want := submitted.Add(10 * time.Second); s.phase != PhaseReveal || !s.phaseEnds.Equal(want) {
		t.Fatalf("got %s until %v, want the reveal until %v", s.phase, s.phaseEnds, want)
	}
	at := s.phaseEnds.Add(-time.Second)
	s = apply(t, s, game.Presence{Player: b[1], Online: false}, at)
	for _, id := range []string{s.bye, "late", a[0], a[0], a[1]} {
		s = apply(t, s, action(t, id, "read", nil), at)
	}
	if v := view(t, s, b[0]); s.phase != PhaseReveal || v.Read != 2 || v.Online != 3 || v.YouRead {
		t.Fatalf("got %s with %d of %d read, read %v; want the reveal with 2 of 3", s.phase, v.Read, v.Online, v.YouRead)
	}
	s = apply(t, s, action(t, b[0], "read", nil), at)
	if s.phase != PhaseMemorise || s.hand != 2 {
		t.Fatalf("got %s of hand %d, want hand 2 from when the last player read", s.phase, s.hand)
	}
	if v := view(t, s, a[0]); v.Read != 0 || v.YouRead {
		t.Fatal("the next hand starts with reads left over")
	}

	// Pairing 0 wins again and is decided; its players still read the hand that decided it.
	s = toPick(t, s)
	s = win(t, win(t, s, a[0], a[1]), b[1], b[0])
	at = s.phaseEnds.Add(-time.Second)
	if s = apply(t, s, action(t, b[0], "read", nil), s.phaseEnds); s.read[b[0]] {
		t.Fatal("read at the deadline")
	}
	for _, id := range []string{a[0], a[1], b[0]} {
		s = apply(t, s, action(t, id, "read", nil), at)
	}
	if s = apply(t, s, action(t, b[1], "read", nil), at); s.phase != PhaseMemorise || s.hand != 3 {
		t.Fatalf("got %s of hand %d, want hand 3", s.phase, s.hand)
	}
	if s = apply(t, s, action(t, a[0], "read", nil), at); s.read[a[0]] {
		t.Fatal("read outside the reveal")
	}
}

func TestEarlyEndIgnoresOffline(t *testing.T) {
	s := toPick(t, start(t, 2, 7, defaults))
	s = apply(t, s, game.Presence{Player: "p2", Online: false}, s.phaseEnds.Add(-20*time.Second))
	s = pickAt(t, s, "p1", extreme(t, s, "p1", true), time.Millisecond)
	if s.phase != PhaseReveal {
		t.Fatalf("the pick should end once every online player submitted, got %s", s.phase)
	}
}

func TestByeAndLockstep(t *testing.T) {
	s := start(t, 5, 8, defaults)
	if s.bye == "" || len(s.pairs) != 2 {
		t.Fatalf("5 players: want 2 pairings and a bye, got %d and %q", len(s.pairs), s.bye)
	}
	firstBye := s.bye
	if v := view(t, s, firstBye); v.Status != StatusBye || v.Opponent != nil {
		t.Fatalf("bye view: %+v", v)
	}

	// Pairing 0 is decided 2-0 while pairing 1 goes 1-1, so a third hand is dealt to pairing 1 alone.
	a, b := s.pairs[0].players, s.pairs[1].players
	s = toPick(t, s)
	s = win(t, win(t, s, a[0], a[1]), b[0], b[1])
	s = toPick(t, s)
	s = win(t, win(t, s, a[0], a[1]), b[1], b[0])
	s = toPick(t, s)
	if s.hand != 3 {
		t.Fatalf("got hand %d, want a third hand", s.hand)
	}
	if v := view(t, s, a[1]); v.Status != StatusWaiting || v.Series != "lost" {
		t.Fatalf("a decided pairing waits: %+v", v)
	}
	before := s
	s = pickAt(t, s, a[0], []int{0, 1, 2}, time.Millisecond)
	if len(s.selections) != 0 {
		t.Fatal("a player of a decided pairing cannot pick")
	}
	s = before
	// The pick ends once the two players still in the hand have submitted.
	s = win(t, s, b[0], b[1])
	if s.phase != PhaseReveal {
		t.Fatalf("got %s, want the reveal", s.phase)
	}
	if v := view(t, s, a[0]); v.Result != nil || len(v.Pairings) != 2 || v.Pairings[0].Played || !v.Pairings[1].Played {
		t.Fatalf("reveal for a waiting player: %+v", v)
	}

	s = timeUp(t, s)
	if s.round != 2 || len(s.remaining) != 3 || !slices.Contains(s.remaining, firstBye) {
		t.Fatalf("round 2 should have the 2 winners and the bye, got %v", s.remaining)
	}
	if v := view(t, s, a[1]); v.Status != StatusSpectator {
		t.Errorf("an eliminated player is a spectator: %+v", v)
	}
}

// TestByeGoesToSomeoneNew plays 5-player matches, where round 1 and round 2 both have a bye, and checks over
// many seeds that round 2's bye never goes to the same player again.
func TestByeGoesToSomeoneNew(t *testing.T) {
	for seed := range uint64(30) {
		s := start(t, 5, seed, Settings{Memorise: 30, Pick: 30, BestOf: 1})
		firstBye := s.bye
		for s.round == 1 {
			if s.phase == PhasePick {
				for _, p := range s.pairs {
					s = win(t, s, p.players[0], p.players[1])
				}
				continue
			}
			s = timeUp(t, s)
		}
		if s.bye == "" || s.bye == firstBye {
			t.Fatalf("seed %d: round 2 bye %q after %q in round 1", seed, s.bye, firstBye)
		}
	}
}

func TestFullMatch(t *testing.T) {
	play := func(seed uint64) state {
		s := start(t, 7, seed, defaults)
		for !s.Finished() {
			if s.phase == PhasePick {
				for _, p := range s.pairs {
					if p.winner == "" {
						s = win(t, s, p.players[0], p.players[1])
					}
				}
				continue
			}
			s = timeUp(t, s)
		}
		return s
	}
	s := play(9)
	if s.round != 3 {
		t.Errorf("7 players should take 3 rounds, took %d", s.round)
	}
	final := view(t, s, "p1").Final
	places := []int{}
	for _, r := range final {
		places = append(places, r.Place)
	}
	// 7 -> 4 (3 out) -> 2 (2 out) -> 1 (1 out); only the top 5 and the viewer are listed.
	if !slices.Equal(places[:5], []int{1, 2, 3, 3, 5}) {
		t.Errorf("final places %v, want 1 2 3 3 5 ...", places)
	}
	if again := play(9); again.winner != s.winner || !slices.Equal(again.out[0], s.out[0]) {
		t.Error("the same seed should replay the same match")
	}
}

func TestStatesNeverChange(t *testing.T) {
	s := toPick(t, start(t, 2, 10, defaults))
	before := s
	next := pickAt(t, s, "p1", []int{0, 1, 2}, time.Millisecond)
	if len(before.selections) != 0 || len(before.submitted) != 0 {
		t.Fatal("Apply changed the previous state's selections")
	}
	scored := timeUp(t, next)
	if next.pairs[0].last != nil || next.pairs[0].wins != [2]int{} {
		t.Fatal("scoring changed the previous state's pairings")
	}
	if v := view(t, scored, "p1"); v.Wins != 1 {
		t.Fatalf("p1 picked 3 cards and p2 none, so p1 should win: %+v", v)
	}
}

func TestRejectsBadActions(t *testing.T) {
	s := toPick(t, start(t, 2, 11, defaults))
	now := s.phaseEnds.Add(-time.Second)
	for _, positions := range [][]int{{0, 0}, {16}, {-1}, {0, 1, 2, 3}} {
		if next := apply(t, s, action(t, "p1", "select", map[string][]int{"positions": positions}), now); len(next.selections) != 0 {
			t.Errorf("%v: should be rejected", positions)
		}
	}
	if next := apply(t, s, action(t, "p1", "submit", nil), now); len(next.submitted) != 0 {
		t.Error("submitting without 3 cards should be rejected")
	}
	if next := apply(t, s, action(t, "late", "select", map[string][]int{"positions": {1}}), now); len(next.selections) != 0 {
		t.Error("a spectator cannot pick")
	}
	if next := apply(t, s, action(t, "p1", "select", map[string][]int{"positions": {1}}), s.phaseEnds); len(next.selections) != 0 {
		t.Error("a selection at the deadline is too late")
	}
}

func TestLateTimerKeepsPhaseLength(t *testing.T) {
	s := start(t, 2, 12, defaults)
	s = apply(t, s, game.TimeUp{}, s.phaseEnds.Add(-time.Millisecond))
	if s.phase != PhasePairing {
		t.Fatal("an early TimeUp should be ignored")
	}
	end := s.phaseEnds
	s = apply(t, s, game.TimeUp{}, end.Add(time.Second))
	if want := end.Add(time.Duration(defaults.Memorise) * time.Second); !s.phaseEnds.Equal(want) {
		t.Fatalf("memorise ends %v, want %v: a late timer should not shorten it", s.phaseEnds, want)
	}
}
