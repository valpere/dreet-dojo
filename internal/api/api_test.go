package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreet-dojo/internal/api"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/session"
	"dreet-dojo/internal/srs"
)

type stub struct{ err error }

func (s stub) Current(context.Context) (session.CardView, error) { return session.CardView{}, s.err }
func (s stub) Next(context.Context, bool) (session.CardView, error) {
	return session.CardView{ID: "a"}, s.err
}
func (s stub) Run(context.Context, string, string) (session.RunOutcome, error) {
	return session.RunOutcome{Result: runner.Result{Status: runner.StatusTestFail}}, s.err
}
func (s stub) Hint(context.Context, string) (session.HintView, error) {
	return session.HintView{}, s.err
}
func (s stub) GiveUp(context.Context, string, string) (session.GiveUpOutcome, error) {
	return session.GiveUpOutcome{Grade: 1, NextDays: 1}, s.err
}
func (s stub) Diff(context.Context, string) (session.DiffView, error) {
	return session.DiffView{}, s.err
}
func (s stub) Stats(context.Context) (srs.Stats, error) { return srs.Stats{}, s.err }

func do(svc session.Service, method, target, body string, edit func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:8787"+target, strings.NewReader(body))
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/json")
	}
	if edit != nil {
		edit(r)
	}
	w := httptest.NewRecorder()
	api.New(svc, []string{"go"}).ServeHTTP(w, r)
	return w
}

func TestStatusMapping(t *testing.T) {
	const ref = `{"card_id":"a"}`
	const withCode = `{"card_id":"a","code":""}`
	tests := []struct {
		method, path, body string
		err                error
		status             int
		contains           string
	}{
		{"GET", "/api/health", "", nil, 200, `"langs":["go"]`},
		{"GET", "/api/session/current", "", session.ErrNoAttempt, 204, ""},
		{"POST", "/api/session/next", "", nil, 200, `"hints_shown":[]`},
		{"POST", "/api/session/next", `{"ahead":true}`, srs.ErrNoCardsDue, 204, ""},
		{"POST", "/api/session/next", "", session.ErrAttemptInProgress, 409, "attempt_in_progress"},
		{"POST", "/api/attempt/run", withCode, nil, 200, `"diagnostics":[]`},
		{"POST", "/api/attempt/run", ref, nil, 400, "bad_request"},
		{"POST", "/api/attempt/run", `{"code":""}`, nil, 400, "bad_request"},
		{"POST", "/api/attempt/run", withCode + "x", nil, 400, "bad_request"},
		{"POST", "/api/attempt/run", `{"card_id":"a","code":"` + strings.Repeat("a", 262144) + `"}`, nil, 400, "bad_request"},
		{"POST", "/api/attempt/run", withCode, session.ErrNoActiveAttempt, 409, "no_active_attempt"},
		{"POST", "/api/attempt/hint", ref, session.ErrHintsExhausted, 404, "hints_exhausted"},
		{"POST", "/api/attempt/giveup", withCode, nil, 200, `"status":"giveup"`},
		{"GET", "/api/attempt/diff", "", nil, 400, "bad_request"},
		{"GET", "/api/attempt/diff?card_id=a", "", session.ErrSolutionLocked, 403, "solution_locked"},
		{"GET", "/api/attempt/diff?card_id=a", "", session.ErrNoAttempt, 404, "not_found"},
		{"GET", "/api/stats", "", nil, 200, `"weak_tags":[]`},
		{"GET", "/api/stats", "", errors.New("boom /secret/path"), 500, "internal"},
		{"GET", "/api/nope", "", nil, 404, "not_found"},
	}
	for _, tt := range tests {
		w := do(stub{tt.err}, tt.method, tt.path, tt.body, nil)
		body := w.Body.String()
		if w.Code != tt.status || !strings.Contains(body, tt.contains) || strings.Contains(body, "boom") {
			t.Errorf("%s %s (%v): %d %.200s", tt.method, tt.path, tt.err, w.Code, body)
		}
	}
}

// A web page on another origin must not be able to drive code execution.
func TestCrossSiteRequestsRejected(t *testing.T) {
	simple := func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }
	if w := do(stub{}, "POST", "/api/attempt/run", `{"card_id":"a","code":""}`, simple); w.Code != 400 {
		t.Errorf("text/plain post: %d", w.Code)
	}
	rebound := func(r *http.Request) { r.Host = "evil.example:8787" }
	if w := do(stub{}, "GET", "/api/attempt/diff?card_id=a", "", rebound); w.Code != 400 {
		t.Errorf("foreign host: %d", w.Code)
	}
	local := func(r *http.Request) { r.Host = "localhost:8787" }
	if w := do(stub{}, "GET", "/api/health", "", local); w.Code != 200 {
		t.Errorf("localhost: %d", w.Code)
	}
}
