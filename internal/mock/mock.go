// Package mock holds in-memory fakes of runner, sandbox and srs for --mock.
//
// They are good enough to exercise the API end to end and deliberately do not
// reproduce the grading or SM-2 rules.
package mock

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/sandbox"
	"dreet-dojo/internal/srs"
)

// Sandbox keeps workspaces in memory.
type Sandbox struct {
	mu   sync.Mutex
	code map[string]string
}

// NewSandbox returns an empty sandbox.
func NewSandbox() *Sandbox { return &Sandbox{code: map[string]string{}} }

// Prepare creates a workspace holding the stub only.
func (s *Sandbox) Prepare(c deck.Card) (sandbox.Workspace, error) {
	id := rand.Text()
	ws := sandbox.Workspace{SessionID: id, CardID: c.ID, Dir: "mock/" + id, EntryFile: c.EntryFile}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code[ws.Dir] = c.StubCode
	return ws, nil
}

// WriteCode replaces the code of a workspace.
func (s *Sandbox) WriteCode(ws sandbox.Workspace, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.code[ws.Dir]; !ok {
		return errors.New("mock: unknown workspace")
	}
	s.code[ws.Dir] = code
	return nil
}

// ReadCode returns the code of a workspace.
func (s *Sandbox) ReadCode(ws sandbox.Workspace) (string, error) {
	code, ok := s.lookup(ws.Dir)
	if !ok {
		return "", errors.New("mock: unknown workspace")
	}
	return code, nil
}

// Cleanup forgets a workspace.
func (s *Sandbox) Cleanup(ws sandbox.Workspace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.code, ws.Dir)
	return nil
}

// Len is the number of live workspaces.
func (s *Sandbox) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.code)
}

func (s *Sandbox) lookup(dir string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, ok := s.code[dir]
	return code, ok
}

// Registry holds a fake Go runner that judges code by markers:
// "mock:compile_error", "mock:timeout", "TODO" (test_fail), otherwise pass.
type Registry struct{ box *Sandbox }

// NewRegistry returns a registry reading code from box.
func NewRegistry(box *Sandbox) Registry { return Registry{box: box} }

// Get returns the fake runner for "go".
func (r Registry) Get(lang string) (runner.Runner, bool) {
	if lang != "go" {
		return nil, false
	}
	return r, true
}

// Langs lists the supported languages.
func (Registry) Langs() []string { return []string{"go"} }

// Lang is "go".
func (Registry) Lang() string { return "go" }

// Check judges the code of the workspace at dir.
func (r Registry) Check(_ context.Context, dir string) (runner.Result, error) {
	code, ok := r.box.lookup(dir)
	if !ok {
		return runner.Result{}, errors.New("mock: unknown workspace")
	}
	res := runner.Result{Status: runner.StatusPass, Duration: time.Millisecond, RawOutput: "mock run\n"}
	switch {
	case strings.Contains(code, "mock:compile_error"):
		res.Status = runner.StatusCompileError
		res.Diagnostics = []runner.Diagnostic{{File: "kata.go", Line: 1, Col: 1, Severity: "error", Message: "mock compile error"}}
	case strings.Contains(code, "mock:timeout"):
		res.Status = runner.StatusTimeout
	case strings.Contains(code, "TODO"):
		res.Status = runner.StatusTestFail
	}
	return res, nil
}

// Store keeps card state in memory: pass is Good, giveup is Again, and both
// come back in one day.
type Store struct {
	mu     sync.Mutex
	cards  []srs.DeckCardMeta
	states map[string]srs.CardState
	passed map[string]bool
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{states: map[string]srs.CardState{}, passed: map[string]bool{}}
}

// SyncCards replaces the card list, keeping the state.
func (s *Store) SyncCards(_ context.Context, cards []srs.DeckCardMeta) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cards = slices.Clone(cards)
	return nil
}

// NextDue returns the first due card, then the first unlocked new one.
func (s *Store) NextDue(_ context.Context, now time.Time, opts srs.NextOptions) (srs.CardState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cards {
		if st, ok := s.states[c.CardID]; ok && (opts.Ahead || !st.DueAt.After(now)) {
			return st, nil
		}
	}
	for _, c := range s.cards {
		if _, seen := s.states[c.CardID]; !seen && (c.PrereqID == "" || s.passed[c.PrereqID]) {
			return srs.CardState{CardID: c.CardID, DeckID: c.DeckID, EaseFactor: 2.5}, nil
		}
	}
	return srs.CardState{}, srs.ErrNoCardsDue
}

// RecordAttempt updates the state of one card.
func (s *Store) RecordAttempt(_ context.Context, in srs.AttemptInput) (srs.CardState, srs.Grade, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.states[in.CardID]
	if !ok {
		st = srs.CardState{CardID: in.CardID, EaseFactor: 2.5}
	}
	grade := srs.GradeAgain
	if in.Passed {
		grade, st.Reps, s.passed[in.CardID] = srs.GradeGood, st.Reps+1, true
	} else {
		st.Reps, st.Lapses = 0, st.Lapses+1
	}
	st.IntervalDays, st.DueAt = 1, in.FinishedAt.Add(24*time.Hour)
	s.states[in.CardID] = st
	return st, grade, nil
}

// Stats reports how many cards have been attempted.
func (s *Store) Stats(context.Context, time.Time, int) (srs.Stats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return srs.Stats{ReviewedToday: len(s.states)}, nil
}

// Close does nothing.
func (*Store) Close() error { return nil }
