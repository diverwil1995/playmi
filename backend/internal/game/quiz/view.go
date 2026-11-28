package quiz

import (
	"cmp"
	"slices"
)

// View is what one viewer sees. Fields that are nil are not shown in this phase or to this viewer: the
// correct answer and other players' choices never leave the server before the reveal (decision 2).
type View struct {
	Phase     string        `json:"phase"`
	Number    int           `json:"number"` // 1-based
	Total     int           `json:"total"`
	Question  *QuestionView `json:"question"` // from the answer phase on
	Answered  int           `json:"answered"` // how many players have answered the current question
	Online    int           `json:"online"`   // how many players are online, the "everyone" that ends it early
	Spectator bool          `json:"spectator"`

	YourChoice *int `json:"yourChoice"` // the viewer's own answer to the current question
	Correct    *int `json:"correct"`    // in the reveal only
	YourPoints *int `json:"yourPoints"` // in the reveal only, for players

	// In the reveal only. Counts never says who chose what, only how many chose each option.
	Counts []int  `json:"counts"`
	Ahead  *Ahead `json:"ahead"`  // for players who are not first
	Streak *int   `json:"streak"` // for players: correct answers in a row, this one included

	Leaderboard []Rank `json:"leaderboard"` // in the reveal and at the end
}

// QuestionView is a question without its answer.
type QuestionView struct {
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

// Ahead is the nearest player ranked above the viewer and how many points the viewer needs to draw level.
type Ahead struct {
	Name  string `json:"name"`
	Place int    `json:"place"`
	Gap   int    `json:"gap"`
}

// Rank is one leaderboard line. Equal scores share a place.
type Rank struct {
	Player string `json:"player"`
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Place  int    `json:"place"`
}

func (s state) View(viewer string) any {
	v := View{
		Phase:     s.phase,
		Number:    s.index + 1,
		Total:     len(s.questions),
		Answered:  len(s.answers),
		Online:    len(s.roster) - len(s.offline),
		Spectator: !s.inRoster(viewer),
	}
	q := s.questions[s.index]
	if s.phase == PhaseAnswer || s.phase == PhaseReveal {
		v.Question = &QuestionView{Text: q.Text, Options: slices.Clone(q.Options[:])}
	}
	if a, ok := s.answers[viewer]; ok {
		v.YourChoice = &a.choice
	}
	if s.phase == PhaseReveal {
		v.Correct = &q.Answer
		v.Counts = make([]int, Options)
		for _, a := range s.answers {
			v.Counts[a.choice]++
		}
		if !v.Spectator {
			points := s.answers[viewer].points
			v.YourPoints = &points
			streak := s.streak(viewer)
			v.Streak = &streak
			v.Ahead = ahead(s.ranking(), viewer)
		}
	}
	if s.phase == PhaseReveal || s.phase == PhaseFinished {
		v.Leaderboard = s.leaderboard(viewer)
	}
	return v
}

// leaderboard returns the top LeaderboardSize, plus the viewer when they are further down.
func (s state) leaderboard(viewer string) []Rank {
	ranks := s.ranking()
	top := ranks[:min(LeaderboardSize, len(ranks))]
	for _, r := range ranks[len(top):] {
		if r.Player == viewer {
			return append(slices.Clip(top), r)
		}
	}
	return slices.Clone(top)
}

// ahead finds the nearest player with a higher score than viewer, or nil when nobody is ahead.
func ahead(ranks []Rank, viewer string) *Ahead {
	i := slices.IndexFunc(ranks, func(r Rank) bool { return r.Player == viewer })
	if i < 0 {
		return nil
	}
	for j := i - 1; j >= 0; j-- {
		if ranks[j].Score > ranks[i].Score {
			return &Ahead{Name: ranks[j].Name, Place: ranks[j].Place, Gap: ranks[j].Score - ranks[i].Score}
		}
	}
	return nil
}

// ranking ranks every player, best first. During the reveal it already counts the current question.
func (s state) ranking() []Rank {
	ranks := make([]Rank, len(s.roster))
	for i, p := range s.roster {
		ranks[i] = Rank{Player: p.ID, Name: p.Name, Score: s.scores[p.ID] + s.answers[p.ID].points}
	}
	// Stable, so equal scores keep the join order and every viewer sees the same list.
	slices.SortStableFunc(ranks, func(a, b Rank) int { return cmp.Compare(b.Score, a.Score) })
	for i := range ranks {
		ranks[i].Place = i + 1
		if i > 0 && ranks[i].Score == ranks[i-1].Score {
			ranks[i].Place = ranks[i-1].Place
		}
	}
	return ranks
}
