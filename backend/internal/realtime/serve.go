package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/diverwil1995/playmi/internal/room"
)

// Close codes the page acts on. 4000 to 4999 are free for applications.
const (
	// StatusReplaced means the same member connected elsewhere; the page must not reconnect, or the two tabs
	// would keep replacing each other.
	StatusReplaced websocket.StatusCode = 4000
	// StatusUnknownPlayer means the token is not a member of the room, for example after a deploy; the page
	// shows the join form.
	StatusUnknownPlayer websocket.StatusCode = 4001
	// StatusLeft means the member left the room on this or another tab.
	StatusLeft websocket.StatusCode = 4002
	// StatusRemoved means the owner removed the member.
	StatusRemoved websocket.StatusCode = 4003
	// StatusRoomNotFound means no open room has the code.
	StatusRoomNotFound websocket.StatusCode = 4004
	// StatusRoomClosed means the owner closed the room.
	StatusRoomClosed websocket.StatusCode = 4005
)

// endCodes maps why the room ended a session to the close code the page acts on.
var endCodes = map[room.EndReason]struct {
	code   websocket.StatusCode
	reason string
}{
	room.EndReplaced:   {StatusReplaced, "opened in another tab"},
	room.EndLeft:       {StatusLeft, "left the room"},
	room.EndRemoved:    {StatusRemoved, "removed by the owner"},
	room.EndRoomClosed: {StatusRoomClosed, "room closed by the owner"},
}

// maxMessageBytes caps one message from a phone. Real messages are a few dozen bytes; the cap keeps a
// misbehaving client from making the server buffer megabytes.
const maxMessageBytes = 4096

// Config holds the heartbeat timing.
type Config struct {
	PingEvery   time.Duration // how often to ping
	PingTimeout time.Duration // how long to wait for the pong before treating the phone as gone
}

// DefaultConfig is what production uses.
var DefaultConfig = Config{PingEvery: 15 * time.Second, PingTimeout: 10 * time.Second}

// Serve upgrades the request to a WebSocket and connects it to rm as the member with token. rm is nil when
// no open room has the requested code. Serve returns when the connection ends.
//
// The upgrade happens before any check, because a browser cannot read the HTTP status of a failed upgrade
// but can read a close code. websocket.Accept rejects other origins by default, which stops another site
// from opening a connection with the player's cookie.
func Serve(w http.ResponseWriter, r *http.Request, rm *room.Room, token string, cfg Config) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		slog.Info("websocket upgrade failed", "err", err) // Accept has already written the HTTP error
		return
	}
	// After a normal close, CloseNow reports that the connection is already closed; that is expected.
	defer func() { _ = conn.CloseNow() }()

	if rm == nil {
		closeWith(conn, StatusRoomNotFound, "room not found")
		return
	}
	s, err := rm.Connect(token)
	switch {
	case errors.Is(err, room.ErrUnknownToken):
		closeWith(conn, StatusUnknownPlayer, "unknown player")
		return
	case err != nil:
		closeWith(conn, StatusRoomNotFound, "room not found")
		return
	}
	defer s.Close()
	conn.SetReadLimit(maxMessageBytes)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go readLoop(ctx, cancel, conn, s)
	go heartbeat(ctx, cancel, conn, cfg)
	writeLoop(ctx, conn, s)
}

func closeWith(conn *websocket.Conn, code websocket.StatusCode, reason string) {
	if err := conn.Close(code, reason); err != nil {
		slog.Debug("websocket close failed", "err", err)
	}
}

// readLoop passes messages from the phone to the room. Any read error, including a message over the limit,
// ends the connection.
func readLoop(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, s *room.Session) {
	defer cancel()
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var head struct {
			Type     string          `json:"type"`
			Player   string          `json:"player"`
			Game     string          `json:"game"`
			Settings json.RawMessage `json:"settings"`
		}
		if typ != websocket.MessageText || json.Unmarshal(data, &head) != nil || head.Type == "" {
			slog.Debug("ignored malformed message", "bytes", len(data))
			continue
		}
		if s.Send(room.Message{Type: head.Type, Player: head.Player, Game: head.Game, Settings: head.Settings, Payload: data}) != nil {
			return
		}
	}
}

// heartbeat pings the phone. A locked phone does not close its connection; it just stops answering, so a
// missing pong is how the room learns that the member went offline.
func heartbeat(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, cfg Config) {
	ticker := time.NewTicker(cfg.PingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, done := context.WithTimeout(ctx, cfg.PingTimeout)
			err := conn.Ping(pingCtx)
			done()
			if err != nil {
				cancel()
				return
			}
		}
	}
}

// wireView is a view as the page receives it. The type field lets the page tell views from any other
// message added later.
type wireView struct {
	Type string `json:"type"`
	room.View
}

// writeLoop sends the member's latest view. Encoding happens here, outside the room goroutine, so 50 phones
// are encoded in parallel instead of holding up the room.
func writeLoop(ctx context.Context, conn *websocket.Conn, s *room.Session) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.Ended():
			end := endCodes[s.Reason()]
			closeWith(conn, end.code, end.reason)
			return
		case v := <-s.Views():
			if err := wsjson.Write(ctx, conn, wireView{Type: "view", View: v}); err != nil {
				return
			}
		}
	}
}
