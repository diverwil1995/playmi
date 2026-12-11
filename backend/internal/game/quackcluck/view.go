package quackcluck

import (
	"cmp"
	"slices"
)

// View is what one viewer sees. Nobody, spectators included, receives another player's answer before the
// reveal: the answer phase shows only who has submitted.
type View struct {
	Phase  string      `json:"phase"`
	Round  int         `json:"round"` // 1-based
	Rounds int         `json:"rounds"`
	Prompt *PromptView `json:"prompt"` // answer and reveal
	// Online is the "everyone" that ends a phase early: players of the match who are online.
	Online int `json:"online"`
	// Spectator is true for anyone who joined after the start.
	Spectator bool `json:"spectator"`

	Submitted  []Named `json:"submitted"`  // answer: who has submitted, in roster order
	YourAnswer string  `json:"yourAnswer"` // answer and reveal: the viewer's own, as typed; empty if none

	Groups    []Group    `json:"groups"`    // reveal: exactly two first, then three or more, then lone answers
	Missing   []Named    `json:"missing"`   // reveal: players who did not answer
	Standings []Standing `json:"standings"` // reveal and finished: every player, by total
	Read      int        `json:"read"`      // reveal: online players done reading
	YouRead   bool       `json:"youRead"`   // reveal: the viewer is done reading

	BestPartners []Partners `json:"bestPartners"` // finished: empty when no pair matched
}

// PromptView is the round's prompt: the blank comes after Before or before After, one of which is empty.
type PromptView struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// Named is a player.
type Named struct {
	Player string `json:"player"`
	Name   string `json:"name"`
}

// Group is one answer in the reveal and the players who gave it, in the order they submitted. Answer is as
// the earliest of them typed it; Points is what each of them scored.
type Group struct {
	Answer  string  `json:"answer"`
	Players []Named `json:"players"`
	Points  int     `json:"points"`
}

// Standing is one player's line in a ranking. Equal totals share a place. Round is the points of the last
// round, in the reveal.
type Standing struct {
	Player string `json:"player"`
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Round  int    `json:"round"`
	Place  int    `json:"place"`
}

// Partners is a pair who matched as exactly two most often, and how often.
type Partners struct {
	Players [2]Named `json:"players"`
	Times   int      `json:"times"`
}

func (s state) View(viewer string) any {
	v := View{
		Phase:     s.phase,
		Round:     s.round,
		Rounds:    s.m.settings.Rounds,
		Online:    s.online(),
		Spectator: !s.inRoster(viewer),
	}
	if s.phase != PhaseFinished {
		p := s.m.pool[s.prompt]
		v.Prompt = &PromptView{Before: p.Before, After: p.After}
		v.YourAnswer = s.answers[viewer].text
	}
	switch s.phase {
	case PhaseAnswer:
		for _, p := range s.m.roster {
			if _, ok := s.answers[p.ID]; ok {
				v.Submitted = append(v.Submitted, s.named(p.ID))
			}
		}
	case PhaseReveal:
		for _, g := range s.result.groups {
			group := Group{Answer: g.text, Points: g.points}
			for _, id := range g.players {
				group.Players = append(group.Players, s.named(id))
			}
			v.Groups = append(v.Groups, group)
		}
		for _, id := range s.result.missing {
			v.Missing = append(v.Missing, s.named(id))
		}
		for _, p := range s.m.roster {
			if !s.offline[p.ID] && s.read[p.ID] {
				v.Read++
			}
		}
		v.YouRead = s.read[viewer]
		v.Standings = s.standings()
	case PhaseFinished:
		v.Standings = s.standings()
		best, times := s.bestPartners()
		for _, p := range best {
			v.BestPartners = append(v.BestPartners, Partners{Players: [2]Named{s.named(p[0]), s.named(p[1])}, Times: times})
		}
	}
	return v
}

// standings ranks every player by total; the roster is at most MaxPlayers, so nobody is left out. Equal
// totals keep the roster order, so every viewer sees the same list.
func (s state) standings() []Standing {
	ranks := make([]Standing, len(s.m.roster))
	for i, p := range s.m.roster {
		ranks[i] = Standing{Player: p.ID, Name: p.Name, Total: s.totals[p.ID]}
		if s.result != nil {
			ranks[i].Round = s.result.points[p.ID]
		}
	}
	slices.SortStableFunc(ranks, func(a, b Standing) int { return cmp.Compare(b.Total, a.Total) })
	for i := range ranks {
		ranks[i].Place = i + 1
		if i > 0 && ranks[i].Total == ranks[i-1].Total {
			ranks[i].Place = ranks[i-1].Place
		}
	}
	return ranks
}

func (s state) named(id string) Named { return Named{Player: id, Name: s.name(id)} }
