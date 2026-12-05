package flagmemory

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// draw is one round's flags.
type draw struct {
	memorised []string        // in the order they are shown
	answers   map[string]bool // the memorised flags that are among the tiles
	tiles     []string        // sorted by code; each player sees them in their own order
}

// draw picks a round's flags from the match seed and the round number alone, so the state needs no random
// generator, which would change with every draw. No two flags of a round are similar.
func (m *match) draw(round int) draw {
	rng := rand.New(rand.NewPCG(m.seed, uint64(round)<<32))
	need := m.settings.Flags - Answers + Tiles
	picked := make([]string, 0, need)
	for _, i := range rng.Perm(len(m.flags)) {
		code := m.flags[i].Code
		if slices.ContainsFunc(picked, func(p string) bool { return m.similar[code][p] }) {
			continue
		}
		if picked = append(picked, code); len(picked) == need {
			break
		}
	}
	// picked is in random order: the first Flags are memorised, and the first Answers of those are among the
	// tiles. Shuffling the memorised flags keeps the answers from always being shown first.
	d := draw{
		memorised: slices.Clone(picked[:m.settings.Flags]),
		answers:   map[string]bool{},
		tiles:     append(slices.Clone(picked[:Answers]), picked[m.settings.Flags:]...),
	}
	rng.Shuffle(len(d.memorised), func(i, j int) { d.memorised[i], d.memorised[j] = d.memorised[j], d.memorised[i] })
	for _, code := range picked[:Answers] {
		d.answers[code] = true
	}
	slices.Sort(d.tiles)
	return d
}

// inRound reports whether a player competes in the current round. From the reveal on that includes the
// players it eliminated.
func (s state) inRound(id string) bool {
	if s.result != nil {
		return slices.ContainsFunc(s.result.ranking, func(r ranked) bool { return r.id == id })
	}
	return slices.Contains(s.remaining, id)
}

// tilesFor arranges the tiles for one player, differently for each so neighbours cannot copy. Spectators see
// them sorted.
func (s state) tilesFor(viewer string) []string {
	i := slices.IndexFunc(s.m.roster, func(p game.Player) bool { return p.ID == viewer })
	if i < 0 || !s.inRound(viewer) {
		return s.draw.tiles
	}
	rng := rand.New(rand.NewPCG(s.m.seed, uint64(s.round)<<32|uint64(i+1)))
	order := make([]string, len(s.draw.tiles))
	for to, from := range rng.Perm(len(order)) {
		order[to] = s.draw.tiles[from]
	}
	return order
}

// ranked is one player's result in a round.
type ranked struct {
	id       string
	selected bool // selected at least one flag
	correct  int
	at       time.Time // when the selection was locked
	place    int       // 1-based; players who tie exactly share a place
}

// tied reports an exact tie: the same number correct, submitted at the same moment.
func tied(a, b ranked) bool {
	return a.selected == b.selected && a.correct == b.correct && a.at.Equal(b.at)
}

// result is a round's outcome.
type result struct {
	ranking    []ranked // every player who was in the round, best first
	eliminated []ranked // best first
}

// players lists everyone who was in the round, best first.
func (r *result) players() []string {
	ids := make([]string, len(r.ranking))
	for i, p := range r.ranking {
		ids[i] = p.id
	}
	return ids
}

// score ranks the round, eliminates players and decides whether the match is over. at is when the pick
// phase ended; selections that were not submitted are locked then.
func (s state) score(at time.Time) state {
	ranking := make([]ranked, len(s.remaining))
	for i, id := range s.remaining {
		sel := s.selections[id]
		r := ranked{id: id, selected: len(sel) > 0, at: at}
		if t, ok := s.submitted[id]; ok {
			r.at = t
		}
		for _, code := range sel {
			if s.draw.answers[code] {
				r.correct++
			}
		}
		ranking[i] = r
	}
	// Stable, so exact ties keep the roster order and every viewer sees the same list.
	slices.SortStableFunc(ranking, func(a, b ranked) int {
		if a.selected != b.selected {
			if a.selected {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.correct, a.correct), a.at.Compare(b.at))
	})
	for i := range ranking {
		ranking[i].place = i + 1
		if i > 0 && tied(ranking[i], ranking[i-1]) {
			ranking[i].place = ranking[i-1].place
		}
	}

	played := slices.IndexFunc(ranking, func(r ranked) bool { return !r.selected })
	if played < 0 {
		played = len(ranking)
	}
	s.result = &result{ranking: ranking}
	if played == 0 {
		s.winners = slices.Clone(s.remaining) // nobody selected anything: the round is void and the match ends
		return s
	}
	// Players without a selection are all eliminated. If that is fewer than half, the lowest of the others
	// make up the rest, except that players tied exactly with the last one to stay all stay.
	keep := min(played, len(ranking)-len(ranking)/2)
	for keep < played && tied(ranking[keep], ranking[keep-1]) {
		keep++
	}
	s.result.eliminated = ranking[keep:]
	s.out = append(slices.Clip(s.out), s.result.eliminated)
	s.remaining = slices.DeleteFunc(slices.Clone(s.remaining), func(id string) bool {
		return slices.ContainsFunc(s.result.eliminated, func(r ranked) bool { return r.id == id })
	})

	if len(s.result.eliminated) == 0 {
		s.quiet++
	} else {
		s.quiet = 0
	}
	if len(s.remaining) == 1 || s.quiet >= QuietRounds {
		s.winners = slices.Clone(s.remaining)
	}
	return s
}
