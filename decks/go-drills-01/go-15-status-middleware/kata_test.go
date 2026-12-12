package kata

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatus(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    int
		body    string
	}{
		{"silent", func(http.ResponseWriter, *http.Request) {}, 200, ""},
		{"explicit", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) }, 404, ""},
		{"first wins", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(201)
			w.WriteHeader(500)
		}, 201, ""},
		{"write first", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("hi"))
			w.WriteHeader(500)
		}, 200, "hi"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			w := httptest.NewRecorder()
			Status(tt.handler, func(code int) { got = append(got, code) }).
				ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if len(got) != 1 || got[0] != tt.want || w.Code != tt.want || w.Body.String() != tt.body {
				t.Fatalf("reported %v, client %d %q, want %d %q", got, w.Code, w.Body, tt.want, tt.body)
			}
		})
	}
}
