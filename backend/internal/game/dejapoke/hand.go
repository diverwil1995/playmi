package dejapoke

import (
	"cmp"
	"errors"
	"slices"
)

// Rank is a card's face value: Ace is 1, Jack 11, Queen 12, King 13. Use strength to compare two ranks.
type Rank uint8

const (
	Ace   Rank = 1
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
)

// strength orders ranks as standard poker does: 2 lowest, then up to King, and Ace highest. The ace is low only
// in the straight A-2-3-4-5, which straightHand handles.
func (r Rank) strength() uint8 {
	if r == Ace {
		return 14
	}
	return uint8(r)
}

// Suit is a card's suit. Suits never rank: they only make a flush.
type Suit uint8

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Card is one playing card.
type Card struct {
	Rank Rank
	Suit Suit
}

func (c Card) valid() bool { return c.Rank >= Ace && c.Rank <= King && c.Suit <= Spades }

// Category is a poker hand category, numbered from lowest to highest.
type Category uint8

const (
	HighCard Category = iota
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

// HandSize is the number of cards in a hand: the shared cards plus the picked ones.
const HandSize = 5

// Hand is an evaluated hand. Two hands compare with Compare; equal hands hold the same ranks, whatever the
// suits.
type Hand struct {
	Category Category
	// values are the cards' ranks in comparison order.
	values [HandSize]uint8
	// groups is the size of the group each value belongs to (4, 3, 2 or 1), or 0 throughout a straight.
	groups [HandSize]uint8
}

var (
	errInvalidCard   = errors.New("invalid card")
	errDuplicateCard = errors.New("duplicate card")
)

// Evaluate finds a hand's category and comparison order.
func Evaluate(cards [HandSize]Card) (Hand, error) {
	for i, c := range cards {
		if !c.valid() {
			return Hand{}, errInvalidCard
		}
		if slices.Contains(cards[:i], c) {
			return Hand{}, errDuplicateCard
		}
	}
	flush := true
	for _, c := range cards[1:] {
		flush = flush && c.Suit == cards[0].Suit
	}
	if top, ok := straightTop(cards); ok {
		category := Straight
		if flush {
			category = StraightFlush
		}
		return straightHand(category, top), nil
	}
	return groupedHand(cards, flush), nil
}

// straightTop reports whether the cards form a straight and the straight's top card: 5 for A-2-3-4-5 and 14
// (the ace) for 10-J-Q-K-A. Straights never wrap around.
func straightTop(cards [HandSize]Card) (uint8, bool) {
	var faces [HandSize]uint8
	for i, c := range cards {
		faces[i] = uint8(c.Rank)
	}
	slices.Sort(faces[:])
	if faces == [HandSize]uint8{1, 10, 11, 12, 13} {
		return 14, true
	}
	for i := 1; i < HandSize; i++ {
		if faces[i] != faces[0]+uint8(i) {
			return 0, false
		}
	}
	return faces[HandSize-1], true
}

// straightHand orders a straight from its top card down, so the ace counts low in A-2-3-4-5.
func straightHand(category Category, top uint8) Hand {
	h := Hand{Category: category}
	for i := range h.values {
		h.values[i] = top - uint8(i)
	}
	return h
}

// groupedHand handles every category but the straights. Cards are ordered by group (four, three, pair,
// single), larger groups first, then higher ranks first.
func groupedHand(cards [HandSize]Card, flush bool) Hand {
	var count [King + 1]int
	for _, c := range cards {
		count[c.Rank]++
	}
	slices.SortFunc(cards[:], func(a, b Card) int {
		return cmp.Or(
			cmp.Compare(count[b.Rank], count[a.Rank]),
			cmp.Compare(b.Rank.strength(), a.Rank.strength()),
		)
	})
	var h Hand
	for i, c := range cards {
		h.values[i] = c.Rank.strength()
		h.groups[i] = uint8(count[c.Rank])
	}
	switch first, second := count[cards[0].Rank], count[cards[3].Rank]; {
	case first == 4:
		h.Category = FourOfAKind
	case first == 3 && second == 2:
		h.Category = FullHouse
	case flush:
		h.Category = Flush
	case first == 3:
		h.Category = ThreeOfAKind
	case first == 2 && count[cards[2].Rank] == 2:
		h.Category = TwoPairs
	case first == 2:
		h.Category = OnePair
	default:
		h.Category = HighCard
	}
	return h
}

// Compare returns a negative number when a loses to b, a positive number when a beats b, and 0 when they tie.
// The category decides first, then the ranks in comparison order; suits never break a tie.
func Compare(a, b Hand) int {
	return cmp.Or(cmp.Compare(a.Category, b.Category), slices.Compare(a.values[:], b.values[:]))
}

// Reasons a hand was won or tied, as the reveal and the rules screen explain them.
const (
	ReasonCategory   = "category"   // the categories differ
	ReasonRank       = "rank"       // the same category; Group, High and Low say which cards decided
	ReasonTie        = "tie"        // the same ranks, whatever the suits
	ReasonIncomplete = "incomplete" // a player picked fewer than 3 cards
)

// Groups name where two hands of one category first differ.
const (
	GroupFour   = "four"
	GroupThree  = "three"
	GroupPair   = "pair"
	GroupSingle = "single"
	GroupTop    = "top" // a straight's top card
)

// Reason says what decided between two hands, the same from either side: High is the winner's rank where the
// hands first differ and Low the loser's. Ranks are card ranks, so an ace is 1 even where it counts high.
type Reason struct {
	Kind  string `json:"kind"`
	Group string `json:"group,omitempty"`
	High  Rank   `json:"high,omitempty"`
	Low   Rank   `json:"low,omitempty"`
}

// Explain finds what Compare decided on.
func Explain(a, b Hand) Reason {
	if a.Category != b.Category {
		return Reason{Kind: ReasonCategory}
	}
	i := 0
	for i < HandSize && a.values[i] == b.values[i] {
		i++
	}
	if i == HandSize {
		return Reason{Kind: ReasonTie}
	}
	group := [...]string{0: GroupTop, 1: GroupSingle, 2: GroupPair, 3: GroupThree, 4: GroupFour}[a.groups[i]]
	high, low := a.values[i], b.values[i]
	if high < low {
		high, low = low, high
	}
	return Reason{Kind: ReasonRank, Group: group, High: faceOf(high), Low: faceOf(low)}
}

// faceOf turns a comparison value back into a card rank: the ace counts 14 high and 1 low.
func faceOf(v uint8) Rank {
	if v == 14 {
		return Ace
	}
	return Rank(v)
}
