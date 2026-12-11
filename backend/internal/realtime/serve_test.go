package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/diverwil1995/playmi/internal/game"
	"github.com/diverwil1995/playmi/internal/room"
)

// These tests run a real HTTP server and real WebSocket clients against real rooms.

// testGame starts with one player and shows every viewer the types of the actions it received, so tests can
// see which messages reached the room. Its settings are whatever the owner sent, unchecked.
type testGame struct{}

func (testGame) ID() string                                           { return "test" }
func (testGame) MinPlayers() int                                      { return 1 }
func (testGame) MaxPlayers() int                                      { return 50 }
func (testGame) Configure(raw json.RawMessage) (game.Settings, error) { return raw, nil }

func (testGame) Start([]game.Player, time.Time, uint64, game.Settings, game.State) game.State {
	return testState{Actions: []string{}}
}

type testState struct{ Actions []string }

func (s testState) Apply(ev game.Event, _ time.Time) game.State {
	if a, ok := ev.(game.Action); ok {
		s.Actions = append(slices.Clip(s.Actions), a.Type)
	}
	return s
}

func (s testState) View(string) any           { return s }
func (testState) Deadline() (time.Time, bool) { return time.Time{}, false }
func (testState) Finished() bool              { return false }

var slowPings = Config{PingEvery: time.Minute, PingTimeout: time.Minute}

// newTestServer serves rooms at /rooms/{code}/ws. The token comes from the query string here; reading it
// from the cookie is httpapi's job.
func newTestServer(t *testing.T, cfg Config) (*httptest.Server, *room.Room) {
	t.Helper()
	rg, err := room.NewRegistry(room.Config{MaxMembers: 50, IdleTimeout: time.Minute, OwnerGrace: time.Minute}, testGame{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /rooms/{code}/ws", func(w http.ResponseWriter, r *http.Request) {
		var rm *room.Room
		if found, ok := rg.Get(r.PathValue("code")); ok {
			rm = found
		}
		Serve(w, r, rm, r.URL.Query().Get("token"), cfg)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	rm, err := rg.Create()
	if err != nil {
		t.Fatal(err)
	}
	return srv, rm
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func join(t *testing.T, rm *room.Room, name string) string {
	t.Helper()
	token, err := rm.Join(name, "shape-1")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func dial(t *testing.T, ctx context.Context, srv *httptest.Server, code, token string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/rooms/" + code + "/ws?token=" + token
	conn, res, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil { // nil after a successful upgrade, set when the server refused it
		_ = res.Body.Close()
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

// clientView is a view as the page decodes it.
type clientView struct {
	Type    string        `json:"type"`
	You     string        `json:"you"`
	Owner   string        `json:"owner"`
	Members []room.Member `json:"members"`
	Setup   struct {
		Game     string          `json:"game"`
		Settings json.RawMessage `json:"settings"`
	} `json:"setup"`
	Game *testState `json:"game"`
}

// waitFor reads views until one satisfies ok.
func waitFor(t *testing.T, ctx context.Context, conn *websocket.Conn, ok func(clientView) bool) clientView {
	t.Helper()
	for {
		var v clientView
		if err := wsjson.Read(ctx, conn, &v); err != nil {
			t.Fatalf("no matching view: %v", err)
		}
		if ok(v) {
			return v
		}
	}
}

// closeCode reads until the server closes the connection and returns the close code.
func closeCode(t *testing.T, ctx context.Context, conn *websocket.Conn) websocket.StatusCode {
	t.Helper()
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			return websocket.CloseStatus(err)
		}
	}
}

func send(t *testing.T, ctx context.Context, conn *websocket.Conn, typ websocket.MessageType, msg string) {
	t.Helper()
	if err := conn.Write(ctx, typ, []byte(msg)); err != nil {
		t.Fatal(err)
	}
}

func playing(v clientView) bool { return v.Game != nil }

// startMatch has the owner start a match and waits until it runs.
func startMatch(t *testing.T, ctx context.Context, conn *websocket.Conn) {
	t.Helper()
	waitFor(t, ctx, conn, func(clientView) bool { return true })
	send(t, ctx, conn, websocket.MessageText, `{"type":"start"}`)
	waitFor(t, ctx, conn, playing)
}

func online(name string, want bool) func(clientView) bool {
	return func(v clientView) bool {
		for _, m := range v.Members {
			if m.Name == name {
				return m.Online == want
			}
		}
		return false
	}
}

func TestViewArrivesAsJSON(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	conn := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))

	v := waitFor(t, ctx, conn, func(clientView) bool { return true })
	if v.Type != "view" || v.You != "p1" || v.Owner != "p1" || len(v.Members) != 1 || !v.Members[0].Online {
		t.Fatalf("view = %+v, want alice online as owner", v)
	}
}

func TestMessagesReachTheRoom(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	conn := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	waitFor(t, ctx, conn, online("alice", true))

	send(t, ctx, conn, websocket.MessageText, `{"type":"start"}`)
	waitFor(t, ctx, conn, playing)
}

// The room cannot decode JSON, so realtime reads the lobby fields out for it.
func TestSetupReachesTheRoom(t *testing.T) {
	ctx := testContext(t)
	srv, rm := newTestServer(t, slowPings)
	conn := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))

	send(t, ctx, conn, websocket.MessageText, `{"type":"setup","game":"test","settings":{"rounds":3}}`)
	waitFor(t, ctx, conn, func(v clientView) bool {
		return v.Setup.Game == "test" && string(v.Setup.Settings) == `{"rounds":3}`
	})
}

// Malformed messages are dropped and the connection keeps working. Messages on one connection reach the
// room in order, so once "valid" has arrived, everything sent before it has been handled.
func TestMalformedMessagesAreIgnored(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	conn := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	startMatch(t, ctx, conn)

	send(t, ctx, conn, websocket.MessageText, `not json`)
	send(t, ctx, conn, websocket.MessageText, `{}`)
	send(t, ctx, conn, websocket.MessageBinary, `{"type":"binary"}`)
	send(t, ctx, conn, websocket.MessageText, `{"type":"valid"}`)
	v := waitFor(t, ctx, conn, func(v clientView) bool { return playing(v) && len(v.Game.Actions) > 0 })
	if !slices.Equal(v.Game.Actions, []string{"valid"}) {
		t.Fatalf("the game received %v, want only [valid]", v.Game.Actions)
	}
}

func TestOversizedMessageEndsConnection(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	conn := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	waitFor(t, ctx, conn, online("alice", true))

	send(t, ctx, conn, websocket.MessageText, `{"type":"x","pad":"`+strings.Repeat("a", maxMessageBytes)+`"}`)
	if got := closeCode(t, ctx, conn); got != websocket.StatusMessageTooBig {
		t.Fatalf("close code = %v, want %v", got, websocket.StatusMessageTooBig)
	}
}

func TestUnknownTokenGets4001(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	if got := closeCode(t, ctx, dial(t, ctx, srv, rm.Code(), "forged")); got != StatusUnknownPlayer {
		t.Fatalf("close code = %v, want %v", got, StatusUnknownPlayer)
	}
}

func TestUnknownRoomGets4004(t *testing.T) {
	srv, _ := newTestServer(t, slowPings)
	ctx := testContext(t)
	if got := closeCode(t, ctx, dial(t, ctx, srv, "0000", "any")); got != StatusRoomNotFound {
		t.Fatalf("close code = %v, want %v", got, StatusRoomNotFound)
	}
}

func TestReplacedTabGets4000(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	token := join(t, rm, "alice")
	first := dial(t, ctx, srv, rm.Code(), token)
	waitFor(t, ctx, first, online("alice", true))

	second := dial(t, ctx, srv, rm.Code(), token)
	if got := closeCode(t, ctx, first); got != StatusReplaced {
		t.Fatalf("close code = %v, want %v", got, StatusReplaced)
	}
	waitFor(t, ctx, second, online("alice", true))
}

func TestClosedTabGoesOffline(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	alice := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	bob := dial(t, ctx, srv, rm.Code(), join(t, rm, "bob"))
	waitFor(t, ctx, alice, online("bob", true))

	if err := bob.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctx, alice, online("bob", false))
}

// A locked phone keeps its connection open but stops answering. bob never reads, so his client never
// answers a ping; the heartbeat must notice and take him offline.
func TestUnansweredPingTakesMemberOffline(t *testing.T) {
	srv, rm := newTestServer(t, Config{PingEvery: 20 * time.Millisecond, PingTimeout: 20 * time.Millisecond})
	ctx := testContext(t)
	alice := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	dial(t, ctx, srv, rm.Code(), join(t, rm, "bob"))

	waitFor(t, ctx, alice, online("bob", true))
	waitFor(t, ctx, alice, online("bob", false))
}

// Each way the room ends a session reaches the page as its own close code.
func TestEndedSessionsGetTheirCloseCode(t *testing.T) {
	srv, rm := newTestServer(t, slowPings)
	ctx := testContext(t)
	alice := dial(t, ctx, srv, rm.Code(), join(t, rm, "alice"))
	bob := dial(t, ctx, srv, rm.Code(), join(t, rm, "bob"))
	carol := dial(t, ctx, srv, rm.Code(), join(t, rm, "carol"))
	waitFor(t, ctx, alice, online("carol", true))

	send(t, ctx, bob, websocket.MessageText, `{"type":"leave"}`)
	if got := closeCode(t, ctx, bob); got != StatusLeft {
		t.Fatalf("leaving: close code %v, want %v", got, StatusLeft)
	}
	send(t, ctx, alice, websocket.MessageText, `{"type":"kick","player":"p3"}`)
	if got := closeCode(t, ctx, carol); got != StatusRemoved {
		t.Fatalf("removed: close code %v, want %v", got, StatusRemoved)
	}
	send(t, ctx, alice, websocket.MessageText, `{"type":"close"}`)
	if got := closeCode(t, ctx, alice); got != StatusRoomClosed {
		t.Fatalf("closed: close code %v, want %v", got, StatusRoomClosed)
	}
}
