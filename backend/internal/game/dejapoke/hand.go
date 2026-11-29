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
