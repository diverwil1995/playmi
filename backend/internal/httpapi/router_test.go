package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/diverwil1995/playmi/internal/game"
	"github.com/diverwil1995/playmi/internal/realtime"
	"github.com/diverwil1995/playmi/internal/room"
)

// testGame is the smallest game a room can host.
type testGame struct{}

func (testGame) ID() string                                                       { return "test" }
func (testGame) MinPlayers() int                                                  { return 1 }
func (testGame) MaxPlayers() int                                                  { return 50 }
func (testGame) Configure(json.RawMessage) (game.Settings, error)                 { return nil, nil }
func (testGame) Start([]game.Player, time.Time, uint64, game.Settings) game.State { return nil }

func newTestRegistry(t *testing.T, cfg room.Config) *room.Registry {
	t.Helper()
	rg, err := room.NewRegistry(cfg, testGame{})
	if err != nil {
		t.Fatal(err)
	}
	return rg
}

var testRoomConfig = room.Config{MaxMembers: 50, IdleTimeout: time.Minute, OwnerGrace: time.Minute}

func newTestServer(t *testing.T, roomCfg room.Config, cfg Config) *httptest.Server {
	t.Helper()
	cfg.Realtime = realtime.Config{PingEvery: time.Minute, PingTimeout: time.Minute}
	srv := httptest.NewServer(NewRouter(newTestRegistry(t, roomCfg), cfg))
	t.Cleanup(srv.Close)
	return srv
}

// response is what a test needs from an HTTP response, read in full.
type response struct {
	status  int
	cookies []*http.Cookie
	body    []byte
}

func do(t *testing.T, client *http.Client, method, url, body string) response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(res.Body)
	if closeErr := res.Body.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
	return response{status: res.StatusCode, cookies: res.Cookies(), body: data}
}

func createRoom(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	res := do(t, srv.Client(), http.MethodPost, srv.URL+"/rooms", "")
	if res.status != http.StatusCreated {
		t.Fatalf("create: status %d", res.status)
	}
	var body Room
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	return body.Code
}

func joinBody(name string) string {
	return joinBodyWith(name, "shape-1")
}

func joinBodyWith(name, avatar string) string {
	b, err := json.Marshal(JoinRequest{Name: name, Avatar: avatar})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// errorCode returns the code in an error response.
func errorCode(t *testing.T, res response) ErrorError {
	t.Helper()
	var body Error
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatalf("error body: %v", err)
	}
	return body.Error
}

func TestLivez(t *testing.T) {
	srv := newTestServer(t, testRoomConfig, Config{})
	for method, want := range map[string]int{
		http.MethodGet:  http.StatusOK,
		http.MethodPost: http.StatusMethodNotAllowed,
	} {
		if got := do(t, srv.Client(), method, srv.URL+"/livez", "").status; got != want {
			t.Errorf("%s /livez = %d, want %d", method, got, want)
		}
	}
}

func TestCreateReturnsFourDigitCode(t *testing.T) {
	srv := newTestServer(t, testRoomConfig, Config{})
	if code := createRoom(t, srv); !regexp.MustCompile(`^[0-9]{4}$`).MatchString(code) {
		t.Fatalf("code = %q, want four digits", code)
	}
}

func TestJoinSetsRoomScopedCookie(t *testing.T) {
	for _, secure := range []bool{true, false} {
		srv := newTestServer(t, testRoomConfig, Config{SecureCookies: secure})
		code := createRoom(t, srv)
		res := do(t, srv.Client(), http.MethodPost, srv.URL+"/rooms/"+code+"/players", joinBody("alice"))
		if res.status != http.StatusNoContent {
			t.Fatalf("join: status %d", res.status)
		}
		cookies := res.cookies
		if len(cookies) != 1 {
			t.Fatalf("cookies = %v, want one", cookies)
		}
		c := cookies[0]
		if c.Name != tokenCookie || c.Value == "" || c.Path != "/rooms/"+code+"/" || !c.HttpOnly ||
			c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 || c.Secure != secure {
			t.Fatalf("cookie = %+v, want an HttpOnly Lax token for this room with Secure=%v", c, secure)
		}
	}
}

func TestJoinErrors(t *testing.T) {
	srv := newTestServer(t, room.Config{MaxMembers: 2, IdleTimeout: time.Minute, OwnerGrace: time.Minute}, Config{})
	code := createRoom(t, srv)
	players := srv.URL + "/rooms/" + code + "/players"
	do(t, srv.Client(), http.MethodPost, players, joinBody("alice"))

	tests := []struct {
		name   string
		url    string
		body   string
		status int
		code   ErrorError
	}{
		{"not json", players, `{`, http.StatusBadRequest, BadRequest},
		{"too large", players, joinBody(strings.Repeat("a", maxJoinBytes)), http.StatusBadRequest, BadRequest},
		{"empty name", players, joinBody(" "), http.StatusBadRequest, BadName},
		{"no avatar", players, `{"name":"dave"}`, http.StatusBadRequest, BadAvatar},
		{"bad avatar", players, joinBodyWith("dave", "../x"), http.StatusBadRequest, BadAvatar},
		{"taken name", players, joinBody("ALICE"), http.StatusConflict, NameTaken},
		{"unknown room", srv.URL + "/rooms/0000/players", joinBody("bob"), http.StatusNotFound, RoomNotFound},
		{"fills the room", players, joinBody("bob"), http.StatusNoContent, ""},
		{"full room", players, joinBody("carol"), http.StatusConflict, RoomFull},
	}
	for _, tt := range tests {
		res := do(t, srv.Client(), http.MethodPost, tt.url, tt.body)
		if res.status != tt.status {
			t.Errorf("%s: status %d, want %d", tt.name, res.status, tt.status)
			continue
		}
		if tt.code != "" {
			if got := errorCode(t, res); got != tt.code {
				t.Errorf("%s: error %q, want %q", tt.name, got, tt.code)
			}
		}
	}
}

// The whole path a phone takes: create, join, then connect with the cookie the browser keeps.
func TestJoinThenConnectWithCookie(t *testing.T) {
	srv := newTestServer(t, testRoomConfig, Config{})
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	phone := &http.Client{Jar: jar}
	code := createRoom(t, srv)
	do(t, phone, http.MethodPost, srv.URL+"/rooms/"+code+"/players", joinBody("alice"))

	conn := dialWS(t, phone, srv, code)
	var v struct {
		Type string `json:"type"`
		You  string `json:"you"`
	}
	if err := wsjson.Read(wsContext(t), conn, &v); err != nil {
		t.Fatal(err)
	}
	if v.Type != "view" || v.You != "p1" {
		t.Fatalf("view = %+v, want alice's view", v)
	}
}

func TestConnectWithoutCookieGets4001(t *testing.T) {
	srv := newTestServer(t, testRoomConfig, Config{})
	conn := dialWS(t, srv.Client(), srv, createRoom(t, srv))
	if _, _, err := conn.Read(wsContext(t)); websocket.CloseStatus(err) != realtime.StatusUnknownPlayer {
		t.Fatalf("close = %v, want %v", err, realtime.StatusUnknownPlayer)
	}
}

func TestConnectToUnknownRoomGets4004(t *testing.T) {
	srv := newTestServer(t, testRoomConfig, Config{})
	conn := dialWS(t, srv.Client(), srv, "0000")
	if _, _, err := conn.Read(wsContext(t)); websocket.CloseStatus(err) != realtime.StatusRoomNotFound {
		t.Fatalf("close = %v, want %v", err, realtime.StatusRoomNotFound)
	}
}

func wsContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func dialWS(t *testing.T, client *http.Client, srv *httptest.Server, code string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/rooms/" + code + "/ws"
	conn, res, err := websocket.Dial(wsContext(t), url, &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil { // nil after a successful upgrade, set when the server refused it
		_ = res.Body.Close()
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func TestUnknownPathsGoToTheFrontend(t *testing.T) {
	frontend := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "page "+r.URL.Path)
	})
	srv := httptest.NewServer(NewRouter(newTestRegistry(t, testRoomConfig), Config{Frontend: frontend}))
	t.Cleanup(srv.Close)

	if res := do(t, srv.Client(), http.MethodGet, srv.URL+"/play", ""); string(res.body) != "page /play" {
		t.Fatalf("GET /play = %d %q, want the frontend page", res.status, res.body)
	}
	if res := do(t, srv.Client(), http.MethodGet, srv.URL+"/livez", ""); strings.HasPrefix(string(res.body), "page") {
		t.Fatal("an API route went to the frontend")
	}
}
