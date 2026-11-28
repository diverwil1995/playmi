package room

import "time"

// View is everything one member sees. It is a full view, not a delta, so the latest one alone restores the
// screen after a reconnect. realtime encodes it; the tags name the fields on the wire.
type View struct {
	Room        string   `json:"room"`
	You         string   `json:"you"`   // the viewer's member ID
	Owner       string   `json:"owner"` // the owner's member ID
	Members     []Member `json:"members"`
	MinPlayers  int      `json:"minPlayers"`
	CanStart    bool     `json:"canStart"`    // true only for the owner, when a match may start
	RemainingMs int64    `json:"remainingMs"` // until the game's next deadline; 0 if none
	Game        any      `json:"game"`        // the game's own view; null before the first match
}

// Member is one entry of the member list.
type Member struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Online bool   `json:"online"`
}

// viewFor builds one member's view. The game's part comes from a state that never changes, so the view can
// be handed to the write loop's goroutine as is.
func (st *state) viewFor(viewer *member, now time.Time) View {
	v := View{
		Room:       st.code,
		You:        viewer.id,
		MinPlayers: st.game.MinPlayers(),
		CanStart:   viewer == st.owner && st.canStart(),
		Members:    make([]Member, 0, len(st.members)),
	}
	if st.owner != nil {
		v.Owner = st.owner.id
	}
	for _, m := range st.members {
		v.Members = append(v.Members, Member{ID: m.id, Name: m.name, Avatar: m.avatar, Online: m.session != nil})
	}
	if st.match != nil {
		v.Game = st.match.View(viewer.id)
		// Remaining time rather than a clock time, because every phone's clock is a little off.
		if d, ok := st.match.Deadline(); ok {
			v.RemainingMs = max(0, d.Sub(now).Milliseconds())
		}
	}
	return v
}
