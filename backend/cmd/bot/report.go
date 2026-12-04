package main

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"time"
)

// latencyTarget is the goal for the p95 from an action to the view that shows it, so that a tap feels immediate.
const latencyTarget = 300 * time.Millisecond

// report prints what every bot measured, summed over all rooms, and returns how many bots failed.
func report(w io.Writer, cfg config, rooms [][]*result, took time.Duration) int {
	var (
		latency, preload []time.Duration
		rates            []float64 // bytes per second per bot
		joined, missed   int
		messages         int
		failures         = map[string]int{} // by error, so 50 bots failing alike print one line
		failed           int
	)
	for _, room := range rooms {
		for _, r := range room {
			if r == nil {
				continue
			}
			if r.joined {
				joined++
			}
			resultMu.Lock()
			preload = append(preload, r.preload...)
			resultMu.Unlock()
			latency = append(latency, r.latency...)
			missed += r.missed
			messages += r.messages
			if r.online > 0 {
				rates = append(rates, float64(r.bytes)/r.online.Seconds())
			}
			if r.err != nil {
				failed++
				failures[r.err.Error()]++
			}
		}
	}

	p := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format+"\n", args...) }
	p("")
	p("%s, %d room(s) x %d bots, %s, took %s", cfg.game, cfg.rooms, cfg.players, cfg.base, took.Round(time.Second))
	p("joined:              %d of %d", joined, cfg.rooms*cfg.players)
	verdict := "over the target"
	if len(latency) > 0 && percentile(latency, 95) < latencyTarget {
		verdict = "within the target"
	}
	p("action to view:      %s; p95 %s %s", summary(latency), verdict, latencyTarget)
	if len(preload) > 0 {
		p("images per round:    %s", summary(preload))
	}
	if len(rates) > 0 {
		slices.Sort(rates)
		var sum float64
		for _, r := range rates {
			sum += r
		}
		p("received per phone:  mean %.1f KB/s, max %.1f KB/s, %d views in all", sum/float64(len(rates))/1000, rates[len(rates)-1]/1000, messages)
	}
	p("actions never shown: %d", missed)
	p("bots that failed:    %d", failed)
	for _, f := range slices.Sorted(maps.Keys(failures)) {
		p("  %d x %s", failures[f], f)
	}
	p("CPU and memory are not measured here: read them on the server for the last %s", took.Round(time.Minute)+time.Minute)
	return failed
}

func summary(ds []time.Duration) string {
	if len(ds) == 0 {
		return "none measured"
	}
	ms := func(d time.Duration) string { return d.Round(time.Millisecond).String() }
	return fmt.Sprintf("n=%d p50 %s, p95 %s, p99 %s, max %s", len(ds),
		ms(percentile(ds, 50)), ms(percentile(ds, 95)), ms(percentile(ds, 99)), ms(slices.Max(ds)))
}

// percentile is the nearest-rank percentile: the smallest value that at least p percent of ds do not exceed.
func percentile(ds []time.Duration, p int) time.Duration {
	sorted := slices.Sorted(slices.Values(ds))
	rank := (p*len(sorted) + 99) / 100 // ceil(p/100 * n)
	return sorted[max(rank, 1)-1]
}
