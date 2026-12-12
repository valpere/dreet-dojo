package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestHandler(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html":       {Data: []byte("<title>app</title>")},
		"assets/app-1a.js": {Data: []byte("js")},
	})
	tests := []struct {
		path, body, cache string
		status            int
	}{
		{"/", "<title>app</title>", "no-cache", 200},
		{"/index.html", "<title>app</title>", "no-cache", 200},
		{"/some/route", "<title>app</title>", "no-cache", 200},
		{"/assets", "<title>app</title>", "no-cache", 200},
		{"/assets/app-1a.js", "js", "public, max-age=31536000, immutable", 200},
		{"/assets/gone.js", "", "", 404},
	}
	for _, tt := range tests {
		w := get(h, tt.path)
		if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.body) || w.Header().Get("Cache-Control") != tt.cache {
			t.Errorf("%s: %d %q cache=%q", tt.path, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Errorf("%s: no CSP", tt.path)
		}
		// CodeMirror draws lint underlines and icons with data: images.
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "img-src 'self' data:") {
			t.Errorf("%s: lint markers blocked", tt.path)
		}
	}
}

func TestHandlerWithoutFrontend(t *testing.T) {
	w := get(handler(fstest.MapFS{}), "/")
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "make web") {
		t.Fatalf("%d %q", w.Code, w.Body)
	}
}
