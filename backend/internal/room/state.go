package room

import (
	"crypto/rand"
	mathrand "math/rand/v2"
	"slices"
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

// maxAvatarLen is the longest avatar name; avatars are names like "duck", not pictures.
const maxAvatarLen = 32

// member is a player or spectator. Members stay in the room after going offline, so they can return; only
// leaving or being removed takes them out.
type member struct {
	id      string // public; the token is the secret
	token   string
	name    string
	avatar  string
	session *Session // nil while offline
}

// state is the room's data, touched only by the room goroutine.
type state struct {
	code       string
	games      catalog
	game       game.Game     // the game the owner selected; a match, if any, is of this game
	settings   game.Settings // the selected game's settings, from its Configure
	maxMembers int
	members    []*member // join order: the member list is stable and the earliest joiner is first
	byToken    map[string]*member
	nextID     int
	ownerGrace time.Duration
	owner      *member               // nil until the first member joins
	ownerAway  time.Time             // when the owner went offline; zero while the owner is online
	match      game.State            // nil until the first start, and again after the owner returns to the lobby
	finished   map[string]game.State // by game ID: the last finished match, which Start receives
	closed     bool                  // the owner closed the room; the room goroutine stops after this event
}

func newState(code string, games catalog, cfg Config) *state {
	return &state{
		code: code, games: games, game: games.games[0], settings: games.defaults[0],
		maxMembers: cfg.MaxMembers, ownerGrace: cfg.OwnerGrace, byToken: map[string]*member{},
		finished: map[string]game.State{},
	}
}

// apply handles one event and reports whether anyone's view may have changed.
func (st *state) apply(ev any, now time.Time) bool {
	switch ev := ev.(type) {
	case joinReq:
		token, err := st.join(ev.name, ev.avatar, now)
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
			m.session.end(EndReplaced) // same member, second tab: the newest wins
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
		switch ev.msg.Type {
		case "start":
			return st.start(m, now)
		case "leave":
			st.remove(m, EndLeft, now)
			return true
		case "kick":
			target := st.byID(ev.msg.Player)
			if m != st.owner || target == nil || target == m {
				return false
			}
			st.remove(target, EndRemoved, now)
			return true
		case "close":
			if m != st.owner {
				return false
			}
			st.closed = true
			return true
		case "lobby":
			if m != st.owner || st.match == nil || !st.match.Finished() {
				return false
			}
			st.shelveMatch()
			return true
		case "setup":
			return st.setup(m, ev.msg.Game, ev.msg.Settings)
		}
		return st.applyToMatch(game.Action{Player: m.id, Type: ev.msg.Type, Payload: ev.msg.Payload}, now)
	}
	return false
}

// remove takes a member out of the room: their token stops working and their nickname is free again. In a
// match they count as offline from now on, and the game keeps what they scored. An owner who leaves hands the
// role over at once instead of after the grace period, because they are not coming back.
func (st *state) remove(m *member, reason EndReason, now time.Time) {
	if m.session != nil {
		m.session.end(reason)
		m.session = nil
		st.applyToMatch(game.Presence{Player: m.id, Online: false}, now)
	}
	delete(st.byToken, m.token)
	st.members = slices.DeleteFunc(st.members, func(x *member) bool { return x == m })
	if m != st.owner {
		return
	}
	st.owner, st.ownerAway = nil, time.Time{}
	if len(st.members) == 0 {
		return // the next member to join becomes the owner
	}
	// Nobody may be online right now: the earliest member holds the role with the grace period already over,
	// so whoever comes back first takes it (decision 12).
	st.owner, st.ownerAway = st.members[0], now.Add(-st.ownerGrace)
	st.checkOwner(now)
}

// endSessions ends every online member's session, for example when the room closes.
func (st *state) endSessions(reason EndReason) {
	for _, m := range st.members {
		if m.session != nil {
			m.session.end(reason)
			m.session = nil
		}
	}
}

func (st *state) byID(id string) *member {
	for _, m := range st.members {
		if m.id == id {
			return m
		}
	}
	return nil
}

func (st *state) join(rawName, avatar string, now time.Time) (string, error) {
	name, err := cleanName(rawName)
	if err != nil {
		return "", err
	}
	if !validAvatar(avatar) {
		return "", ErrBadAvatar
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
	token := rand.Text()
	m := &member{id: "p" + strconv.Itoa(st.nextID), token: token, name: name, avatar: avatar}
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

// validAvatar accepts names like "bearded-dragon": 1 to maxAvatarLen lowercase letters, digits and hyphens.
func validAvatar(avatar string) bool {
	if avatar == "" || len(avatar) > maxAvatarLen {
		return false
	}
	for _, r := range avatar {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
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
	st.shelveMatch()
	st.match = st.game.Start(roster, now, mathrand.Uint64(), st.settings, st.finished[st.game.ID()])
	return true
}

// shelveMatch takes the finished match off the screen and keeps it for the next match of its game. A match
// is always of the selected game, because setup is refused while one is on screen.
func (st *state) shelveMatch() {
	if st.match != nil {
		st.finished[st.game.ID()] = st.match
		st.match = nil
	}
}

// setup selects a game and its settings. Only the owner may, and only in the lobby, so a match on screen is
// always of the selected game. Settings the game rejects change nothing, like any other malformed message;
// no settings means the game's defaults.
func (st *state) setup(by *member, id string, raw []byte) bool {
	i := st.games.find(id)
	if by != st.owner || st.match != nil || i < 0 {
		return false
	}
	settings := st.games.defaults[i]
	if raw != nil {
		var err error
		if settings, err = st.games.games[i].Configure(raw); err != nil {
			return false
		}
	}
	st.game, st.settings = st.games.games[i], settings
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
	n := st.onlineCount()
	return !running && n >= st.game.MinPlayers() && n <= st.game.MaxPlayers()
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
