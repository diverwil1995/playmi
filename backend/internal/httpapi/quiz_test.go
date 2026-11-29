package httpapi

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/diverwil1995/playmi/internal/content"
	"github.com/diverwil1995/playmi/internal/game/quiz"
	"github.com/diverwil1995/playmi/internal/realtime"
	"github.com/diverwil1995/playmi/internal/room"
)

// quizView is a view as the page decodes it, with the quiz part typed.
type quizView struct {
	Type     string     `json:"type"`
	CanStart bool       `json:"canStart"`
	Game     *quiz.View `json:"game"`
}

// Every layer together: two phones join over HTTP, connect over WebSocket with their cookies, and play the
// first question of a real quiz. It checks that the wire format reaches the game, which no single layer's
// tests can.
func TestTwoPhonesPlayAQuestion(t *testing.T) {
	pool, err := quiz.LoadQuestions(content.Quiz)
	if err != nil {
		t.Fatal(err)
	}
	rooms, err := room.NewRegistry(room.DefaultConfig, quiz.Game{Pool: pool})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewRouter(rooms, Config{Realtime: realtime.DefaultConfig}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)

	code := createRoom(t, srv)
	phones := make([]*websocket.Conn, 2)
	for i, name := range []string{"alice", "bob"} {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		client := &http.Client{Jar: jar}
		do(t, client, http.MethodPost, srv.URL+"/rooms/"+code+"/players", joinBody(name))
		phones[i] = dialWS(t, client, srv, code)
	}
	alice, bob := phones[0], phones[1]

	waitQuiz(t, ctx, alice, func(v quizView) bool { return v.CanStart })
	write(t, ctx, alice, map[string]any{"type": "start"})
	question := waitQuiz(t, ctx, alice, func(v quizView) bool { return v.Game != nil && v.Game.Phase == quiz.PhaseAnswer })
	if question.Game.Question == nil || len(question.Game.Question.Options) != quiz.Options {
		t.Fatalf("answer phase without a question: %+v", question.Game)
	}

	write(t, ctx, alice, map[string]any{"type": "answer", "choice": 0})
	write(t, ctx, bob, map[string]any{"type": "answer", "choice": 1})
	reveal := waitQuiz(t, ctx, bob, func(v quizView) bool { return v.Game != nil && v.Game.Phase == quiz.PhaseReveal })
	g := reveal.Game
	if g.Correct == nil || g.YourChoice == nil || *g.YourChoice != 1 || len(g.Leaderboard) != 2 {
		t.Fatalf("reveal = %+v, want bob's choice, the answer and both players ranked", g)
	}
}

func waitQuiz(t *testing.T, ctx context.Context, conn *websocket.Conn, ok func(quizView) bool) quizView {
	t.Helper()
	for {
		var v quizView
		if err := wsjson.Read(ctx, conn, &v); err != nil {
			t.Fatalf("no matching view: %v", err)
		}
		if ok(v) {
			return v
		}
	}
}

func write(t *testing.T, ctx context.Context, conn *websocket.Conn, msg any) {
	t.Helper()
	if err := wsjson.Write(ctx, conn, msg); err != nil {
		t.Fatal(err)
	}
}
