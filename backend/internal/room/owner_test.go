package room

import (
	"testing"
	"time"
)

// Owner handover (decision 12). Every test passes explicit times, so a minute of grace takes no real time.

// ownerState has alice (the owner), bob and carol online at t0. bob joined before carol.
func ownerState(t *testing.T, t0 time.Time) (st *state, alice, bob, carol *Session) {
	t.Helper()
	st = newTestState(t)
	alice = connectAt(t, st, join(t, st, "alice"), t0)
	bob = connectAt(t, st, join(t, st, "bob"), t0)
	carol = connectAt(t, st, join(t, st, "carol"), t0)
	return st, alice, bob, carol
}

func goOffline(st *state, s *Session, now time.Time) {
	st.apply(closeReq{session: s}, now)
}

func ownerName(st *state) string {
	if st.owner == nil {
		return ""
	}
	return st.owner.name
}

func wantOwner(t *testing.T, st *state, want string) {
	t.Helper()
	if got := ownerName(st); got != want {
		t.Fatalf("owner = %q, want %q", got, want)
	}
}

func TestOwnerBackWithinGraceKeepsRole(t *testing.T) {
	t0 := time.Now()
	st, alice, _, _ := ownerState(t, t0)
	goOffline(st, alice, t0)
	connectAt(t, st, alice.token, t0.Add(grace-time.Second))
	st.checkOwner(t0.Add(2 * grace))
	wantOwner(t, st, "alice")
}

func TestNoHandoverBeforeGraceEnds(t *testing.T) {
	t0 := time.Now()
	st, alice, _, _ := ownerState(t, t0)
	goOffline(st, alice, t0)
	if st.checkOwner(t0.Add(grace - time.Millisecond)) {
		t.Fatal("handed over before the grace period ended")
	}
	if d, ok := st.handoverDeadline(); !ok || !d.Equal(t0.Add(grace)) {
		t.Fatalf("handover deadline = %v, %v; want %v", d, ok, t0.Add(grace))
	}
	wantOwner(t, st, "alice")
}

func TestHandoverGoesToEarliestOnlineMember(t *testing.T) {
	t0 := time.Now()
	st, alice, bob, _ := ownerState(t, t0)
	goOffline(st, bob, t0) // bob joined before carol, but is offline
	goOffline(st, alice, t0)
	if !st.checkOwner(t0.Add(grace)) {
		t.Fatal("no handover after the grace period")
	}
	wantOwner(t, st, "carol")
}

func TestNewOwnerKeepsRoleWhenOldOwnerReturns(t *testing.T) {
	t0 := time.Now()
	st, alice, _, _ := ownerState(t, t0)
	goOffline(st, alice, t0)
	st.checkOwner(t0.Add(grace))
	connectAt(t, st, alice.token, t0.Add(grace+time.Second))
	wantOwner(t, st, "bob")
	if _, ok := st.handoverDeadline(); ok {
		t.Fatal("the new owner is online, so no handover should be pending")
	}
}

// The countdown runs during a match too, and a spectator may take over.
func TestHandoverDuringMatchMayPickSpectator(t *testing.T) {
	t0 := time.Now()
	st := newTestState(t)
	alice := connectAt(t, st, join(t, st, "alice"), t0)
	bob := connectAt(t, st, join(t, st, "bob"), t0)
	message(st, alice, "start")
	connectAt(t, st, join(t, st, "dave"), t0) // spectator
	goOffline(st, bob, t0)
	goOffline(st, alice, t0)

	st.checkOwner(t0.Add(grace))
	wantOwner(t, st, "dave")
	if st.match == nil || st.match.Finished() {
		t.Fatal("the handover must not end the match")
	}
}

// The countdown starts when the owner leaves, not when someone else comes online.
func TestCountdownStartsWhenOwnerLeaves(t *testing.T) {
	t0 := time.Now()
	st := newTestState(t)
	alice := connectAt(t, st, join(t, st, "alice"), t0)
	bobToken := join(t, st, "bob")
	goOffline(st, alice, t0)
	if _, ok := st.handoverDeadline(); ok {
		t.Fatal("nobody is online, so there must be no handover timer")
	}

	connectAt(t, st, bobToken, t0.Add(grace/2))
	wantOwner(t, st, "alice")
	if d, ok := st.handoverDeadline(); !ok || !d.Equal(t0.Add(grace)) {
		t.Fatalf("handover deadline = %v, %v; want %v", d, ok, t0.Add(grace))
	}
}

// With nobody online when the grace period ends, the first member to come back takes the role.
func TestFirstReturnerTakesOverdueRole(t *testing.T) {
	t0 := time.Now()
	st, alice, bob, carol := ownerState(t, t0)
	goOffline(st, bob, t0)
	goOffline(st, carol, t0)
	goOffline(st, alice, t0)

	connectAt(t, st, carol.token, t0.Add(2*grace))
	wantOwner(t, st, "carol")
}

// If the owner is the first to come back, the role simply stays.
func TestOwnerReturningFirstKeepsOverdueRole(t *testing.T) {
	t0 := time.Now()
	st, alice, bob, carol := ownerState(t, t0)
	goOffline(st, bob, t0)
	goOffline(st, carol, t0)
	goOffline(st, alice, t0)

	connectAt(t, st, alice.token, t0.Add(2*grace))
	connectAt(t, st, bob.token, t0.Add(2*grace))
	wantOwner(t, st, "alice")
}

// The creator joins over HTTP before the WebSocket connects; a slow first connect counts as offline.
func TestOwnerWhoNeverConnectedIsOffline(t *testing.T) {
	t0 := time.Now()
	st := newTestState(t)
	reply := make(chan joinReply, 1)
	st.apply(joinReq{name: "alice", avatar: "shape-1", reply: reply}, t0)
	<-reply
	connectAt(t, st, join(t, st, "bob"), t0.Add(grace))
	wantOwner(t, st, "bob")
}

// bob took over from alice, and alice, who joined earlier, is back online. When bob drops and returns within
// the grace period, his old countdown must not hand the role to alice later.
func TestLaterOwnerBackWithinGraceKeepsRole(t *testing.T) {
	t0 := time.Now()
	st, alice, bob, _ := ownerState(t, t0)
	goOffline(st, alice, t0)
	st.checkOwner(t0.Add(grace))
	connectAt(t, st, alice.token, t0.Add(grace))

	t1 := t0.Add(2 * grace)
	goOffline(st, bob, t1)
	connectAt(t, st, bob.token, t1.Add(grace/2))
	st.checkOwner(t1.Add(2 * grace))
	wantOwner(t, st, "bob")
}
