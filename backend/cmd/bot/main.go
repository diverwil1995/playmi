// Command bot load-tests a playmi server with simulated players. Each bot is one phone: it joins over HTTP,
// keeps its cookie, plays over its own WebSocket at a human pace and measures what it sees. The first bot of
// each room opens it, starts one match and closes the room when the match is over.
//
//	go run ./cmd/bot -url https://playmi-wilson.fly.dev -game flagmemory -players 50
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("bot failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	var cfg config
	flag.StringVar(&cfg.base, "url", "http://localhost:8080", "server to test")
	flag.StringVar(&cfg.game, "game", "quiz", "game to play: quiz or flagmemory")
	flag.IntVar(&cfg.players, "players", 50, "bots per room, the owner included")
	flag.IntVar(&cfg.rooms, "rooms", 1, "rooms played at the same time")
	flag.DurationVar(&cfg.ramp, "ramp", 5*time.Second, "how long the bots of a room take to join, like a group scanning the code")
	flag.DurationVar(&cfg.think, "think", 8*time.Second, "longest time a bot takes to answer or start picking")
	timeout := flag.Duration("timeout", 20*time.Minute, "give up after this long")
	flag.Parse()
	if cfg.game != "quiz" && cfg.game != "flagmemory" {
		return fmt.Errorf("unknown game %q", cfg.game)
	}
	if cfg.players < 2 {
		return errors.New("both games need at least 2 players")
	}
	u, err := url.Parse(cfg.base)
	if err != nil {
		return fmt.Errorf("parse -url: %w", err)
	}
	cfg.ws = *u
	cfg.ws.Scheme = map[string]string{"https": "wss", "http": "ws"}[u.Scheme]
	if cfg.ws.Scheme == "" {
		return fmt.Errorf("-url must be http or https, not %q", u.Scheme)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	start := time.Now()
	results := make([][]*result, cfg.rooms)
	errs := make([]error, cfg.rooms)
	var wg sync.WaitGroup
	for i := range cfg.rooms {
		wg.Go(func() { results[i], errs[i] = playRoom(ctx, cfg, i) })
	}
	wg.Wait()
	if failed := report(os.Stdout, cfg, results, time.Since(start)); failed > 0 {
		errs = append(errs, fmt.Errorf("%d bots failed", failed))
	}
	return errors.Join(errs...)
}

// config is what every bot needs to know.
type config struct {
	base    string
	ws      url.URL // base with the WebSocket scheme
	game    string
	players int
	rooms   int
	ramp    time.Duration
	think   time.Duration
}

// playRoom opens a room, lets its bots play one match and returns what each bot measured. It returns an error
// only when the room could not be played at all; problems of single bots are in their results.
func playRoom(ctx context.Context, cfg config, index int) ([]*result, error) {
	owner := newBot(cfg, index, 0)
	code, err := owner.createRoom(ctx)
	if err != nil {
		return nil, fmt.Errorf("room %d: %w", index+1, err)
	}
	slog.Info("room opened", "room", code, "players", cfg.players)

	// The owner's closing the room is what ends everyone else's run.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]*result, cfg.players)
	var wg sync.WaitGroup
	for i := range cfg.players {
		b := owner
		if i > 0 {
			b = newBot(cfg, index, i)
		}
		delay := cfg.ramp * time.Duration(i) / time.Duration(cfg.players)
		wg.Go(func() {
			results[i] = b.play(ctx, code, delay)
			if i == 0 {
				// Closing the room ends everyone's connection; the grace is for a bot that never got one.
				time.AfterFunc(10*time.Second, cancel)
			}
		})
	}
	wg.Wait()
	return results, nil
}
