package dejapoke

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// deck returns the 52 cards in a fixed order.
func deck() []Card {
	cards := make([]Card, 0, 52)
	for s := Clubs; s <= Spades; s++ {
		for r := Ace; r <= King; r++ {
			cards = append(cards, Card{Rank: r, Suit: s})
		}
	}
	return cards
}

// parse reads a hand such as "As 2h 3d 4c 5s": rank (A, 2-9, T, J, Q, K) then suit (c, d, h, s).
func parse(t *testing.T, text string) [HandSize]Card {
	t.Helper()
	fields := strings.Fields(text)
	if len(fields) != HandSize {
		t.Fatalf("%q: want %d cards", text, HandSize)
	}
	var cards [HandSize]Card
	for i, f := range fields {
		rank := strings.IndexByte("A23456789TJQK", f[0]) + 1
		suit := strings.IndexByte("cdhs", f[1])
		if len(f) != 2 || rank == 0 || suit < 0 {
			t.Fatalf("%q: bad card %q", text, f)
		}
		cards[i] = Card{Rank: Rank(rank), Suit: Suit(suit)}
	}
	return cards
}

func evaluate(t *testing.T, text string) Hand {
	t.Helper()
	h, err := Evaluate(parse(t, text))
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return h
}

// TestCategoryCounts evaluates every five-card hand and checks how many fall in each category against the
// well-known totals, which catches a category that is detected too often or too rarely.
func TestCategoryCounts(t *testing.T) {
	if testing.Short() {
		t.Skip("evaluates all 2,598,960 hands")
	}
	want := map[Category]int{
		StraightFlush: 40,
		FourOfAKind:   624,
		FullHouse:     3744,
		Flush:         5108,
		Straight:      10200,
		ThreeOfAKind:  54912,
		TwoPairs:      123552,
		OnePair:       1098240,
		HighCard:      1302540,
	}
	d := deck()
	got := map[Category]int{}
	var hand [HandSize]Card
	for a := 0; a < len(d); a++ {
		for b := a + 1; b < len(d); b++ {
			for c := b + 1; c < len(d); c++ {
				for e := c + 1; e < len(d); e++ {
					for f := e + 1; f < len(d); f++ {
						hand = [HandSize]Card{d[a], d[b], d[c], d[e], d[f]}
						h, err := Evaluate(hand)
						if err != nil {
							t.Fatalf("%v: %v", hand, err)
						}
						got[h.Category]++
					}
				}
			}
		}
	}
	for category, n := range want {
		if got[category] != n {
			t.Errorf("category %d: got %d hands, want %d", category, got[category], n)
		}
	}
}

func TestCategory(t *testing.T) {
	for _, tc := range []struct {
		hand string
		want Category
	}{
		{"As 2h 3d 4c 5s", Straight},
		{"Ts Jh Qd Kc As", Straight},
		{"Js Qh Kd Ac 2s", HighCard}, // straights never wrap around
		{"Qs Kh Ad 2c 3s", HighCard},
		{"As 2s 3s 4s 5s", StraightFlush},
		{"Ts Js Qs Ks As", StraightFlush},
		{"2s 4s 6s 8s Ts", Flush},
		{"7s 7h 7d 7c 2s", FourOfAKind},
		{"7s 7h 7d 2c 2s", FullHouse},
		{"7s 7h 7d 2c 3s", ThreeOfAKind},
		{"7s 7h 2d 2c 3s", TwoPairs},
		{"7s 7h 2d 4c 3s", OnePair},
		{"7s 9h 2d 4c 3s", HighCard},
	} {
		if got := evaluate(t, tc.hand).Category; got != tc.want {
			t.Errorf("%s: got category %d, want %d", tc.hand, got, tc.want)
		}
	}
}

// TestOrder lists hands from lowest to highest; each must lose to the next one.
func TestOrder(t *testing.T) {
	for _, chain := range [][]string{
		// Ranks: 2 lowest, then up to King, and Ace highest.
		{"2s 5h 7d 9c Js", "3s 5h 7d 9c Js", "3s 5h 7d 9c Ks", "3s 5h 7d 9c As"},
		// Single cards are compared from the highest down.
		{"Ks 9c 7d 5c 3s", "Ks 9s 7d 5c 4c", "Ks Ts 7d 5c 3c"},
		// Pairs: a pair of aces is the highest.
		{"2s 2h Ad Kc Qs", "Ks Kh 3d 4c 5s", "As Ah 3d 4c 5s"},
		// The pair decides before the single cards.
		{"7s 7h 4d 5c 3s", "7s 7h 6d 5c 3s", "8c 8d 4c 5d 3c"},
		// Two pairs: the higher pair, then the lower pair, then the single card.
		{"Ks Kh 2d 2c 4s", "Ks Kh 3d 3c 2s", "Ks Kh 3d 3c 5s", "As Ah 2d 2c 3s"},
		// Full house: the three of a kind decides, whatever the pair.
		{"Ks Kh Kd Ac As", "As Ah Ad 2c 2s"},
		// Flush: compared like single cards, so an ace-high flush beats a king-high one.
		{"2c 3c 4c 5c 7c", "Ks Qs Js 9s 8s", "As 3s 4s 5s 7s"},
		// Straights: A-2-3-4-5 is the lowest and 10-J-Q-K-A the highest.
		{"As 2h 3d 4c 5s", "2s 3h 4d 5c 6s", "9s Th Jd Qc Ks", "Ts Jh Qd Kc As"},
		{"As 2s 3s 4s 5s", "2h 3h 4h 5h 6h", "9h Th Jh Qh Kh", "Tc Jc Qc Kc Ac"},
		// Every category beats the one below it.
		{
			"As Kh Qd Jc 9s", "2s 2h 3d 4c 5s", "2s 2h 3d 3c 4s", "2s 2h 2d 3c 4s", "As 2h 3d 4c 5s",
			"2s 3s 4s 5s 7s", "2s 2h 2d 3c 3s", "2s 2h 2d 2c 3s", "As 2s 3s 4s 5s",
		},
	} {
		for i := 1; i < len(chain); i++ {
			low, high := evaluate(t, chain[i-1]), evaluate(t, chain[i])
			if Compare(low, high) >= 0 || Compare(high, low) <= 0 {
				t.Errorf("%s should lose to %s", chain[i-1], chain[i])
			}
		}
	}
}

// TestTotalOrder checks on random hands that Compare is a total order and that hands tie exactly when they
// hold the same ranks and are both flushes or both not, so suits never decide anything else.
func TestTotalOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	d := deck()
	random := func() ([HandSize]Card, Hand) {
		var cards [HandSize]Card
		for i, k := range rng.Perm(len(d))[:HandSize] {
			cards[i] = d[k]
		}
		h, err := Evaluate(cards)
		if err != nil {
			t.Fatal(err)
		}
		return cards, h
	}
	flush := func(cards [HandSize]Card) bool {
		for _, c := range cards {
			if c.Suit != cards[0].Suit {
				return false
			}
		}
		return true
	}
	sameRanks := func(a, b [HandSize]Card) bool {
		var ra, rb [HandSize]Rank
		for i := range HandSize {
			ra[i], rb[i] = a[i].Rank, b[i].Rank
		}
		slices.Sort(ra[:])
		slices.Sort(rb[:])
		return ra == rb && flush(a) == flush(b)
	}
	for range 20000 {
		ca, a := random()
		cb, b := random()
		_, c := random()
		if Compare(a, b) != -Compare(b, a) {
			t.Fatalf("not antisymmetric: %v %v", ca, cb)
		}
		if (Compare(a, b) == 0) != sameRanks(ca, cb) {
			t.Fatalf("tie only for the same ranks: %v %v", ca, cb)
		}
		var sameRanksOtherSuits [HandSize]Card
		for i, card := range ca {
			sameRanksOtherSuits[i] = Card{Rank: card.Rank, Suit: (card.Suit + 1) % 4}
		}
		if again, _ := Evaluate(sameRanksOtherSuits); Compare(a, again) != 0 {
			t.Fatalf("suits should not matter: %v %v", ca, sameRanksOtherSuits)
		}
		if Compare(a, b) <= 0 && Compare(b, c) <= 0 && Compare(a, c) > 0 {
			t.Fatalf("not transitive: %v %v", ca, cb)
		}
		shuffled := ca
		rng.Shuffle(HandSize, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if again, _ := Evaluate(shuffled); Compare(a, again) != 0 {
			t.Fatalf("depends on the order of the cards: %v %v", ca, shuffled)
		}
	}
}

// TestSuitsDoNotRank covers ties: hands with the same ranks tie whatever their suits.
func TestSuitsDoNotRank(t *testing.T) {
	a := evaluate(t, "7s 7h 2d 4c 3s")
	for _, other := range []string{"4c 3s 7s 2d 7h", "7d 7c 2s 4h 3d"} {
		if Compare(a, evaluate(t, other)) != 0 {
			t.Errorf("%s should tie with 7s 7h 2d 4c 3s", other)
		}
	}
	if Compare(evaluate(t, "Ts Jh Qd Kc As"), evaluate(t, "Tc Jd Qh Ks Ah")) != 0 {
		t.Error("equal straights should tie")
	}
}

func TestEvaluateRejects(t *testing.T) {
	ok := Card{Rank: Ace, Suit: Spades}
	for name, cards := range map[string][HandSize]Card{
		"duplicate":    {ok, ok, {2, Clubs}, {3, Clubs}, {4, Clubs}},
		"rank zero":    {{0, Clubs}, ok, {2, Clubs}, {3, Clubs}, {4, Clubs}},
		"rank too big": {{King + 1, Clubs}, ok, {2, Clubs}, {3, Clubs}, {4, Clubs}},
		"bad suit":     {{5, Spades + 1}, ok, {2, Clubs}, {3, Clubs}, {4, Clubs}},
	} {
		if _, err := Evaluate(cards); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestExplain(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want Reason
	}{
		{"9s Th Jc Qd Ks", "9d 9c 9s Th 2h", Reason{Kind: ReasonCategory}},
		{"Kh Kc 4c 7d 2s", "Kh Kc 4c 7d 3s", Reason{Kind: ReasonRank, Group: GroupSingle, High: 3, Low: 2}},
		{"8s 8h Ac 5d 3s", "8s 8h Kd Qc Jh", Reason{Kind: ReasonRank, Group: GroupSingle, High: Ace, Low: King}},
		{"Kh Kc 2c 2d 5s", "Qs Qh 5d 5h 2s", Reason{Kind: ReasonRank, Group: GroupPair, High: King, Low: Queen}},
		{"Kh Kc 5c 5d 2s", "Kd Ks 3d 3h Qs", Reason{Kind: ReasonRank, Group: GroupPair, High: 5, Low: 3}},
		{"Th Td Tc 4s 4h", "8h 8d 8c As Ah", Reason{Kind: ReasonRank, Group: GroupThree, High: 10, Low: 8}},
		{"Qc Qd Qh Qs 3d", "Jc Jd Jh Js Ad", Reason{Kind: ReasonRank, Group: GroupFour, High: Queen, Low: Jack}},
		{"Ah 2s 3c 4d 5c", "2d 3c 4d 5h 6s", Reason{Kind: ReasonRank, Group: GroupTop, High: 6, Low: 5}},
		{"Ts Jd Qh Kc As", "9s Td Jh Qc Ks", Reason{Kind: ReasonRank, Group: GroupTop, High: Ace, Low: King}},
		{"As Kd 7h 7c 2s", "As Kd 7d 7s 2h", Reason{Kind: ReasonTie}},
	} {
		a, b := evaluate(t, c.a), evaluate(t, c.b)
		for _, got := range []Reason{Explain(a, b), Explain(b, a)} {
			if got != c.want {
				t.Errorf("Explain(%s, %s) = %+v, want %+v from either side", c.a, c.b, got, c.want)
			}
		}
	}
}
