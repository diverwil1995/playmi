// Package web serves the frontend's static export from inside the binary.
//
// The build copies frontend/out into dist/ before go build (scripts/build.sh). Without it dist/ holds only a
// placeholder, Handler returns nil and the server answers only the API.
package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
)

// The all: prefix includes Next's _next/ directory, which a plain pattern skips for its leading underscore.
//
//go:embed all:dist
var dist embed.FS

// compressible lists the extensions worth gzipping; images other than SVG and fonts are compressed already.
var compressible = map[string]bool{
	".html": true, ".js": true, ".css": true, ".svg": true, ".txt": true, ".json": true,
}

// Handler serves the embedded build, or returns nil when the binary was built without one.
func Handler() (http.Handler, error) {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	return New(sub)
}

// New loads every file of a static export into memory and compresses it once, so that requests only copy bytes.
// It returns nil when fsys has no index.html.
func New(fsys fs.FS) (http.Handler, error) {
	if _, err := fs.Stat(fsys, "index.html"); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	h := &handler{files: map[string]*file{}}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(path.Base(name), ".") {
			return err
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		f, err := newFile(name, body)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		h.files[name] = f
		return nil
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

type file struct {
	body        []byte
	gzipped     []byte // nil when compression does not make it smaller
	etag        string // of body; the gzipped variant appends -gzip, since it is a different representation
	contentType string
	cache       string
}

func newFile(name string, body []byte) (*file, error) {
	sum := sha256.Sum256(body)
	f := &file{
		body:        body,
		etag:        hex.EncodeToString(sum[:8]),
		contentType: mime.TypeByExtension(path.Ext(name)),
		cache:       cacheControl(name),
	}
	if f.contentType == "" {
		f.contentType = http.DetectContentType(body)
	}
	if compressible[path.Ext(name)] {
		var buf bytes.Buffer
		zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		if err != nil {
			return nil, err
		}
		if _, err := zw.Write(body); err != nil {
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		if buf.Len() < len(body) {
			f.gzipped = buf.Bytes()
		}
	}
	return f, nil
}

// cacheControl: files under _next/static/ carry a content hash in their name, so they never change. HTML is
// checked on every visit, so a deploy reaches phones at once with the new script names. Everything else (flags,
// mascot, fonts) keeps its name across deploys and is checked again after a day.
func cacheControl(name string) string {
	switch {
	case strings.HasPrefix(name, "_next/static/"):
		return "public, max-age=31536000, immutable"
	case strings.HasSuffix(name, ".html"):
		return "no-cache"
	default:
		return "public, max-age=86400"
	}
}

type handler struct {
	files map[string]*file
}

// ServeHTTP maps /play to play.html, so the QR code's /play?code=1234 needs no redirect. A path is never listed
// as a directory: /play is also a directory of the page's data files, and the page wins.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	f := h.files[name]
	if f == nil {
		f = h.files[name+".html"]
	}
	if f == nil {
		h.notFound(w, r)
		return
	}

	body, etag := f.body, f.etag
	hdr := w.Header()
	if f.gzipped != nil {
		hdr.Set("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			body, etag = f.gzipped, etag+"-gzip"
			hdr.Set("Content-Encoding", "gzip")
		}
	}
	hdr.Set("Content-Type", f.contentType)
	hdr.Set("Cache-Control", f.cache)
	hdr.Set("ETag", `"`+etag+`"`)
	// ServeContent answers If-None-Match with 304, HEAD and Range; embedded files have no modification time.
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}

func (h *handler) notFound(w http.ResponseWriter, r *http.Request) {
	f := h.files["404.html"]
	if f == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", f.contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		_, _ = w.Write(f.body)
	}
}

// acceptsGzip reads Accept-Encoding loosely: every phone browser sends gzip, and q=0 is the only refusal worth
// honoring.
func acceptsGzip(r *http.Request) bool {
	for part := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			q, found := strings.CutPrefix(strings.TrimSpace(params), "q=")
			if !found {
				return true
			}
			weight, err := strconv.ParseFloat(q, 64)
			return err != nil || weight > 0
		}
	}
	return false
}
