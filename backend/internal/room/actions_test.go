package room

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// Avatars, leaving, removing, closing and returning to the lobby.

func send(st *state, s *Session, msg Message) bool {
	return st.apply(messageReq{session: s, msg: msg}, time.Now())
}

func wantEnded(t *testing.T, s *Session, reason EndReason) {
	t.Helper()
	if !isClosed(s.ended) || s.reason != reason {
		t.Fatalf("session ended = %v with reason %v, want reason %v", isClosed(s.ended), s.reason, reason)
	}
}

func memberNames(st *state) []string {
	var names []string
	for _, m := range st.members {
		names = append(names, m.name)
	}
	return names
}

func TestJoinChecksAvatar(t *testing.T) {
	st := newTestState(t)
	for avatar, want := range map[string]error{
		"leopard-gecko":                      nil,
		"":                                   ErrBadAvatar,
		"Shape-1":                            ErrBadAvatar,
		"shape 1":                            ErrBadAvatar,
		"../avatar":                          ErrBadAvatar,
		"a234567890123456789012345678901234": ErrBadAvatar,
	} {
		reply := make(chan joinReply, 1)
		st.apply(joinReq{name: fmt.Sprintf("player %d", len(st.members)+len(avatar)), avatar: avatar, reply: reply}, time.Now())
		if err := (<-reply).err; !errors.Is(err, want) {
			t.Errorf("avatar %q: err = %v, want %v", avatar, err, want)
		}
	}
	if v := st.viewFor(st.members[0], time.Now()); v.Members[0].Avatar != "leopard-gecko" {
		t.Fatalf("members = %+v, want the avatar in the view", v.Members)
	}
}

func TestLeaveFreesTheNameAndToken(t *testing.T) {
	st := newTestState(t)
	connect(t, st, join(t, st, "alice"))
	bobToken := join(t, st, "bob")
	bob := connect(t, st, bobToken)

	if !send(st, bob, Message{Type: "leave"}) {
		t.Fatal("leaving changed nothing")
	}
	wantEnded(t, bob, EndLeft)
	if got := memberNames(st); !slices.Equal(got, []string{"alice"}) {
		t.Fatalf("members = %v, want [alice]", got)
	}
	reply := make(chan bool, 1)
	st.apply(connectReq{session: &Session{token: bobToken, views: make(chan View, 1), ended: make(chan struct{})}, reply: reply}, time.Now())
	if <-reply {
		t.Fatal("the token still works after leaving")
	}
	join(t, st, "bob") // the nickname is free again
}

func TestLeavingDuringAMatchIsOfflineForTheGame(t *testing.T) {
	st, _, bob, _ := startedState(t)
	send(st, bob, Message{Type: "leave"})
	want := []game.Event{game.Presence{Player: "p2", Online: false}}
	if got := matchEvents(t, st); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestOwnerLeavingHandsOverAtOnce(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	send(st, alice, Message{Type: "leave"})
	wantOwner(t, st, "bob")
}

// With nobody else online, the role goes to whoever comes back first (decision 12), not to the earliest.
func TestOwnerLeavingWithNobodyOnlineGoesToTheFirstReturner(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	join(t, st, "bob")
	carolToken := join(t, st, "carol")
	send(st, alice, Message{Type: "leave"})
	if _, ok := st.handoverDeadline(); ok {
		t.Fatal("a handover timer is set with nobody online")
	}
	connect(t, st, carolToken)
	wantOwner(t, st, "carol")
}

func TestNextJoinerOwnsAnEmptiedRoom(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	send(st, alice, Message{Type: "leave"})
	wantOwner(t, st, "")
	connect(t, st, join(t, st, "dave"))
	wantOwner(t, st, "dave")
}

func TestOnlyTheOwnerRemovesOthers(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	bob := connect(t, st, join(t, st, "bob"))
	carol := connect(t, st, join(t, st, "carol"))

	for _, attempt := range []struct {
		by     *Session
		target string
	}{{bob, "p3"}, {alice, "p1"}, {alice, "p9"}, {alice, ""}} {
		if send(st, attempt.by, Message{Type: "kick", Player: attempt.target}) {
			t.Errorf("kick of %q by %s was accepted", attempt.target, st.byToken[attempt.by.token].name)
		}
	}
	if got := memberNames(st); len(got) != 3 {
		t.Fatalf("members = %v after refused kicks", got)
	}
	send(st, alice, Message{Type: "kick", Player: "p3"})
	wantEnded(t, carol, EndRemoved)
	if got := memberNames(st); !slices.Equal(got, []string{"alice", "bob"}) {
		t.Fatalf("members = %v, want carol removed", got)
	}
}

func TestOnlyTheOwnerClosesTheRoom(t *testing.T) {
	st := newTestState(t)
	alice := connect(t, st, join(t, st, "alice"))
	bob := connect(t, st, join(t, st, "bob"))
	if send(st, bob, Message{Type: "close"}); st.closed {
		t.Fatal("bob closed the room")
	}
	if send(st, alice, Message{Type: "close"}); !st.closed {
		t.Fatal("the owner could not close the room")
	}
}

func TestLobbyOnlyAfterTheMatchAndOnlyByTheOwner(t *testing.T) {
	st, alice, bob, _ := startedState(t)
	if send(st, alice, Message{Type: "lobby"}) || st.match == nil {
		t.Fatal("returned to the lobby during a match")
	}
	send(st, alice, Message{Type: "finish"})
	if send(st, bob, Message{Type: "lobby"}) || st.match == nil {
		t.Fatal("bob returned everyone to the lobby")
	}
	if !send(st, alice, Message{Type: "lobby"}) || st.match != nil {
		t.Fatal("the owner could not return to the lobby")
	}
}

// Closing runs in the room goroutine: every phone is told and the code stops working.
func TestClosingEndsEverySessionAndTheRoom(t *testing.T) {
	rg, rm := newTestRegistry(t, fakeGame{})
	alice := joinAndConnect(t, rm, "alice")
	bob := joinAndConnect(t, rm, "bob")
	if err := alice.Send(Message{Type: "close"}); err != nil {
		t.Fatal(err)
	}
	waitClosed(t, rm, time.Second)
	for _, s := range []*Session{alice, bob} {
		select {
		case <-s.Ended():
			if s.Reason() != EndRoomClosed {
				t.Fatalf("reason = %v, want EndRoomClosed", s.Reason())
			}
		default:
			t.Fatal("a session was not ended")
		}
	}
	if _, ok := rg.Get(rm.Code()); ok {
		t.Fatal("a closed room can still be found")
	}
}
