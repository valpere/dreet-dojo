package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreet-dojo/internal/mock"
	"dreet-dojo/internal/session"
)

func TestRoutesServeAPIAndUI(t *testing.T) {
	box := mock.NewSandbox()
	h, err := routes(session.New(session.Config{Store: mock.NewStore(), Sandbox: box}), []string{"go"})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"/api/health": "application/json", "/api/nope": "application/json", "/": "text/"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8787"+path, nil))
		if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %d %q", path, w.Code, got)
		}
	}
}
