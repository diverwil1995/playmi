package dejapoke

import (
	"maps"
	"math/rand/v2"
	"slices"
	"time"
)

// rng returns the random source for one purpose, made from the match seed alone, so the state needs no random
// generator, which would change with every draw. hand 0 is the round's pairing; k tells apart the sources of
// one hand: 0 for the deal, a roster index plus 1 for that player's layout, and tieBreak plus a pairing index
// for a series that ties out.
func (m *match) rng(round, hand, k int) *rand.Rand {
	return rand.New(rand.NewPCG(m.seed, uint64(round)<<32|uint64(hand)<<16|uint64(k)))
}

const tieBreak = 1 << 15

// deal is one hand's cards.
type deal struct {
	grid   [GridSize]Card // in deal order; each player sees them in their own layout
	shared [SharedCards]Card
}

// deal draws a hand's 18 different cards. Everyone in the round gets the same ones.
func (m *match) deal(round, hand int) deal {
	var cards []Card
	for s := Clubs; s <= Spades; s++ {
		for r := Ace; r <= King; r++ {
			cards = append(cards, Card{Rank: r, Suit: s})
		}
	}
	order := m.rng(round, hand, 0).Perm(len(cards))
	var d deal
	for i := range d.grid {
		d.grid[i] = cards[order[i]]
	}
	for i := range d.shared {
		d.shared[i] = cards[order[GridSize+i]]
	}
	return d
}

// layout maps each position in one player's grid to an index in the deal, differently for each player so
// neighbours cannot copy.
func (s state) layout(id string) []int {
	return s.m.rng(s.round, s.hand, s.rosterIndex(id)+1).Perm(GridSize)
}

// pair is one pairing of a round. Index 0 and 1 of each array belong to the two players.
type pair struct {
	players [2]string
	wins    [2]int
	ties    int    // tied hands in a row
	winner  string // set once the series is decided
	last    *played
}

// played is a pairing's latest hand.
type played struct {
	hand   int          // the hand number in the round
	picks  [2][]Card    // nil for a player who did not pick 3 cards
	hands  [2]Hand      // valid only where picks is not nil
	winner int          // 0 or 1, or -1 for a tie
	byTies bool         // the series was decided by TiesToDecide ties in a row
	at     [2]time.Time // when each player's picks were locked; zero without picks
}

// startRound pairs the remaining players at random and shows the pairings before the first hand.
func (s state) startRound(round int, at time.Time) state {
	s.round = round
	s.hand = 0
	s.phase = PhasePairing
	s.phaseEnds = at.Add(PairingFor)
	s.selections, s.submitted = nil, nil

	rng := s.m.rng(round, 0, 0)
	players := slices.Clone(s.remaining)
	rng.Shuffle(len(players), func(i, j int) { players[i], players[j] = players[j], players[i] })
	s.bye = ""
	if len(players)%2 == 1 {
		// Prefer someone who has not had a bye; players is already shuffled, so the first one is random.
		i := slices.IndexFunc(players, func(id string) bool { return !s.hadBye[id] })
		i = max(i, 0)
		s.bye = players[i]
		players = slices.Delete(players, i, i+1)
		s.hadBye = maps.Clone(s.hadBye)
		s.hadBye[s.bye] = true
	}
	s.pairs = make([]pair, 0, len(players)/2)
	for i := 0; i < len(players); i += 2 {
		s.pairs = append(s.pairs, pair{players: [2]string{players[i], players[i+1]}})
	}
	return s
}

// pairOf returns the player's pairing this round, or nil for the bye and anyone not in the round. The pair
// is shared with the state and must not be changed.
func (s state) pairOf(id string) *pair {
	for i := range s.pairs {
		if s.pairs[i].players[0] == id || s.pairs[i].players[1] == id {
			return &s.pairs[i]
		}
	}
	return nil
}

// score settles the hand for every undecided pairing. at is when the pick phase ended: a selection of 3 that
// was not submitted is locked then, and fewer than 3 loses the hand.
func (s state) score(at time.Time) state {
	needed := s.m.settings.BestOf/2 + 1
	pairs := slices.Clone(s.pairs)
	for i := range pairs {
		p := &pairs[i]
		if p.winner != "" {
			continue
		}
		h := &played{hand: s.hand, winner: -1}
		for side, id := range p.players {
			h.picks[side], h.hands[side], h.at[side] = s.picksOf(id, at)
		}
		switch complete := [2]bool{h.picks[0] != nil, h.picks[1] != nil}; {
		case complete[0] && complete[1]:
			if c := Compare(h.hands[0], h.hands[1]); c > 0 {
				h.winner = 0
			} else if c < 0 {
				h.winner = 1
			}
		case complete[0]:
			h.winner = 0
		case complete[1]:
			h.winner = 1
		}
		if h.winner >= 0 {
			p.wins[h.winner]++
			p.ties = 0
			if p.wins[h.winner] == needed {
				p.winner = p.players[h.winner]
			}
		} else if p.ties++; p.ties == TiesToDecide {
			p.winner = p.players[s.tieBreak(i, h)]
			h.byTies = true
		}
		p.last = h
	}
	s.pairs = pairs
	return s
}

// picksOf returns a player's picked cards, their hand and when they were locked, or nil cards when the
// player did not pick 3.
func (s state) picksOf(id string, at time.Time) ([]Card, Hand, time.Time) {
	positions := s.selections[id]
	if len(positions) != Picks {
		return nil, Hand{}, time.Time{}
	}
	layout := s.layout(id)
	cards := [HandSize]Card{s.deal.shared[0], s.deal.shared[1]}
	for i, pos := range positions {
		cards[SharedCards+i] = s.deal.grid[layout[pos]]
	}
	h, err := Evaluate(cards)
	if err != nil {
		return nil, Hand{}, time.Time{} // unreachable: the deal holds different valid cards
	}
	if t, ok := s.submitted[id]; ok {
		at = t
	}
	return slices.Clone(cards[SharedCards:]), h, at
}

// tieBreak decides a series after TiesToDecide ties in a row: whoever locked their picks first in the last
// hand advances, and otherwise one player is drawn at random.
func (s state) tieBreak(pairIndex int, h *played) int {
	a, b := h.at[0], h.at[1]
	switch {
	case !a.IsZero() && (b.IsZero() || a.Before(b)):
		return 0
	case !b.IsZero() && (a.IsZero() || b.Before(a)):
		return 1
	}
	return s.m.rng(s.round, s.hand, tieBreak+pairIndex).IntN(2)
}
