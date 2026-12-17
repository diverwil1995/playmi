package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// statusRoomClosed is internal/realtime's close code for a room the owner closed, the normal end of a run.
const statusRoomClosed websocket.StatusCode = 4005

// avatars are the names frontend/app/avatar.tsx draws; the server checks only their form.
var avatars = []string{"duck", "chick", "bearded-dragon", "leopard-gecko"}

// result is what one bot measured.
type result struct {
	joined   bool
	err      error           // why the bot stopped early; nil after a normal end
	latency  []time.Duration // from sending an action to the first view that shows it
	preload  []time.Duration // flag memory: loading one round's images
	missed   int             // actions no view ever showed
	bytes    int64           // received over the WebSocket
	messages int
	online   time.Duration // how long the WebSocket was open
}

// view is the part of the room's view a bot reads; see internal/room/view.go.
type view struct {
	Members []struct {
		Online bool `json:"online"`
	} `json:"members"`
	Setup struct {
		Game string `json:"game"`
	} `json:"setup"`
	CanStart    bool            `json:"canStart"`
	Finished    bool            `json:"finished"`
	RemainingMs int64           `json:"remainingMs"`
	Game        json.RawMessage `json:"game"`

	quiz quizView
	flag flagView
}

// quizView is the part of internal/game/quiz's view a bot reads.
type quizView struct {
	Phase      string `json:"phase"`
	Number     int    `json:"number"`
	Spectator  bool   `json:"spectator"`
	YourChoice *int   `json:"yourChoice"`
}

// flagView is the part of internal/game/flagmemory's view a bot reads.
type flagView struct {
	Phase     string   `json:"phase"`
	Round     int      `json:"round"`
	Spectator bool     `json:"spectator"`
	Preload   []string `json:"preload"`
	Memorise  []string `json:"memorise"`
	Tiles     []string `json:"tiles"`
	Selection []string `json:"selection"`
	Submitted bool     `json:"submitted"`
}

// step is an action the bot plans to send. expect reports whether a view shows it; nil means nothing to measure.
// A step without a message only makes the bot look at the latest view again.
type step struct {
	at     time.Time
	msg    map[string]any
	expect func(*view) bool
}

// sent is a step waiting for the view that shows it.
type sent struct {
	at     time.Time
	expect func(*view) bool
}

type bot struct {
	cfg   config
	name  string
	owner bool
	http  *http.Client // pages, the API and images; may use HTTP/2 like a phone
	ws    *http.Client // the WebSocket upgrade, which needs HTTP/1.1

	images map[string]bool // flag images already loaded, like the browser's cache; the server marks them immutable

	// What the bot has done, so a view that arrives twice does not make it act twice.
	setupSent, started, closing bool
	startBy                     time.Time // the owner starts with whoever is online by then
	answered                    int       // quiz: the question number last answered
	loaded, picked              int       // flag memory: the round last loaded and last picked
	memorised                   []string  // flag memory: the flags shown this round
}

func newBot(cfg config, room, index int) *bot {
	jar, _ := cookiejar.New(nil) // never fails without options
	return &bot{
		cfg:    cfg,
		name:   fmt.Sprintf("bot%d-%02d", room+1, index+1),
		owner:  index == 0,
		http:   &http.Client{Jar: jar, Timeout: 30 * time.Second, Transport: &http.Transport{ForceAttemptHTTP2: true}},
		ws:     &http.Client{Jar: jar, Transport: &http.Transport{}},
		images: map[string]bool{},
	}
}

func (b *bot) createRoom(ctx context.Context) (string, error) {
	var room struct {
		Code string `json:"code"`
	}
	if err := b.post(ctx, "/rooms", nil, http.StatusCreated, &room); err != nil {
		return "", fmt.Errorf("create room: %w", err)
	}
	return room.Code, nil
}

func (b *bot) post(ctx context.Context, path string, body any, want int, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.cfg.base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != want {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("POST %s: %s %s", path, resp.Status, bytes.TrimSpace(msg))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// incoming is one message from the server, stamped when it arrived.
type incoming struct {
	at   time.Time
	data []byte
}

// play joins the room after delay and plays until the room closes or ctx ends.
func (b *bot) play(ctx context.Context, code string, delay time.Duration) *result {
	res := &result{}
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		res.err = ctx.Err()
		return res
	}
	body := map[string]string{"name": b.name, "avatar": avatars[rand.IntN(len(avatars))]}
	if err := b.post(ctx, "/rooms/"+code+"/players", body, http.StatusNoContent, nil); err != nil {
		res.err = fmt.Errorf("join: %w", err)
		return res
	}
	res.joined = true

	u := b.cfg.ws
	u.Path = "/rooms/" + code + "/ws"
	conn, resp, err := websocket.Dial(ctx, u.String(), &websocket.DialOptions{HTTPClient: b.ws})
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close() // nothing to read: the upgrade has taken over the connection
	}
	if err != nil {
		res.err = fmt.Errorf("connect: %w", err)
		return res
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(1 << 20) // views of 50 players are a few kilobytes; the default 32 KiB could cut one off
	openedAt := time.Now()
	defer func() { res.online = time.Since(openedAt) }()
	if b.owner {
		b.startBy = openedAt.Add(b.cfg.ramp + 15*time.Second)
	}

	messages := make(chan incoming, 16)
	readErr := make(chan error, 1)
	go func() {
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				readErr <- err
				close(messages)
				return
			}
			messages <- incoming{at: time.Now(), data: data}
		}
	}()

	ready := make(chan step, 1) // steps planned outside this goroutine, such as "loaded" after the images
	var (
		plan    []step
		waiting []sent
		last    *view
	)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	schedule := func(steps []step) {
		plan = append(plan, steps...)
		slices.SortStableFunc(plan, func(a, b step) int { return a.at.Compare(b.at) })
		if len(plan) > 0 {
			timer.Reset(time.Until(plan[0].at))
		}
	}

	for {
		select {
		case m, ok := <-messages:
			if !ok {
				res.err = ended(ctx, <-readErr)
				res.missed += len(waiting)
				return res
			}
			res.bytes += int64(len(m.data))
			res.messages++
			v, err := parse(m.data, b.cfg.game)
			if err != nil {
				res.err = err
				return res
			}
			last = v
			waiting = slices.DeleteFunc(waiting, func(s sent) bool {
				if s.expect(v) {
					res.latency = append(res.latency, m.at.Sub(s.at))
					return true
				}
				return false
			})
			schedule(b.react(ctx, v, time.Now(), res, ready))

		case s := <-ready:
			schedule([]step{s})

		case now := <-timer.C:
			for len(plan) > 0 && !plan[0].at.After(now) {
				s := plan[0]
				plan = plan[1:]
				if s.msg == nil {
					if last != nil {
						schedule(b.react(ctx, last, now, res, ready))
					}
					continue
				}
				if err := wsjson.Write(ctx, conn, s.msg); err != nil {
					res.err = ended(ctx, err)
					return res
				}
				if s.expect != nil {
					waiting = append(waiting, sent{at: time.Now(), expect: s.expect})
				}
			}
			if len(plan) > 0 {
				timer.Reset(time.Until(plan[0].at))
			}

		case <-ctx.Done():
			res.err = ctx.Err()
			res.missed += len(waiting)
			return res
		}
	}
}

// ended turns the error that ended a connection into the bot's result: nil when the room closed normally.
func ended(ctx context.Context, err error) error {
	if websocket.CloseStatus(err) == statusRoomClosed {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if code := websocket.CloseStatus(err); code != -1 {
		return fmt.Errorf("disconnected with close code %d: %w", code, err)
	}
	return fmt.Errorf("disconnected: %w", err)
}

func parse(data []byte, game string) (*view, error) {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &head); err != nil || head.Type != "view" {
		return nil, fmt.Errorf("unexpected message: %.100s", data)
	}
	var v view
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("parse view: %w", err)
	}
	if len(v.Game) == 0 || string(v.Game) == "null" || v.Setup.Game != game {
		v.Game = nil
		return &v, nil
	}
	var err error
	switch game {
	case "quiz":
		err = json.Unmarshal(v.Game, &v.quiz)
	case "flagmemory":
		err = json.Unmarshal(v.Game, &v.flag)
	}
	if err != nil {
		return nil, fmt.Errorf("parse %s view: %w", game, err)
	}
	return &v, nil
}

// react decides what to do about a view, like a player looking at the screen.
func (b *bot) react(ctx context.Context, v *view, now time.Time, res *result, ready chan<- step) []step {
	if b.owner {
		if s := b.lead(v, now); s != nil {
			return []step{*s}
		}
	}
	if v.Game == nil {
		return nil
	}
	remaining := time.Duration(v.RemainingMs) * time.Millisecond
	switch b.cfg.game {
	case "quiz":
		return b.quiz(v.quiz, now, remaining)
	case "flagmemory":
		return b.flagMemory(ctx, v.flag, now, remaining, res, ready)
	}
	return nil
}

// lead is what only the owner does: select the game, start once everyone is online and close the room after
// the match.
func (b *bot) lead(v *view, now time.Time) *step {
	switch {
	case !b.started && v.Setup.Game != b.cfg.game:
		if b.setupSent {
			return nil
		}
		b.setupSent = true
		return &step{at: now, msg: map[string]any{"type": "setup", "game": b.cfg.game}}
	case !b.started && v.CanStart:
		online := 0
		for _, m := range v.Members {
			if m.Online {
				online++
			}
		}
		if online < b.cfg.players && now.Before(b.startBy) {
			return &step{at: b.startBy} // look again then, in case a bot never arrives
		}
		b.started = true
		return &step{at: now, msg: map[string]any{"type": "start"}}
	case b.started && v.Finished && !b.closing:
		b.closing = true
		return &step{at: now.Add(3 * time.Second), msg: map[string]any{"type": "close"}} // everyone sees the result first
	}
	return nil
}

// quiz answers each question once, at a random moment, with a random option.
func (b *bot) quiz(q quizView, now time.Time, remaining time.Duration) []step {
	if q.Phase != "answer" || q.Spectator || q.YourChoice != nil || b.answered == q.Number {
		return nil
	}
	b.answered = q.Number
	number := q.Number
	return []step{{
		at:     now.Add(b.thinkWithin(remaining, 0)),
		msg:    map[string]any{"type": "answer", "choice": rand.IntN(4)},
		expect: func(v *view) bool { return v.quiz.Number == number && v.quiz.YourChoice != nil },
	}}
}

// tap is the time between two taps on the flag tiles, and submitAfter between the last one and submitting.
const (
	tapMin, tapMax       = 400 * time.Millisecond, 1200 * time.Millisecond
	submitMin, submitMax = 500 * time.Millisecond, 1500 * time.Millisecond
)

// flagMemory loads each round's images, remembers the flags shown and picks five tiles one tap at a time.
func (b *bot) flagMemory(ctx context.Context, f flagView, now time.Time, remaining time.Duration, res *result, ready chan<- step) []step {
	switch {
	case f.Phase == "prepare" && f.Preload != nil && b.loaded != f.Round:
		b.loaded = f.Round
		todo := slices.DeleteFunc(slices.Clone(f.Preload), func(code string) bool { return b.images[code] })
		for _, code := range todo {
			b.images[code] = true // only this goroutine reads the cache; a failed image counts as loaded, as on the page
		}
		go func() {
			began := time.Now()
			b.loadImages(ctx, todo)
			res.addPreload(time.Since(began))
			select {
			case ready <- step{at: time.Now(), msg: map[string]any{"type": "loaded"}}:
			case <-ctx.Done():
			}
		}()

	case f.Phase == "memorise" && f.Memorise != nil:
		b.memorised = f.Memorise

	case f.Phase == "pick" && !f.Spectator && !f.Submitted && b.picked != f.Round:
		b.picked = f.Round
		choice := choose(f.Tiles, b.memorised, 0.7)
		taps := time.Duration(len(choice))*tapMax + submitMax
		at := now.Add(b.thinkWithin(remaining, taps))
		round := f.Round
		var steps []step
		for i := range choice {
			if i > 0 {
				at = at.Add(between(tapMin, tapMax))
			}
			picked := slices.Clone(choice[:i+1]) // each tap sends the whole selection, as the page does
			steps = append(steps, step{at: at, msg: map[string]any{"type": "select", "flags": picked}, expect: func(v *view) bool {
				return v.flag.Round == round && len(v.flag.Selection) >= len(picked) && slices.Equal(v.flag.Selection[:len(picked)], picked)
			}})
		}
		steps = append(steps, step{at: at.Add(between(submitMin, submitMax)), msg: map[string]any{"type": "submit"}, expect: func(v *view) bool {
			return v.flag.Round == round && v.flag.Submitted
		}})
		return steps
	}
	return nil
}

// loadImages fetches flag images with at most six at a time, as a browser does per server.
func (b *bot) loadImages(ctx context.Context, codes []string) {
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for _, code := range codes {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.cfg.base+"/flags/"+code+".svg", nil)
			if err != nil {
				return
			}
			resp, err := b.http.Do(req)
			if err != nil {
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		})
	}
	wg.Wait()
}

var resultMu sync.Mutex // guards preload, which image loads append to from their own goroutines

func (r *result) addPreload(d time.Duration) {
	resultMu.Lock()
	defer resultMu.Unlock()
	r.preload = append(r.preload, d)
}

// choose picks five tiles: each memorised flag among the tiles is remembered with probability recall, and
// random tiles make up the rest.
func choose(tiles, memorised []string, recall float64) []string {
	var picked []string
	for _, code := range memorised {
		if len(picked) < 5 && slices.Contains(tiles, code) && rand.Float64() < recall {
			picked = append(picked, code)
		}
	}
	for _, i := range rand.Perm(len(tiles)) {
		if len(picked) == 5 {
			break
		}
		if !slices.Contains(picked, tiles[i]) {
			picked = append(picked, tiles[i])
		}
	}
	rand.Shuffle(len(picked), func(i, j int) { picked[i], picked[j] = picked[j], picked[i] })
	return picked
}

// thinkWithin is how long the bot waits before acting: one second up to cfg.think, but early enough that
// what follows, taking after, still fits before the deadline with a second to spare.
func (b *bot) thinkWithin(remaining, after time.Duration) time.Duration {
	think := between(time.Second, b.cfg.think)
	return max(0, min(think, remaining-after-time.Second))
}

func between(lo, hi time.Duration) time.Duration {
	if hi <= lo {
		return lo
	}
	return lo + rand.N(hi-lo)
}
