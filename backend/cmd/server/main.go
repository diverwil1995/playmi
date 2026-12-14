// Command server runs the playmi backend.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/diverwil1995/playmi/internal/content"
	"github.com/diverwil1995/playmi/internal/game/dejapoke"
	"github.com/diverwil1995/playmi/internal/game/flagmemory"
	"github.com/diverwil1995/playmi/internal/game/quackcluck"
	"github.com/diverwil1995/playmi/internal/game/quiz"
	"github.com/diverwil1995/playmi/internal/httpapi"
	"github.com/diverwil1995/playmi/internal/realtime"
	"github.com/diverwil1995/playmi/internal/room"
	"github.com/diverwil1995/playmi/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := quiz.LoadQuestions(content.Quiz)
	if err != nil {
		return err
	}
	flags, err := flagmemory.LoadFlags(content.FlagNames, content.FlagRules)
	if err != nil {
		return err
	}
	prompts, err := quackcluck.LoadPrompts(content.QuackCluck)
	if err != nil {
		return err
	}
	rooms, err := room.NewRegistry(room.DefaultConfig, quiz.Game{Pool: pool}, flagmemory.Game{Pool: flags}, dejapoke.Game{},
		quackcluck.Game{Pool: prompts})
	if err != nil {
		return err
	}
	api := httpapi.Config{
		// Phones on a local network reach a development server over plain HTTP, where a Secure cookie is
		// never sent back.
		SecureCookies: os.Getenv("INSECURE_COOKIES") != "1",
		Realtime:      realtime.DefaultConfig,
	}
	// In development the pages come from the Next.js dev server behind this one, so the phone sees a single
	// origin: the cookie, the WebSocket origin check and the URLs are the same as in production. Otherwise they
	// come from the build embedded in the binary, if there is one.
	if dev := os.Getenv("FRONTEND_DEV_URL"); dev == "" {
		if api.Frontend, err = web.Handler(); err != nil {
			return err
		}
	} else {
		target, err := url.Parse(dev)
		if err != nil {
			return fmt.Errorf("FRONTEND_DEV_URL: %w", err)
		}
		api.Frontend = &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = r.In.Host
		}}
	}

	srv := &http.Server{
		Addr:              ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:           httpapi.NewRouter(rooms, api),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
