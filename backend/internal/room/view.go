package room

import "time"

// View is everything one member sees. It is a full view, not a delta, so the latest one alone restores the
// screen after a reconnect. realtime encodes it; the tags name the fields on the wire.
type View struct {
	Room        string   `json:"room"`
	You         string   `json:"you"`   // the viewer's member ID
	Owner       string   `json:"owner"` // the owner's member ID
	Members     []Member `json:"members"`
	Games       []string `json:"games"`       // IDs of the games the owner may select, in lobby order
	Setup       Setup    `json:"setup"`       // the selected game and its settings; a match is of this game
	MinPlayers  int      `json:"minPlayers"`  // of the selected game
	MaxPlayers  int      `json:"maxPlayers"`  // of the selected game
	CanStart    bool     `json:"canStart"`    // true only for the owner, when a match may start
	Finished    bool     `json:"finished"`    // a match is on screen and over, so it may start again
	RemainingMs int64    `json:"remainingMs"` // until the game's next deadline; 0 if none
	Game        any      `json:"game"`        // the match's own view; null in the lobby
}

// Setup is what the owner selected in the lobby. Everyone sees it, so players know what comes next.
type Setup struct {
	Game     string `json:"game"`
	Settings any    `json:"settings"` // the game's own settings, from its Configure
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
		Games:      st.games.ids,
		Setup:      Setup{Game: st.game.ID(), Settings: st.settings},
		MinPlayers: st.game.MinPlayers(),
		MaxPlayers: st.game.MaxPlayers(),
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
		v.Finished = st.match.Finished()
		// Remaining time rather than a clock time, because every phone's clock is a little off.
		if d, ok := st.match.Deadline(); ok {
			v.RemainingMs = max(0, d.Sub(now).Milliseconds())
		}
	}
	return v
}
