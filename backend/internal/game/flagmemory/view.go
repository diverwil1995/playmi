package flagmemory

import (
	"slices"

	"github.com/diverwil1995/playmi/internal/game"
)

// View is what one viewer sees. Fields that are nil are not shown in this phase or to this viewer: which flags
// are memorised never reaches spectators before the reveal, and nobody receives them again in the pick phase.
type View struct {
	Phase     string `json:"phase"`
	Round     int    `json:"round"`     // 1-based
	Remaining int    `json:"remaining"` // players still in
	// Online is the "everyone" that ends a phase early: remaining players online, or in the reveal the players of
	// the round who are online.
	Online int `json:"online"`
	// Spectator is true for anyone not competing in this round: eliminated earlier, or joined after the start.
	Spectator bool `json:"spectator"`

	Preload  []string `json:"preload"`  // prepare: every image of the round, sorted, to players only
	Loaded   int      `json:"loaded"`   // prepare: remaining players who have loaded
	Memorise []string `json:"memorise"` // memorise: in the order shown, to players only

	Tiles     []string `json:"tiles"`     // pick and reveal: in the viewer's own order
	Selection []string `json:"selection"` // pick and reveal: the viewer's
	Submitted bool     `json:"submitted"` // the viewer has locked their selection
	Done      int      `json:"done"`      // pick: remaining players who have submitted

	Memorised   []Shown `json:"memorised"`   // reveal and finished: the last round's memorised flags
	YourCorrect *int    `json:"yourCorrect"` // reveal and finished: for players of the last round
	Ranking     []Rank  `json:"ranking"`     // reveal and finished: the last round
	Eliminated  []Named `json:"eliminated"`  // reveal and finished: who the last round eliminated
	Read        int     `json:"read"`        // reveal: online players of the round who are done reading it
	YouRead     bool    `json:"youRead"`     // reveal: the viewer is done reading

	Final []FinalRank `json:"final"` // finished
}

// Shown is a memorised flag in the reveal, with its name in every language, since each phone picks its own.
// Answer marks the ones that were among the tiles.
type Shown struct {
	Code   string            `json:"code"`
	Names  map[string]string `json:"names"`
	Answer bool              `json:"answer"`
}

// Rank is one line of a round's ranking. Players who tie exactly share a place.
type Rank struct {
	Player   string `json:"player"`
	Name     string `json:"name"`
	Correct  int    `json:"correct"`
	Selected bool   `json:"selected"` // false for a player who selected nothing
	Place    int    `json:"place"`
}

// Named is a player.
type Named struct {
	Player string `json:"player"`
	Name   string `json:"name"`
}

// FinalRank is one line of the final ranking. Round is the round the player was eliminated in, 0 for winners.
type FinalRank struct {
	Player string `json:"player"`
	Name   string `json:"name"`
	Place  int    `json:"place"`
	Round  int    `json:"round"`
}

func (s state) View(viewer string) any {
	v := View{
		Phase:     s.phase,
		Round:     s.round,
		Remaining: len(s.remaining),
		Spectator: !s.inRound(viewer),
	}
	for _, id := range s.remaining {
		if !s.offline[id] {
			v.Online++
		}
		if s.loaded[id] {
			v.Loaded++
		}
		if _, ok := s.submitted[id]; ok {
			v.Done++
		}
	}
	switch s.phase {
	case PhasePrepare:
		if !v.Spectator {
			v.Preload = append(slices.Clone(s.draw.tiles), s.draw.memorised...)
			slices.Sort(v.Preload)
			v.Preload = slices.Compact(v.Preload)
		}
	case PhaseMemorise:
		if !v.Spectator {
			v.Memorise = slices.Clone(s.draw.memorised)
		}
	case PhasePick, PhaseReveal:
		v.Tiles = s.tilesFor(viewer)
		v.Selection = slices.Clone(s.selections[viewer])
		_, v.Submitted = s.submitted[viewer]
	}
	if s.result != nil {
		s.revealTo(&v, viewer)
	}
	if s.phase == PhaseReveal {
		v.Online = 0
		for _, id := range s.result.players() {
			if s.offline[id] {
				continue
			}
			v.Online++
			if s.read[id] {
				v.Read++
			}
		}
		v.YouRead = s.read[viewer]
	}
	if s.phase == PhaseFinished {
		v.Final = s.final(viewer)
	}
	return v
}

// revealTo adds the last round's outcome.
func (s state) revealTo(v *View, viewer string) {
	for _, code := range s.draw.memorised {
		v.Memorised = append(v.Memorised, Shown{Code: code, Names: s.m.names[code], Answer: s.draw.answers[code]})
	}
	ranks := make([]Rank, len(s.result.ranking))
	for i, r := range s.result.ranking {
		ranks[i] = Rank{Player: r.id, Name: s.name(r.id), Correct: r.correct, Selected: r.selected, Place: r.place}
		if r.id == viewer {
			v.YourCorrect = &r.correct
		}
	}
	v.Ranking = topAndViewer(ranks, func(r Rank) bool { return r.Player == viewer })
	for _, r := range s.result.eliminated {
		v.Eliminated = append(v.Eliminated, Named{Player: r.id, Name: s.name(r.id)})
	}
}

// final ranks the winners first, then everyone else by the round they were eliminated in, later first, and
// within one round by that round's places.
func (s state) final(viewer string) []FinalRank {
	ranks := make([]FinalRank, 0, len(s.m.roster))
	for _, id := range s.winners {
		ranks = append(ranks, FinalRank{Player: id, Name: s.name(id), Place: 1})
	}
	for round := len(s.out); round >= 1; round-- {
		group := s.out[round-1]
		for i, r := range group {
			place := len(ranks) + 1
			if i > 0 && group[i-1].place == r.place {
				place = ranks[len(ranks)-1].Place
			}
			ranks = append(ranks, FinalRank{Player: r.id, Name: s.name(r.id), Place: place, Round: round})
		}
	}
	return topAndViewer(ranks, func(r FinalRank) bool { return r.Player == viewer })
}

// topAndViewer returns the first LeaderboardSize, plus the viewer's line when it is further down.
func topAndViewer[T any](ranks []T, isViewer func(T) bool) []T {
	top := slices.Clone(ranks[:min(LeaderboardSize, len(ranks))])
	if i := slices.IndexFunc(ranks, isViewer); i >= len(top) {
		top = append(top, ranks[i])
	}
	return top
}

func (s state) name(id string) string {
	i := slices.IndexFunc(s.m.roster, func(p game.Player) bool { return p.ID == id })
	if i < 0 {
		return ""
	}
	return s.m.roster[i].Name
}
