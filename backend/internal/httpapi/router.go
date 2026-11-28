// Package httpapi contains the HTTP handlers. Routes and types come from api/openapi.yaml.
package httpapi

//go:generate go tool -modfile=../../tools/oapi-codegen.mod oapi-codegen -config ../../api/oapi-codegen.yaml -o openapi.gen.go ../../api/openapi.yaml

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/diverwil1995/playmi/internal/realtime"
	"github.com/diverwil1995/playmi/internal/room"
)

// tokenCookie is the cookie that carries a member's secret token. httpapi alone sets and reads it.
const tokenCookie = "token"

// cookieLifetime outlasts any party. A session cookie could be dropped when the phone's browser is closed in
// the background, and the player would lose their place.
const cookieLifetime = 24 * time.Hour

// maxJoinBytes caps the join request body; a nickname is at most a few dozen bytes.
const maxJoinBytes = 1024

// Config holds what differs between production and development.
type Config struct {
	// SecureCookies marks the cookie HTTPS-only. Off only for phones on a local network over plain HTTP.
	SecureCookies bool
	Realtime      realtime.Config
	// Frontend serves every path that is not an API route: the pages. Nil answers 404.
	Frontend http.Handler
}

type server struct {
	rooms *room.Registry
	cfg   Config
}

// NewRouter returns the handler for every route in api/openapi.yaml.
func NewRouter(rooms *room.Registry, cfg Config) http.Handler {
	r := chi.NewRouter()
	if cfg.Frontend != nil {
		r.NotFound(cfg.Frontend.ServeHTTP)
	}
	return HandlerWithOptions(&server{rooms: rooms, cfg: cfg}, ChiServerOptions{
		BaseRouter: r,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			slog.Debug("bad request", "err", err)
			writeError(w, http.StatusBadRequest, BadRequest)
		},
	})
}

var _ ServerInterface = (*server)(nil)

// GetLivez only reports that the process is up; it touches nothing else.
func (*server) GetLivez(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, Status{Status: Ok})
}

func (s *server) CreateRoom(w http.ResponseWriter, _ *http.Request) {
	rm, err := s.rooms.Create()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, NoFreeCode)
		return
	}
	writeJSON(w, http.StatusCreated, Room{Code: rm.Code()})
}

func (s *server) JoinRoom(w http.ResponseWriter, r *http.Request, code string) {
	var body JoinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJoinBytes)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, BadRequest)
		return
	}
	rm, ok := s.rooms.Get(code)
	if !ok {
		writeError(w, http.StatusNotFound, RoomNotFound)
		return
	}
	token, err := rm.Join(body.Name, body.Avatar)
	switch {
	case errors.Is(err, room.ErrBadName):
		writeError(w, http.StatusBadRequest, BadName)
		return
	case errors.Is(err, room.ErrBadAvatar):
		writeError(w, http.StatusBadRequest, BadAvatar)
		return
	case errors.Is(err, room.ErrNameTaken):
		writeError(w, http.StatusConflict, NameTaken)
		return
	case errors.Is(err, room.ErrFull):
		writeError(w, http.StatusConflict, RoomFull)
		return
	case err != nil: // the room closed after the lookup
		writeError(w, http.StatusNotFound, RoomNotFound)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     tokenCookie,
		Value:    token,
		Path:     roomPath(code), // sent only to this room, so one phone can be in two rooms
		MaxAge:   int(cookieLifetime.Seconds()),
		HttpOnly: true, // page scripts cannot read it, so injected code cannot steal it
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) ConnectRoom(w http.ResponseWriter, r *http.Request, code string, params ConnectRoomParams) {
	var rm *room.Room
	if found, ok := s.rooms.Get(code); ok {
		rm = found
	}
	var token string
	if params.Token != nil {
		token = *params.Token
	}
	realtime.Serve(w, r, rm, token, s.cfg.Realtime)
}

func roomPath(code string) string {
	return "/rooms/" + code + "/"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Debug("response write failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code ErrorError) {
	writeJSON(w, status, Error{Error: code})
}
