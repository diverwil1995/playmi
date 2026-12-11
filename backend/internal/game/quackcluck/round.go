package quackcluck

import (
	"cmp"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// draw picks the round's prompt from the match seed and the round number alone, so the state needs no random
// generator, which would change with every draw. It returns the prompt and the deck with it marked used.
// Once every drawable prompt has been used the deck is reshuffled; spicy prompts are drawable only when the
// owner includes them.
func (s state) draw() (int, map[int]bool) {
	used := maps.Clone(s.used)
	var fresh []int
	for i, p := range s.m.pool {
		if (!p.Spicy || s.m.settings.Spicy) && !used[i] {
			fresh = append(fresh, i)
		}
	}
	if len(fresh) == 0 {
		for i, p := range s.m.pool {
			if !p.Spicy || s.m.settings.Spicy {
				delete(used, i)
				fresh = append(fresh, i)
			}
		}
	}
	rng := rand.New(rand.NewPCG(s.m.seed, uint64(s.round)))
	prompt := fresh[rng.IntN(len(fresh))]
	used[prompt] = true
	return prompt, used
}

// normalize folds full-width and half-width forms (NFKC) and case, and removes whitespace and punctuation.
// There is no Traditional and Simplified folding: prompts are in Traditional Chinese and players type it.
func normalize(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return r
	}, strings.ToLower(norm.NFKC.String(text)))
}

// group is the players who gave the same answer.
type group struct {
	text    string   // as typed by the earliest submitter
	players []string // in the order they submitted
	points  int      // each
}

// result is a round's outcome.
type result struct {
	groups  []group        // exactly two first, then three or more, then lone answers
	missing []string       // players who did not answer, in roster order
	points  map[string]int // this round, by player
}

// pair is two players in roster order.
type pair [2]string

// score groups the answers, awards points and counts the pairs who matched as exactly two.
func (s state) score() state {
	byKey := map[string][]string{}
	for id, a := range s.answers {
		byKey[a.key] = append(byKey[a.key], id)
	}
	earlier := func(a, b string) int {
		return cmp.Or(s.answers[a].at.Compare(s.answers[b].at), cmp.Compare(s.rosterIndex(a), s.rosterIndex(b)))
	}
	r := &result{points: map[string]int{}}
	for _, ids := range byKey {
		slices.SortFunc(ids, earlier)
		g := group{text: s.answers[ids[0]].text, players: ids}
		switch {
		case len(ids) == 2:
			g.points = PairPoints
		case len(ids) > 2:
			g.points = CrowdPoints
		}
		r.groups = append(r.groups, g)
	}
	kind := func(g group) int {
		switch {
		case len(g.players) == 2:
			return 0
		case len(g.players) > 2:
			return 1
		}
		return 2
	}
	slices.SortFunc(r.groups, func(a, b group) int {
		return cmp.Or(cmp.Compare(kind(a), kind(b)), earlier(a.players[0], b.players[0]))
	})

	s.totals = maps.Clone(s.totals)
	s.pairs = maps.Clone(s.pairs)
	for _, g := range r.groups {
		for _, id := range g.players {
			r.points[id] = g.points
			s.totals[id] += g.points
		}
		if len(g.players) == 2 {
			p := pair{g.players[0], g.players[1]}
			if s.rosterIndex(p[0]) > s.rosterIndex(p[1]) {
				p[0], p[1] = p[1], p[0]
			}
			s.pairs[p]++
		}
	}
	for _, p := range s.m.roster {
		if _, ok := s.answers[p.ID]; !ok {
			r.missing = append(r.missing, p.ID)
		}
	}
	s.result = r
	return s
}

// bestPartners returns the pairs who matched as exactly two most often, in roster order, and how often; none
// when no pair matched.
func (s state) bestPartners() ([]pair, int) {
	most := 0
	for _, n := range s.pairs {
		most = max(most, n)
	}
	if most == 0 {
		return nil, 0
	}
	var best []pair
	for p, n := range s.pairs {
		if n == most {
			best = append(best, p)
		}
	}
	slices.SortFunc(best, func(a, b pair) int {
		return cmp.Or(cmp.Compare(s.rosterIndex(a[0]), s.rosterIndex(b[0])), cmp.Compare(s.rosterIndex(a[1]), s.rosterIndex(b[1])))
	})
	return best, most
}
