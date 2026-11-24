// Package httpapi contains the HTTP handlers.
package httpapi

import (
	"io"
	"net/http"
)

// NewRouter returns the handler for every HTTP route.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	// livez only reports that the process is up.
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	})
	return mux
}
