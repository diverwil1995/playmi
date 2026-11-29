package room

import (
	"errors"
	"log/slog"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// Config holds the tunable numbers of every room.
type Config struct {
	MaxMembers  int           // players and spectators together
	IdleTimeout time.Duration // close the room after nobody has been online this long
	FlushEvery  time.Duration // push views at most this often; 0 pushes on every change
	OwnerGrace  time.Duration // how long the owner may be offline before the role is handed over
}

// DefaultConfig is what production uses.
var DefaultConfig = Config{
	MaxMembers:  50,
	IdleTimeout: 10 * time.Minute,
	FlushEvery:  100 * time.Millisecond,
	OwnerGrace:  60 * time.Second,
}

var (
	// ErrClosed means the room has shut down; the code may already belong to a new room.
	ErrClosed = errors.New("room closed")
	// ErrFull means the room already has the maximum number of members.
	ErrFull = errors.New("room full")
	// ErrBadName means a nickname is empty, longer than maxNameLen characters or not printable.
	ErrBadName = errors.New("bad name")
	// ErrNameTaken means another member of the room already uses the nickname.
	ErrNameTaken = errors.New("name taken")
	// ErrBadAvatar means the avatar is not 1 to maxAvatarLen lowercase letters, digits or hyphens.
	ErrBadAvatar = errors.New("bad avatar")
	// ErrUnknownToken means the token does not belong to any member of the room.
	ErrUnknownToken = errors.New("unknown token")
)

// Room is a handle to one room. Every method only sends an event to the room goroutine, so a Room may be
// used from any goroutine.
type Room struct {
	code  string
	inbox chan any
	done  chan struct{} // closed when the room goroutine has stopped
}

// Code is the room code players type or scan.
func (rm *Room) Code() string { return rm.code }

// Join adds a member and returns the secret token that identifies them from now on. avatar names one of the
// page's avatar pictures; the room only checks its form, so adding pictures needs no change here.
func (rm *Room) Join(name, avatar string) (string, error) {
	reply := make(chan joinReply, 1)
	if !rm.send(joinReq{name: name, avatar: avatar, reply: reply}) {
		return "", ErrClosed
	}
	r := <-reply
	return r.token, r.err
}

// Connect makes the member with token online and returns their session. A second Connect with the same
// token ends the first session with EndReplaced.
func (rm *Room) Connect(token string) (*Session, error) {
	s := &Session{
		room:  rm,
		token: token,
		views: make(chan View, 1),
		ended: make(chan struct{}),
	}
	reply := make(chan bool, 1)
	if !rm.send(connectReq{session: s, reply: reply}) {
		return nil, ErrClosed
	}
	if !<-reply {
		return nil, ErrUnknownToken
	}
	return s, nil
}

// send delivers ev to the room goroutine. It returns false if the room has closed, so callers never wait
// forever on a room that is gone.
func (rm *Room) send(ev any) bool {
	select {
	case rm.inbox <- ev:
		return true
	case <-rm.done:
		return false
	}
}

// Session is one connection of one member.
type Session struct {
	room   *Room
	token  string
	views  chan View     // capacity 1: only the latest view matters
	ended  chan struct{} // closed by the room when the session is over for a reason other than Close
	reason EndReason     // written by the room goroutine before it closes ended
}

// EndReason says why the room ended a session, so the page can tell the player.
type EndReason int

// Reasons the room ends a session.
const (
	EndReplaced   EndReason = iota + 1 // the same member connected elsewhere
	EndLeft                            // the member left the room
	EndRemoved                         // the owner removed the member
	EndRoomClosed                      // the owner closed the room
)

// Views delivers the member's latest full view. A view that was not read in time is dropped for a newer one.
func (s *Session) Views() <-chan View { return s.views }

// Ended is closed when the room ends the session; Reason then says why, and the connection should close.
func (s *Session) Ended() <-chan struct{} { return s.ended }

// Reason is why the session ended. Read it only after Ended is closed.
func (s *Session) Reason() EndReason { return s.reason }

func (s *Session) end(reason EndReason) {
	s.reason = reason
	close(s.ended)
}

// Message is one message from a phone. Payload is the whole message as received; the game decodes it.
// The other fields are for room actions: Player is the member an action is about, such as the one to remove,
// and Game and Settings are what the owner selects in the lobby, Settings still encoded for the game.
type Message struct {
	Type     string
	Player   string
	Game     string
	Settings []byte
	Payload  []byte
}

// Send delivers a message from this member. It returns ErrClosed if the room has shut down.
func (s *Session) Send(m Message) error {
	if !s.room.send(messageReq{session: s, msg: m}) {
		return ErrClosed
	}
	return nil
}

// Close reports that the connection has ended. The member goes offline unless a newer session replaced
// this one.
func (s *Session) Close() {
	s.room.send(closeReq{session: s})
}

// Events the handle sends to the room goroutine.

type joinReq struct {
	name   string
	avatar string
	reply  chan joinReply
}

type joinReply struct {
	token string
	err   error
}

type connectReq struct {
	session *Session
	reply   chan bool // false if the token is unknown
}

type closeReq struct{ session *Session }

type messageReq struct {
	session *Session
	msg     Message
}

// run is the room goroutine. It is the only code that touches the state, and the only place that reads the
// clock or makes randomness for the game.
func (rm *Room) run(st *state, cfg Config, onClose func()) {
	// The idle countdown runs from creation until the first member comes online, and again whenever the
	// last one goes offline. Other wake-ups, such as a game deadline, do not restart it.
	idle := time.NewTimer(cfg.IdleTimeout)
	defer idle.Stop()

	deadline := time.NewTimer(0) // the game's next deadline; one timer is enough
	deadline.Stop()
	defer deadline.Stop()

	// Coalescing: a change only marks the room dirty and, if it is the first since the last push, arms the
	// flush timer. However many events arrive before it fires, everyone gets one view.
	flush := time.NewTimer(0)
	flush.Stop()
	defer flush.Stop()
	dirty := false

	handover := time.NewTimer(0) // when an offline owner's grace period ends (decision 12)
	handover.Stop()
	defer handover.Stop()

	for {
		wasOnline := st.onlineCount()
		changed := false
		select {
		case ev := <-rm.inbox:
			changed = st.apply(ev, time.Now())
		case now := <-deadline.C:
			changed = st.applyToMatch(game.TimeUp{}, now)
		case now := <-handover.C:
			changed = st.checkOwner(now)
		case now := <-flush.C:
			st.pushViews(now)
			dirty = false
		case <-idle.C:
			st.closed = true
		}
		if st.closed {
			st.endSessions(EndRoomClosed)
			onClose()      // first: nobody new can find this room
			close(rm.done) // then: anyone holding it learns it is gone
			slog.Info("room closed", "code", rm.code)
			return
		}

		now := time.Now()
		switch {
		case !changed:
		case cfg.FlushEvery <= 0:
			st.pushViews(now)
		case !dirty:
			dirty = true
			flush.Reset(cfg.FlushEvery)
		}

		switch online := st.onlineCount(); {
		case wasOnline > 0 && online == 0:
			idle.Reset(cfg.IdleTimeout)
		case wasOnline == 0 && online > 0:
			idle.Stop()
		}

		if d, ok := st.matchDeadline(); ok {
			deadline.Reset(d.Sub(now))
		} else {
			deadline.Stop()
		}

		if d, ok := st.handoverDeadline(); ok {
			handover.Reset(d.Sub(now))
		} else {
			handover.Stop()
		}
	}
}
