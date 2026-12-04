package dejapoke

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// examplesFile holds the hands the rules screen shows. The screen states which hand wins and why, so this test
// holds it to what the game actually decides.
const examplesFile = "../../../../frontend/games/dejapoke/examples.json"

type examples struct {
	Ladder []struct {
		Category string `json:"category"`
		Cards    string `json:"cards"`
	} `json:"ladder"`
	Comparisons []struct {
		Shared string    `json:"shared"`
		A      string    `json:"a"`
		B      string    `json:"b"`
		Hands  [2]string `json:"hands"`  // the categories of a and b
		Winner string    `json:"winner"` // a, b or tie
		Reason Reason    `json:"reason"`
	} `json:"comparisons"`
}

func TestRulesExamples(t *testing.T) {
	data, err := os.ReadFile(examplesFile)
	if err != nil {
		t.Fatal(err)
	}
	var ex examples
	if err := json.Unmarshal(data, &ex); err != nil {
		t.Fatalf("%s: %v", examplesFile, err)
	}

	if len(ex.Ladder) != len(categoryNames) {
		t.Errorf("the ladder shows %d categories, want all %d", len(ex.Ladder), len(categoryNames))
	}
	for i, step := range ex.Ladder {
		h := evaluate(t, step.Cards)
		if got := categoryNames[h.Category]; got != step.Category {
			t.Errorf("ladder %d: %s is %s, not %s", i+1, step.Cards, got, step.Category)
		}
		if i > 0 && Compare(evaluate(t, ex.Ladder[i-1].Cards), h) <= 0 {
			t.Errorf("ladder %d: %s does not beat %s; list the categories from highest to lowest", i+1, ex.Ladder[i-1].Cards, step.Cards)
		}
	}

	for i, c := range ex.Comparisons {
		a, b := evaluate(t, c.Shared+" "+c.A), evaluate(t, c.Shared+" "+c.B)
		if got := [2]string{categoryNames[a.Category], categoryNames[b.Category]}; got != c.Hands {
			t.Errorf("comparison %d: the hands are %v, not %v", i+1, got, c.Hands)
		}
		winner := map[int]string{1: "a", -1: "b", 0: "tie"}[Compare(a, b)]
		if winner != c.Winner {
			t.Errorf("comparison %d: %s + %s against %s: the winner is %s, not %s", i+1, c.Shared, c.A, c.B, winner, c.Winner)
		}
		if got := Explain(a, b); got != c.Reason {
			t.Errorf("comparison %d: the reason is %+v, not %+v", i+1, got, c.Reason)
		}
		if len(strings.Fields(c.Shared)) != SharedCards || len(strings.Fields(c.A)) != Picks || len(strings.Fields(c.B)) != Picks {
			t.Errorf("comparison %d: want %d shared cards and %d picked by each side, as in the game", i+1, SharedCards, Picks)
		}
	}
}
