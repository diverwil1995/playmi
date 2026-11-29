package room

import (
	"errors"
	"testing"
	"time"
)

// These tests run the real room goroutine with short timers.

const idleForTest = 50 * time.Millisecond

func newTestRegistry(t *testing.T, g fakeGame) (*Registry, *Room) {
	t.Helper()
	rg, err := NewRegistry(Config{MaxMembers: 50, IdleTimeout: idleForTest}, g)
	if err != nil {
		t.Fatal(err)
	}
	rm, err := rg.Create()
	if err != nil {
		t.Fatal(err)
	}
	return rg, rm
}

func waitClosed(t *testing.T, rm *Room, within time.Duration) {
	t.Helper()
	select {
	case <-rm.done:
	case <-time.After(within):
		t.Fatalf("room still open after %v", within)
	}
}

func joinAndConnect(t *testing.T, rm *Room, name string) *Session {
	t.Helper()
	token, err := rm.Join(name, "shape-1")
	if err != nil {
		t.Fatal(err)
	}
	s, err := rm.Connect(token)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestViewsReachTheSession(t *testing.T) {
	_, rm := newTestRegistry(t, fakeGame{})
	s := joinAndConnect(t, rm, "alice")
	select {
	case v := <-s.Views():
		if v.Room != rm.Code() || v.You != "p1" || len(v.Members) != 1 || !v.Members[0].Online {
			t.Fatalf("view = %+v, want alice online in room %s", v, rm.Code())
		}
	case <-time.After(time.Second):
		t.Fatal("no view after connecting")
	}
}

func TestUnknownTokenCannotConnect(t *testing.T) {
	_, rm := newTestRegistry(t, fakeGame{})
	if _, err := rm.Connect("forged"); !errors.Is(err, ErrUnknownToken) {
		t.Fatalf("err = %v, want ErrUnknownToken", err)
	}
}

func TestEmptyRoomCloses(t *testing.T) {
	rg, rm := newTestRegistry(t, fakeGame{})
	waitClosed(t, rm, time.Second)
	if _, ok := rg.Get(rm.Code()); ok {
		t.Fatal("a closed room can still be found by its code")
	}
	if _, err := rm.Join("late", "shape-1"); !errors.Is(err, ErrClosed) {
		t.Fatalf("join after close: err = %v, want ErrClosed", err)
	}
}

func TestOnlineMemberKeepsRoomOpen(t *testing.T) {
	_, rm := newTestRegistry(t, fakeGame{})
	s := joinAndConnect(t, rm, "alice")

	time.Sleep(3 * idleForTest)
	select {
	case <-rm.done:
		t.Fatal("the room closed while alice was online")
	default:
	}

	s.Close()
	waitClosed(t, rm, time.Second)
}

// A match keeps waking the room with deadlines after everyone has left. Those wake-ups are not player
// activity, so they must not keep restarting the idle countdown.
func TestDeadlinesDoNotKeepEmptyRoomOpen(t *testing.T) {
	_, rm := newTestRegistry(t, fakeGame{tick: idleForTest / 5})
	alice := joinAndConnect(t, rm, "alice")
	bob := joinAndConnect(t, rm, "bob")
	if err := alice.Send(Message{Type: "start"}); err != nil {
		t.Fatal(err)
	}
	alice.Close()
	bob.Close()
	waitClosed(t, rm, 10*idleForTest)
}

// The room goroutine must wake itself up when the grace period ends; no event arrives to trigger it.
func TestHandoverTimerFires(t *testing.T) {
	rg, err := NewRegistry(Config{MaxMembers: 50, IdleTimeout: time.Minute, OwnerGrace: idleForTest}, fakeGame{})
	if err != nil {
		t.Fatal(err)
	}
	rm, err := rg.Create()
	if err != nil {
		t.Fatal(err)
	}
	alice := joinAndConnect(t, rm, "alice")
	bob := joinAndConnect(t, rm, "bob")
	alice.Close()

	timeout := time.After(time.Second)
	for {
		select {
		case v := <-bob.Views():
			if v.Owner == "p2" {
				return
			}
		case <-timeout:
			t.Fatal("bob never became the owner")
		}
	}
}
