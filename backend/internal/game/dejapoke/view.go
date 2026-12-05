package dejapoke

import "slices"

// Statuses: what a viewer is doing this round.
const (
	StatusPlaying   = "playing"   // in a pairing that is still undecided
	StatusWaiting   = "waiting"   // in a pairing that is decided, waiting for the others
	StatusBye       = "bye"       // advancing without playing this round
	StatusSpectator = "spectator" // eliminated earlier, or joined after the start
)

// View is what one viewer sees. Fields that are nil are not shown in this phase or to this viewer: card faces
// reach only the players of the hand while memorising and everyone at the reveal, and the shared cards appear
// from the pick phase on.
type View struct {
	Phase     string `json:"phase"`
	Round     int    `json:"round"`  // 1-based
	Hand      int    `json:"hand"`   // hands dealt this round, ties included; 0 during pairing
	BestOf    int    `json:"bestOf"` // the series length: 1, 3 or 5
	Remaining int    `json:"remaining"`
	Status    string `json:"status"`

	Opponent *Named `json:"opponent"` // the viewer's opponent this round
	Wins     int    `json:"wins"`     // hands the viewer has won this round
	Losses   int    `json:"losses"`
	Series   string `json:"series"` // "won" or "lost" once the viewer's series is decided

	// Online is the "everyone" that ends a phase early: players in this hand who are online, or in the reveal the
	// players who played it.
	Online  int  `json:"online"`
	Done    int  `json:"done"`    // pick: players in this hand who have submitted
	Read    int  `json:"read"`    // reveal: online players of the hand who are done reading it
	YouRead bool `json:"youRead"` // reveal: the viewer is done reading

	Cards     []CardView `json:"cards"`     // memorise and reveal: in the viewer's own layout, or the deal's
	Shared    []CardView `json:"shared"`    // pick and reveal
	Selection []int      `json:"selection"` // pick and reveal: the viewer's positions
	Submitted bool       `json:"submitted"`

	Result   *Result   `json:"result"`   // reveal: the viewer's hand
	Pairings []Pairing `json:"pairings"` // pairing, reveal and finished: every pairing of the round
	Bye      *Named    `json:"bye"`      // pairing, reveal and finished

	Final []FinalRank `json:"final"` // finished
}

// CardView is a card. Rank is 1 (ace) to 13 (king).
type CardView struct {
	Rank int    `json:"rank"`
	Suit string `json:"suit"` // clubs, diamonds, hearts or spades
}

// Result is the viewer's latest hand. A hand of "" means fewer than 3 cards were picked.
type Result struct {
	YourPick  []CardView `json:"yourPick"`
	YourHand  string     `json:"yourHand"`
	TheirPick []CardView `json:"theirPick"`
	TheirHand string     `json:"theirHand"`
	Outcome   string     `json:"outcome"` // win, loss or tie
	Reason    Reason     `json:"reason"`  // what decided the hand
	ByTies    bool       `json:"byTies"`  // the series was decided after too many ties
}

// Pairing is one pairing of the round. Hands are the categories of its latest hand, "" for a player who did
// not pick 3 cards; they are empty when the pairing did not play the current hand.
type Pairing struct {
	Players [2]Named  `json:"players"`
	Wins    [2]int    `json:"wins"`
	Winner  string    `json:"winner"` // a player ID once decided
	Hands   [2]string `json:"hands"`
	Played  bool      `json:"played"` // the pairing played the current hand
}

// Named is a player.
type Named struct {
	Player string `json:"player"`
	Name   string `json:"name"`
}

// FinalRank is one line of the final ranking. Round is the round the player was eliminated in, 0 for the
// winner; players eliminated in the same round share a place.
type FinalRank struct {
	Player string `json:"player"`
	Name   string `json:"name"`
	Place  int    `json:"place"`
	Round  int    `json:"round"`
}

var (
	suitNames     = [...]string{Clubs: "clubs", Diamonds: "diamonds", Hearts: "hearts", Spades: "spades"}
	categoryNames = [...]string{
		HighCard: "highCard", OnePair: "onePair", TwoPairs: "twoPairs", ThreeOfAKind: "threeOfAKind",
		Straight: "straight", Flush: "flush", FullHouse: "fullHouse", FourOfAKind: "fourOfAKind",
		StraightFlush: "straightFlush",
	}
)

func cardViews(cards []Card) []CardView {
	if cards == nil {
		return nil
	}
	views := make([]CardView, len(cards))
	for i, c := range cards {
		views[i] = CardView{Rank: int(c.Rank), Suit: suitNames[c.Suit]}
	}
	return views
}

func (s state) View(viewer string) any {
	v := View{
		Phase:     s.phase,
		Round:     s.round,
		Hand:      s.hand,
		BestOf:    s.m.settings.BestOf,
		Remaining: len(s.remaining),
		Status:    s.status(viewer),
	}
	in := s.playing
	if s.phase == PhaseReveal {
		in = s.revealing
	}
	for _, id := range s.remaining {
		if !in(id) {
			continue
		}
		if !s.offline[id] {
			v.Online++
			if s.read[id] {
				v.Read++
			}
		}
		if _, ok := s.submitted[id]; ok {
			v.Done++
		}
	}
	v.YouRead = s.read[viewer]
	p := s.pairOf(viewer)
	if p != nil {
		me := 0
		if p.players[1] == viewer {
			me = 1
		}
		v.Opponent = &Named{Player: p.players[1-me], Name: s.name(p.players[1-me])}
		v.Wins, v.Losses = p.wins[me], p.wins[1-me]
		switch p.winner {
		case "":
		case viewer:
			v.Series = "won"
		default:
			v.Series = "lost"
		}
		if s.phase == PhaseReveal && p.last != nil && p.last.hand == s.hand {
			v.Result = result(p.last, me)
		}
	}
	switch s.phase {
	case PhaseMemorise:
		if s.playing(viewer) {
			v.Cards = s.cardsFor(viewer)
		}
	case PhasePick:
		v.Shared = cardViews(s.deal.shared[:])
		v.Selection = slices.Clone(s.selections[viewer])
		_, v.Submitted = s.submitted[viewer]
	case PhaseReveal:
		v.Shared = cardViews(s.deal.shared[:])
		v.Selection = slices.Clone(s.selections[viewer])
		_, v.Submitted = s.submitted[viewer]
		if v.Result != nil {
			v.Cards = s.cardsFor(viewer)
		} else {
			v.Cards = cardViews(s.deal.grid[:])
		}
	}
	if s.phase == PhasePairing || s.phase == PhaseReveal || s.phase == PhaseFinished {
		v.Pairings = s.pairings()
		if s.bye != "" {
			v.Bye = &Named{Player: s.bye, Name: s.name(s.bye)}
		}
	}
	if s.phase == PhaseFinished {
		v.Final = s.final(viewer)
	}
	return v
}

func (s state) status(id string) string {
	switch p := s.pairOf(id); {
	case s.bye == id:
		return StatusBye
	case p == nil:
		return StatusSpectator
	case p.winner == "":
		return StatusPlaying
	default:
		return StatusWaiting
	}
}

// cardsFor lays out the hand's 16 cards in one player's own order.
func (s state) cardsFor(id string) []CardView {
	cards := make([]Card, GridSize)
	for pos, i := range s.layout(id) {
		cards[pos] = s.deal.grid[i]
	}
	return cardViews(cards)
}

func result(h *played, me int) *Result {
	r := &Result{
		YourPick:  cardViews(h.picks[me]),
		YourHand:  handName(h, me),
		TheirPick: cardViews(h.picks[1-me]),
		TheirHand: handName(h, 1-me),
		ByTies:    h.byTies,
	}
	if h.picks[0] != nil && h.picks[1] != nil {
		r.Reason = Explain(h.hands[0], h.hands[1])
	} else {
		r.Reason = Reason{Kind: ReasonIncomplete}
	}
	switch h.winner {
	case -1:
		r.Outcome = "tie"
	case me:
		r.Outcome = "win"
	default:
		r.Outcome = "loss"
	}
	return r
}

func handName(h *played, side int) string {
	if h.picks[side] == nil {
		return ""
	}
	return categoryNames[h.hands[side].Category]
}

func (s state) pairings() []Pairing {
	views := make([]Pairing, len(s.pairs))
	for i, p := range s.pairs {
		views[i] = Pairing{Wins: p.wins, Winner: p.winner}
		for side, id := range p.players {
			views[i].Players[side] = Named{Player: id, Name: s.name(id)}
		}
		if s.phase != PhasePairing && p.last != nil && p.last.hand == s.hand {
			views[i].Played = true
			views[i].Hands = [2]string{handName(p.last, 0), handName(p.last, 1)}
		}
	}
	return views
}

// final ranks the winner first, then everyone else by the round they were eliminated in, later first.
func (s state) final(viewer string) []FinalRank {
	ranks := []FinalRank{{Player: s.winner, Name: s.name(s.winner), Place: 1}}
	for round := len(s.out); round >= 1; round-- {
		place := len(ranks) + 1
		for _, id := range s.out[round-1] {
			ranks = append(ranks, FinalRank{Player: id, Name: s.name(id), Place: place, Round: round})
		}
	}
	top := slices.Clone(ranks[:min(LeaderboardSize, len(ranks))])
	if i := slices.IndexFunc(ranks, func(r FinalRank) bool { return r.Player == viewer }); i >= len(top) {
		top = append(top, ranks[i])
	}
	return top
}
