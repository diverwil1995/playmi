package room

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// These tests call state.apply directly, with no goroutines. Because only the room goroutine changes the
// state, every race between connections ends up as some order of events in the inbox; each test writes a
// dangerous order down instead of hoping a real run produces it.

func newTestState(t *testing.T) *state {
	t.Helper()
	return newState("1234", fakeCatalog(t, fakeGame{}), Config{MaxMembers: 50, OwnerGrace: grace})
}

const grace = time.Minute

func join(t *testing.T, st *state, name string) string {
	t.Helper()
	reply := make(chan joinReply, 1)
	st.apply(joinReq{name: name, avatar: "shape-1", reply: reply}, time.Now())
	r := <-reply
	if r.err != nil {
		t.Fatalf("join %q: %v", name, r.err)
	}
	return r.token
}

func connect(t *testing.T, st *state, token string) *Session {
	t.Helper()
	return connectAt(t, st, token, time.Now())
}

func connectAt(t *testing.T, st *state, token string, now time.Time) *Session {
	t.Helper()
	s := &Session{token: token, views: make(chan View, 1), ended: make(chan struct{})}
	reply := make(chan bool, 1)
	st.apply(connectReq{session: s, reply: reply}, now)
	if !<-reply {
		t.Fatalf("connect: unknown token")
	}
	return s
}

func message(st *state, s *Session, typ string) bool {
	return st.apply(messageReq{session: s, msg: Message{Type: typ}}, time.Now())
}

func matchEvents(t *testing.T, st *state) []game.Event {
	t.Helper()
	if st.match == nil {
		t.Fatal("no match has started")
	}
	view, ok := st.match.View("").(fakeView)
	if !ok {
		t.Fatal("not a fake match")
	}
	return view.Events
}

// startedState has alice (the owner) and bob online and a match running.
func startedState(t *testing.T) (st *state, alice, bob *Session, bobToken string) {
	t.Helper()
	st = newTestState(t)
	alice = connect(t, st, join(t, st, "alice"))
	bobToken = join(t, st, "bob")
	bob = connect(t, st, bobToken)
	if !message(st, alice, "start") {
		t.Fatal("alice could not start")
	}
	return st, alice, bob, bobToken
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestJoinChecksNames(t *testing.T) {
	tests := []struct {
		name string
		want error
	}{
		{"alice", nil},
		{"  bob  ", nil},
		{strings.Repeat(string(rune(0x738b)), maxNameLen), nil}, // 12 Chinese characters fit although they are 36 bytes
		{"", ErrBadName},
		{"   ", ErrBadName},
		{strings.Repeat("a", maxNameLen+1), ErrBadName},
		{"a\nb", ErrBadName},
		{"\xff", ErrBadName},
		{"ALICE", ErrNameTaken},
		{"bob", ErrNameTaken}, // the earlier "  bob  " was trimmed
	}
	st := newTestState(t)
	for _, tt := range tests {
		reply := make(chan joinReply, 1)
		st.apply(joinReq{name: tt.name, avatar: "shape-1", reply: reply}, time.Now())
		if err := (<-reply).err; !errors.Is(err, tt.want) {
			t.Errorf("join %q: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestJoinStopsAtMaxMembers(t *testing.T) {
	st := newState("1234", fakeCatalog(t, fakeGame{}), Config{MaxMembers: 2})
	join(t, st, "a")
	join(t, st, "b")
	reply := make(chan joinReply, 1)
	st.apply(joinReq{name: "c", avatar: "shape-1", reply: reply}, time.Now())
	if err := (<-reply).err; !errors.Is(err, ErrFull) {
		t.Fatalf("err = %v, want ErrFull", err)
	}
}

func TestFirstMemberIsOwner(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	bob := connect(t, st, join(t, st, "bob"))

	if v := st.viewFor(st.byToken[bob.token], time.Now()); v.Owner != "p1" || v.CanStart {
		t.Fatalf("bob sees owner %q, canStart %v; want p1 and false", v.Owner, v.CanStart)
	}
	if v := st.viewFor(st.byToken[alice.token], time.Now()); !v.CanStart {
		t.Fatal("alice is the owner and two players are online, so she should be able to start")
	}
	if message(st, bob, "start") || st.match != nil {
		t.Fatal("bob is not the owner but started the match")
	}
}

func TestStartNeedsMinPlayersOnline(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	join(t, st, "bob") // joined but never connected
	if message(st, alice, "start") || st.match != nil {
		t.Fatal("started with one player online; the game needs two")
	}
}

func TestRosterIsWhoIsOnlineAtStart(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	join(t, st, "carol") // offline at the start
	message(st, alice, "start")
	dave := connect(t, st, join(t, st, "dave")) // joins mid-match

	view, ok := st.match.View("").(fakeView)
	if !ok {
		t.Fatal("not a fake match")
	}
	var ids []string
	for _, p := range view.Roster {
		ids = append(ids, p.ID)
	}
	if !slices.Equal(ids, []string{"p1", "p2"}) {
		t.Fatalf("roster = %v, want [p1 p2]", ids)
	}
	// dave watches as a spectator: he gets the game's view for his own ID (decision 10).
	daveView, ok := st.viewFor(st.byToken[dave.token], time.Now()).Game.(fakeView)
	if !ok || daveView.Viewer != "p4" {
		t.Fatalf("dave's game view is %+v, want one for p4", daveView)
	}
}

func TestNoSecondStartWhileRunning(t *testing.T) {
	st, alice, _, _ := startedState(t)
	if message(st, alice, "start") {
		t.Fatal("a second start was accepted while the match runs")
	}
	message(st, alice, "finish")
	if !message(st, alice, "start") || len(matchEvents(t, st)) != 0 {
		t.Fatal("a new match should start once the last one has finished")
	}
}

// Tab A connects, tab B replaces it, and only then does tab A report that it closed. That late report must
// not take the member offline.
func TestStaleCloseAfterReplace(t *testing.T) {
	st, _, bobA, bobToken := startedState(t)
	bobB := connect(t, st, bobToken)
	if !isClosed(bobA.ended) || bobA.reason != EndReplaced {
		t.Fatal("tab A should have been told it was replaced")
	}

	st.apply(closeReq{session: bobA}, time.Now())

	if st.byToken[bobToken].session != bobB {
		t.Fatal("a stale close from tab A took tab B offline")
	}
	if events := matchEvents(t, st); len(events) != 0 {
		t.Fatalf("the game heard %v; replacing a tab is not a presence change", events)
	}
}

// A replaced tab may still have messages in flight. They must not act for the member.
func TestReplacedSessionCannotAct(t *testing.T) {
	st, _, bobA, bobToken := startedState(t)
	connect(t, st, bobToken)

	message(st, bobA, "answer")

	if events := matchEvents(t, st); len(events) != 0 {
		t.Fatalf("the game heard %v from a replaced tab", events)
	}
}

func TestPresenceReachesTheGame(t *testing.T) {
	st, _, bobA, bobToken := startedState(t)
	st.apply(closeReq{session: bobA}, time.Now())
	connect(t, st, bobToken)

	want := []game.Event{game.Presence{Player: "p2", Online: false}, game.Presence{Player: "p2", Online: true}}
	if got := matchEvents(t, st); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestMessagesReachTheGameAsActions(t *testing.T) {
	st, _, bob, _ := startedState(t)
	st.apply(messageReq{session: bob, msg: Message{Type: "answer", Payload: []byte(`{"choice":2}`)}}, time.Now())

	events := matchEvents(t, st)
	if len(events) != 1 {
		t.Fatalf("events = %v, want one action", events)
	}
	a, ok := events[0].(game.Action)
	if !ok || a.Player != "p2" || a.Type != "answer" || string(a.Payload) != `{"choice":2}` {
		t.Fatalf("event = %#v, want bob's answer with its payload", events[0])
	}
}
