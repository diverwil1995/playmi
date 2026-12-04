package main

import (
	"slices"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	ds := make([]time.Duration, 100)
	for i := range ds {
		ds[i] = time.Duration(100-i) * time.Millisecond // unsorted on purpose
	}
	for _, c := range []struct {
		p    int
		want time.Duration
	}{{50, 50 * time.Millisecond}, {95, 95 * time.Millisecond}, {100, 100 * time.Millisecond}, {1, time.Millisecond}} {
		if got := percentile(ds, c.p); got != c.want {
			t.Errorf("p%d = %s, want %s", c.p, got, c.want)
		}
	}
	if got := percentile([]time.Duration{7}, 95); got != 7 {
		t.Errorf("p95 of one value = %s, want it", got)
	}
}

// The server accepts a selection only of five different flags, all among the tiles.
func TestChooseIsAValidSelection(t *testing.T) {
	tiles := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for _, memorised := range [][]string{nil, {"a", "b", "x", "y"}, {"a", "b", "c", "d", "e", "f"}} {
		for _, recall := range []float64{0, 0.7, 1} {
			got := choose(tiles, memorised, recall)
			if len(got) != 5 || len(slices.Compact(slices.Sorted(slices.Values(got)))) != 5 {
				t.Fatalf("choose(%v, %v) = %v, want five different flags", memorised, recall, got)
			}
			for _, code := range got {
				if !slices.Contains(tiles, code) {
					t.Fatalf("choose picked %q, which is not a tile", code)
				}
			}
		}
	}
	got := choose(tiles, []string{"a", "b", "c", "x"}, 1)
	for _, code := range []string{"a", "b", "c"} {
		if !slices.Contains(got, code) {
			t.Errorf("with full recall choose(...) = %v, want every memorised tile", got)
		}
	}
}

// A bot must act early enough for its whole plan to reach the server before the phase ends.
func TestThinkWithinLeavesTime(t *testing.T) {
	b := &bot{cfg: config{think: 8 * time.Second}}
	for range 100 {
		if d := b.thinkWithin(10*time.Second, 7*time.Second); d > 2*time.Second {
			t.Fatalf("thinkWithin(10s, 7s) = %s, leaves less than a second", d)
		}
		if d := b.thinkWithin(500*time.Millisecond, 0); d != 0 {
			t.Fatalf("thinkWithin with no time left = %s, want 0", d)
		}
	}
}
