package content

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/diverwil1995/playmi/internal/game/flagmemory"
)

// examplesFile holds the flags of the practice round on the flag memory rules screen. The practice should look
// like a real round, so this test holds it to the rules a real round is drawn by.
const examplesFile = "../../../frontend/games/flagmemory/examples.json"

func TestFlagMemoryRulesExamples(t *testing.T) {
	data, err := os.ReadFile(examplesFile)
	if err != nil {
		t.Fatal(err)
	}
	var ex struct {
		Memorise []string `json:"memorise"`
		Tiles    []string `json:"tiles"`
	}
	if err := json.Unmarshal(data, &ex); err != nil {
		t.Fatalf("%s: %v", examplesFile, err)
	}
	pool, err := flagmemory.LoadFlags(FlagNames, FlagRules)
	if err != nil {
		t.Fatal(err)
	}

	// As in a real round, some memorised flags are not among the tiles, and the rest are.
	answers := 0
	for _, code := range ex.Memorise {
		if slices.Contains(ex.Tiles, code) {
			answers++
		}
	}
	if answers == 0 || answers == len(ex.Memorise) {
		t.Errorf("%d of the %d memorised flags are among the tiles; want some but not all", answers, len(ex.Memorise))
	}

	round := slices.Concat(ex.Memorise, ex.Tiles)
	slices.Sort(round)
	round = slices.Compact(round)
	for _, code := range round {
		if !slices.ContainsFunc(pool.Flags, func(f flagmemory.Flag) bool { return f.Code == code }) {
			t.Errorf("%s is not a drawable flag", code)
		}
	}
	for _, group := range pool.Similar {
		var inRound []string
		for _, code := range group {
			if slices.Contains(round, code) {
				inRound = append(inRound, code)
			}
		}
		if len(inRound) > 1 {
			t.Errorf("%v look nearly identical and never appear in one round; replace all but one", inRound)
		}
	}
}
