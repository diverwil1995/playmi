package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// flag is long and repetitive, so gzip makes it smaller.
var flag = `<svg xmlns="http://www.w3.org/2000/svg">` + strings.Repeat(`<rect width="1" height="1"/>`, 50) + `</svg>`

// export has the shape of frontend/out: /play is both a page and a directory of its data files.
var export = fstest.MapFS{
	"index.html":                  {Data: []byte("home")},
	"play.html":                   {Data: []byte("play")},
	"play/__next._tree.txt":       {Data: []byte("tree")},
	"404.html":                    {Data: []byte("missing")},
	"_next/static/chunks/a1b2.js": {Data: []byte("js")},
	"flags/tw.svg":                {Data: []byte(flag)},
	"mascot/duck.png":             {Data: []byte("\x89PNG\r\n\x1a\n")},
	".gitkeep":                    {},
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := New(export)
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("New returned no handler for a build with index.html")
	}
	return h
}

func get(t *testing.T, h http.Handler, method, path string, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestNewWithoutBuild(t *testing.T) {
	h, err := New(fstest.MapFS{".gitkeep": {}})
	if err != nil || h != nil {
		t.Fatalf("New(placeholder only) = %v, %v; want nil, nil so the server answers only the API", h, err)
	}
}

func TestPaths(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/", http.StatusOK, "home"},
		{"/play?code=1234", http.StatusOK, "play"},
		{"/play.html", http.StatusOK, "play"},
		{"/play/__next._tree.txt", http.StatusOK, "tree"},
		{"/../play", http.StatusOK, "play"},
		{"/nothing", http.StatusNotFound, "missing"},
		{"/flags", http.StatusNotFound, "missing"},
		{"/.gitkeep", http.StatusNotFound, "missing"},
	} {
		rec := get(t, h, http.MethodGet, tc.path, nil)
		if rec.Code != tc.status || rec.Body.String() != tc.body {
			t.Errorf("GET %s = %d %q, want %d %q", tc.path, rec.Code, rec.Body, tc.status, tc.body)
		}
	}
}

func TestMethods(t *testing.T) {
	h := newTestHandler(t)
	if rec := get(t, h, http.MethodHead, "/play", nil); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD /play = %d with %d bytes, want 200 without a body", rec.Code, rec.Body.Len())
	}
	if rec := get(t, h, http.MethodPost, "/play", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /play = %d, want 405", rec.Code)
	}
}

func TestHeaders(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		path, contentType, cache string
	}{
		{"/play", "text/html; charset=utf-8", "no-cache"},
		{"/_next/static/chunks/a1b2.js", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable"},
		{"/flags/tw.svg", "image/svg+xml", "public, max-age=86400"},
		{"/mascot/duck.png", "image/png", "public, max-age=86400"},
		{"/nothing", "text/html; charset=utf-8", "no-cache"},
	} {
		rec := get(t, h, http.MethodGet, tc.path, nil)
		if got := rec.Header().Get("Content-Type"); got != tc.contentType {
			t.Errorf("GET %s Content-Type = %q, want %q", tc.path, got, tc.contentType)
		}
		if got := rec.Header().Get("Cache-Control"); got != tc.cache {
			t.Errorf("GET %s Cache-Control = %q, want %q", tc.path, got, tc.cache)
		}
	}
}

func TestGzip(t *testing.T) {
	h := newTestHandler(t)
	for _, accept := range []string{"gzip, deflate, br", "br;q=1.0, gzip;q=0.8"} {
		rec := get(t, h, http.MethodGet, "/flags/tw.svg", http.Header{"Accept-Encoding": {accept}})
		if rec.Header().Get("Content-Encoding") != "gzip" {
			t.Fatalf("Accept-Encoding %q: not gzipped", accept)
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != flag {
			t.Errorf("Accept-Encoding %q: gunzipped body differs from the file", accept)
		}
	}
	for _, accept := range []string{"", "br", "gzip;q=0"} {
		rec := get(t, h, http.MethodGet, "/flags/tw.svg", http.Header{"Accept-Encoding": {accept}})
		if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != flag {
			t.Errorf("Accept-Encoding %q: want the plain file", accept)
		}
		if rec.Header().Get("Vary") != "Accept-Encoding" {
			t.Errorf("Accept-Encoding %q: missing Vary, so a shared cache could hand gzip to a client without it", accept)
		}
	}
	// "js" is too short to shrink, so it is sent as it is whatever the client accepts.
	rec := get(t, h, http.MethodGet, "/_next/static/chunks/a1b2.js", http.Header{"Accept-Encoding": {"gzip"}})
	if rec.Header().Get("Content-Encoding") != "" || !bytes.Equal(rec.Body.Bytes(), []byte("js")) {
		t.Error("a file gzip does not shrink was sent compressed")
	}
}

func TestETag(t *testing.T) {
	h := newTestHandler(t)
	plain := get(t, h, http.MethodGet, "/flags/tw.svg", nil).Header().Get("ETag")
	gzipped := get(t, h, http.MethodGet, "/flags/tw.svg", http.Header{"Accept-Encoding": {"gzip"}}).Header().Get("ETag")
	if plain == "" || plain == gzipped {
		t.Fatalf("ETag plain %q, gzipped %q: want two different tags", plain, gzipped)
	}
	rec := get(t, h, http.MethodGet, "/flags/tw.svg", http.Header{"Accept-Encoding": {"gzip"}, "If-None-Match": {gzipped}})
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Errorf("revalidating with the current ETag = %d with %d bytes, want 304 without a body", rec.Code, rec.Body.Len())
	}
	if rec := get(t, h, http.MethodGet, "/flags/tw.svg", http.Header{"If-None-Match": {`"stale"`}}); rec.Code != http.StatusOK {
		t.Errorf("revalidating with an old ETag = %d, want 200", rec.Code)
	}
}
