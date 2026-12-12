// Package web serves the embedded single-page UI (docs/hld.md §3.6).
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// dist is filled by "make web"; only .gitkeep is tracked.
//
//go:embed dist/*
var dist embed.FS

const csp = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'"

// Handler serves the built frontend.
func Handler() (http.Handler, error) {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	return handler(sub), nil
}

// handler serves files of fsys and falls back to index.html for unknown paths
// outside assets/.
func handler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")

		name := strings.TrimPrefix(r.URL.Path, "/")
		info, err := fs.Stat(fsys, name)
		isFile := err == nil && !info.IsDir()

		switch {
		case isFile && strings.HasPrefix(name, "assets/"):
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		case !isFile && strings.HasPrefix(name, "assets/"):
			http.NotFound(w, r)
			return
		default:
			if !isFile || name == "index.html" {
				name = "index.html"
			}
			if _, err := fs.Stat(fsys, name); err != nil {
				http.Error(w, "frontend is not built: run make web", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Cache-Control", "no-cache")
		}
		if name == "index.html" {
			// ServeFileFS would redirect ".../index.html" to "./".
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				http.Error(w, "cannot read index.html", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b) // a failed write means the client is gone
			return
		}
		http.ServeFileFS(w, r, fsys, name)
	})
}
