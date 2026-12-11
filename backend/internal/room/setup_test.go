package room

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/diverwil1995/playmi/internal/game"
)

// Two games, so selecting one is visible: the second needs only one player and a different ID.
func newSetupState(t *testing.T) *state {
	t.Helper()
	games := fakeCatalog(t, fakeGame{}, fakeGame{id: "solo", min: 1, max: 2})
	return newState("1234", games, Config{MaxMembers: 50, OwnerGrace: grace})
}

func setup(st *state, s *Session, id, settings string) bool {
	msg := Message{Type: "setup", Game: id}
	if settings != "" {
		msg.Settings = []byte(settings)
	}
	return st.apply(messageReq{session: s, msg: msg}, time.Now())
}

func viewOf(st *state, s *Session) View {
	return st.viewFor(st.byToken[s.token], time.Now())
}

func TestNewRoomSelectsFirstGameWithDefaults(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))

	v := viewOf(st, alice)
	if len(v.Games) != 2 || v.Games[0] != "fake" || v.Games[1] != "solo" {
		t.Fatalf("games %v, want [fake solo]", v.Games)
	}
	if v.Setup.Game != "fake" || v.Setup.Settings != (fakeSettings{Rounds: 1}) || v.MinPlayers != 2 || v.MaxPlayers != 50 {
		t.Fatalf("setup %+v, players %d to %d; want fake with defaults, 2 to 50", v.Setup, v.MinPlayers, v.MaxPlayers)
	}
}

func TestOwnerSelectsGameAndSettings(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	bob := connect(t, st, join(t, st, "bob"))

	if !setup(st, alice, "solo", `{"type":"setup","rounds":3}`) {
		t.Fatal("the owner's setup was refused")
	}
	v := viewOf(st, bob)
	if v.Setup.Game != "solo" || v.Setup.Settings != (fakeSettings{Rounds: 3}) || v.MinPlayers != 1 || v.MaxPlayers != 2 {
		t.Fatalf("bob sees setup %+v, players %d to %d; want solo with 3 rounds, 1 to 2", v.Setup, v.MinPlayers, v.MaxPlayers)
	}

	if !message(st, alice, "start") {
		t.Fatal("start was refused")
	}
	view, _ := st.match.View("").(fakeView)
	if view.Game != "solo" || view.Settings != (fakeSettings{Rounds: 3}) {
		t.Fatalf("match is %q with %+v, want solo with 3 rounds", view.Game, view.Settings)
	}
}

func TestStartNeedsAtMostMaxPlayersOnline(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	carol := connect(t, st, join(t, st, "carol"))
	setup(st, alice, "solo", "")

	if viewOf(st, alice).CanStart || message(st, alice, "start") || st.match != nil {
		t.Fatal("started with three online; solo allows two")
	}
	goOffline(st, carol, time.Now())
	if !viewOf(st, alice).CanStart || !message(st, alice, "start") {
		t.Fatal("start was refused with two online")
	}
}

func TestStartReceivesLastFinishedMatchOfSameGame(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	matchNumber := func() int {
		t.Helper()
		v, ok := st.match.View("").(fakeView)
		if !ok {
			t.Fatal("not a fake match")
		}
		return v.N
	}
	play := func(id string) int {
		t.Helper()
		if !setup(st, alice, id, "") || !message(st, alice, "start") {
			t.Fatalf("could not start %s", id)
		}
		n := matchNumber()
		message(st, alice, "finish")
		message(st, alice, "lobby")
		return n
	}

	if n := play("fake"); n != 1 {
		t.Fatalf("first fake match is number %d, want 1", n)
	}
	if n := play("solo"); n != 1 {
		t.Fatalf("solo received fake's match: number %d, want 1", n)
	}
	if n := play("fake"); n != 2 {
		t.Fatalf("second fake match is number %d, want 2: the match in between was another game", n)
	}
	// Starting again straight from the final ranking, without the lobby, hands over the match on screen.
	message(st, alice, "start")
	message(st, alice, "finish")
	message(st, alice, "start")
	if n := matchNumber(); n != 4 {
		t.Fatalf("match started from the final ranking is number %d, want 4", n)
	}
}

func TestSetupWithoutSettingsRestoresDefaults(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	setup(st, alice, "fake", `{"rounds":5}`)

	if !setup(st, alice, "fake", "") {
		t.Fatal("setup was refused")
	}
	if got := viewOf(st, alice).Setup.Settings; got != (fakeSettings{Rounds: 1}) {
		t.Fatalf("settings %+v, want the defaults", got)
	}
}

func TestSetupRefused(t *testing.T) {
	tests := []struct {
		name     string
		byBob    bool
		game     string
		settings string
	}{
		{name: "not the owner", byBob: true, game: "solo"},
		{name: "unknown game", game: "chess"},
		{name: "settings the game rejects", game: "solo", settings: `{"rounds":0}`},
		{name: "settings that are not JSON", game: "solo", settings: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := newSetupState(t)
			alice := connect(t, st, join(t, st, "alice"))
			bob := connect(t, st, join(t, st, "bob"))
			setup(st, alice, "fake", `{"rounds":2}`)

			by := alice
			if tt.byBob {
				by = bob
			}
			if setup(st, by, tt.game, tt.settings) {
				t.Fatal("setup was accepted")
			}
			want := Setup{Game: "fake", Settings: fakeSettings{Rounds: 2}}
			if got := viewOf(st, alice).Setup; got != want {
				t.Fatalf("setup %+v, want it unchanged at %+v", got, want)
			}
		})
	}
}

// A match on screen is always of the selected game, so the setup cannot change until everyone is back in the
// lobby, even once the match is over.
func TestNoSetupWhileAMatchIsOnScreen(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	message(st, alice, "start")

	if setup(st, alice, "solo", "") {
		t.Fatal("setup accepted during a match")
	}
	message(st, alice, "finish")
	if !viewOf(st, alice).Finished {
		t.Fatal("view does not say the match is finished")
	}
	if setup(st, alice, "solo", "") {
		t.Fatal("setup accepted while the final screen is up")
	}
	message(st, alice, "lobby")
	if !setup(st, alice, "solo", "") {
		t.Fatal("setup refused in the lobby")
	}
}

func TestFinishedOnlyWhenTheMatchIsOver(t *testing.T) {
	st := newSetupState(t)
	alice := connect(t, st, join(t, st, "alice"))
	connect(t, st, join(t, st, "bob"))
	if viewOf(st, alice).Finished {
		t.Fatal("finished in the lobby")
	}
	message(st, alice, "start")
	if viewOf(st, alice).Finished {
		t.Fatal("finished while the match runs")
	}
}

func TestCatalogRejectsWiringMistakes(t *testing.T) {
	tests := []struct {
		name  string
		games []game.Game
	}{
		{name: "no games"},
		{name: "two games with one ID", games: []game.Game{fakeGame{}, fakeGame{}}},
		{name: "defaults the game rejects", games: []game.Game{noDefaults{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := newCatalog(tt.games); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

// noDefaults is a game whose Configure always fails, which a real game must never do for nil.
type noDefaults struct{ fakeGame }

func (noDefaults) Configure(json.RawMessage) (game.Settings, error) {
	return fakeGame{}.Configure(json.RawMessage(`{"rounds":0}`))
}
