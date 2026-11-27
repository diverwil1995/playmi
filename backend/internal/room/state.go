package room

import (
	"crypto/rand"
	mathrand "math/rand/v2"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/diverwil1995/playmi/internal/game"
)

// maxNameLen is the longest nickname in characters, not bytes, so a Chinese name gets the same length as
// an English one.
const maxNameLen = 12

// member is a player or spectator. Members stay in the room after going offline, so they can return.
type member struct {
	id      string // public; the token is the secret
	name    string
	session *Session // nil while offline
}

// state is the room's data, touched only by the room goroutine.
type state struct {
	code       string
	game       game.Game
	maxMembers int
	members    []*member // join order: the member list is stable and the earliest joiner is first
	byToken    map[string]*member
	nextID     int
	ownerGrace time.Duration
	owner      *member    // nil until the first member joins
	ownerAway  time.Time  // when the owner went offline; zero while the owner is online
	match      game.State // nil until the first start
}

func newState(code string, g game.Game, cfg Config) *state {
	return &state{
		code: code, game: g, maxMembers: cfg.MaxMembers, ownerGrace: cfg.OwnerGrace,
		byToken: map[string]*member{},
	}
}

// apply handles one event and reports whether anyone's view may have changed.
func (st *state) apply(ev any, now time.Time) bool {
	switch ev := ev.(type) {
	case joinReq:
		token, err := st.join(ev.name, now)
		ev.reply <- joinReply{token: token, err: err}
		return err == nil // the member list changed for everyone online

	case connectReq:
		m, ok := st.byToken[ev.session.token]
		ev.reply <- ok
		if !ok {
			return false
		}
		wasOnline := m.session != nil
		if wasOnline {
			close(m.session.replaced) // same member, second tab: the newest wins
		}
		m.session = ev.session
		if !wasOnline {
			st.applyToMatch(game.Presence{Player: m.id, Online: true}, now)
		}
		if m == st.owner {
			st.ownerAway = time.Time{}
		}
		st.checkOwner(now) // with nobody else online, an overdue handover goes to whoever comes back first
		return true

	case closeReq:
		m := st.byToken[ev.session.token]
		if m == nil || m.session != ev.session {
			return false // stale: a newer session already replaced this one
		}
		m.session = nil
		st.applyToMatch(game.Presence{Player: m.id, Online: false}, now)
		if m == st.owner {
			st.ownerAway = now // the countdown starts now, even during a match
		}
		return true

	case messageReq:
		m := st.byToken[ev.session.token]
		if m == nil || m.session != ev.session {
			return false // a replaced tab must not act for the member
		}
		if ev.msg.Type == "start" {
			return st.start(m, now)
		}
		return st.applyToMatch(game.Action{Player: m.id, Type: ev.msg.Type, Payload: ev.msg.Payload}, now)
	}
	return false
}

func (st *state) join(rawName string, now time.Time) (string, error) {
	name, err := cleanName(rawName)
	if err != nil {
		return "", err
	}
	if len(st.members) >= st.maxMembers {
		return "", ErrFull
	}
	for _, m := range st.members {
		if strings.EqualFold(m.name, name) {
			return "", ErrNameTaken
		}
	}
	st.nextID++
	m := &member{id: "p" + strconv.Itoa(st.nextID), name: name}
	token := rand.Text()
	st.members = append(st.members, m)
	st.byToken[token] = m
	if st.owner == nil {
		st.owner = m
		st.ownerAway = now // joined, but not online until the first connect
	}
	return token, nil
}

// handoverDeadline is when an offline owner's grace period ends. There is none while nobody is online,
// because nobody could take over; whoever comes back first then gets the role in checkOwner.
func (st *state) handoverDeadline() (time.Time, bool) {
	if st.ownerAway.IsZero() || st.onlineCount() == 0 {
		return time.Time{}, false
	}
	return st.ownerAway.Add(st.ownerGrace), true
}

// checkOwner hands the owner role to the earliest-joined member who is online, spectators included, once
// the owner has been offline for the grace period (decision 12). The new owner keeps the role when the old
// one returns. It reports whether the owner changed.
func (st *state) checkOwner(now time.Time) bool {
	if st.ownerAway.IsZero() || now.Sub(st.ownerAway) < st.ownerGrace {
		return false
	}
	for _, m := range st.members {
		if m.session != nil {
			st.owner = m
			st.ownerAway = time.Time{}
			return true
		}
	}
	return false
}

// cleanName trims the nickname and checks it: 1 to maxNameLen printable characters.
func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) {
		return "", ErrBadName
	}
	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLen {
		return "", ErrBadName
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return "", ErrBadName
		}
	}
	return name, nil
}

// start begins a match with every member who is online; anyone who joins later is a spectator until the
// next match (decision 10). Only the owner may start.
func (st *state) start(by *member, now time.Time) bool {
	if by != st.owner || !st.canStart() {
		return false
	}
	var roster []game.Player
	for _, m := range st.members {
		if m.session != nil {
			roster = append(roster, game.Player{ID: m.id, Name: m.name})
		}
	}
	st.match = st.game.Start(roster, now, mathrand.Uint64())
	return true
}

func (st *state) applyToMatch(ev game.Event, now time.Time) bool {
	if st.match == nil {
		return false
	}
	st.match = st.match.Apply(ev, now)
	return true
}

func (st *state) canStart() bool {
	running := st.match != nil && !st.match.Finished()
	return !running && st.onlineCount() >= st.game.MinPlayers()
}

func (st *state) matchDeadline() (time.Time, bool) {
	if st.match == nil {
		return time.Time{}, false
	}
	return st.match.Deadline()
}

func (st *state) onlineCount() int {
	n := 0
	for _, m := range st.members {
		if m.session != nil {
			n++
		}
	}
	return n
}

// pushViews gives every online member their own full view.
func (st *state) pushViews(now time.Time) {
	for _, m := range st.members {
		if m.session != nil {
			sendLatest(m.session.views, st.viewFor(m, now))
		}
	}
}

// sendLatest replaces any unread view with v. It never blocks, because the room goroutine is the only
// sender and it always frees the single slot first.
func sendLatest(views chan View, v View) {
	select {
	case <-views:
	default:
	}
	views <- v
}
