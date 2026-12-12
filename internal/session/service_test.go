package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/mock"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/session"
	"dreet-dojo/internal/srs"
)

type fakeDeck struct {
	cards []deck.Card
	err   error
}

func (f *fakeDeck) LoadAll(string) ([]deck.Card, error) { return f.cards, f.err }
func (f *fakeDeck) Get(id string) (deck.Card, bool) {
	for _, c := range f.cards {
		if c.ID == id {
			return c, true
		}
	}
	return deck.Card{}, false
}

type failingStore struct {
	srs.Store
	fail bool
}

func (s *failingStore) RecordAttempt(ctx context.Context, in srs.AttemptInput) (srs.CardState, srs.Grade, error) {
	if s.fail {
		return srs.CardState{}, 0, errors.New("disk full")
	}
	return s.Store.RecordAttempt(ctx, in)
}

type env struct {
	svc   *session.Manager
	deck  *fakeDeck
	store *failingStore
	box   *mock.Sandbox
}

const (
	passCode    = "package kata\n"
	failCode    = "package kata\n// TODO\n"
	compileCode = "package kata\n// mock:compile_error\n"
	timeoutCode = "package kata\n// mock:timeout\n"
)

func newEnv(t *testing.T) env {
	t.Helper()
	d := &fakeDeck{cards: []deck.Card{{
		ID: "a", DeckID: "d", Lang: "go", EntryFile: "kata.go", TargetSec: 60,
		StubCode: failCode, Solution: "SECRET", Hints: []string{"h1"},
	}, {
		ID: "b", DeckID: "d", Lang: "go", EntryFile: "kata.go", TargetSec: 60, SortOrder: 1,
		StubCode: failCode, Solution: "SECRET2",
	}}}
	box := mock.NewSandbox()
	store := &failingStore{Store: mock.NewStore()}
	svc := session.New(session.Config{
		Decks: d, Sandbox: box, Runners: mock.NewRegistry(box), Store: store,
		DecksDir: "decks", NewPerDay: 3,
		Clock: func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) },
	})
	return env{svc: svc, deck: d, store: store, box: box}
}

func TestLifecycle(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.Current(ctx); !errors.Is(err, session.ErrNoAttempt) {
		t.Fatalf("current: %v", err)
	}
	v, err := e.svc.Next(ctx, false)
	if err != nil || v.ID != "a" || v.Code != failCode || v.HintsTotal != 1 {
		t.Fatalf("next: %+v %v", v, err)
	}
	if _, err := e.svc.Next(ctx, false); !errors.Is(err, session.ErrAttemptInProgress) {
		t.Fatalf("next again: %v", err)
	}
	if _, err := e.svc.Diff(ctx, "a"); !errors.Is(err, session.ErrSolutionLocked) {
		t.Fatalf("diff: %v", err)
	}
	h, err := e.svc.Hint(ctx, "a")
	if err != nil || h.Index != 1 || h.Text != "h1" {
		t.Fatalf("hint: %+v %v", h, err)
	}
	if _, err := e.svc.Hint(ctx, "a"); !errors.Is(err, session.ErrHintsExhausted) {
		t.Fatalf("hint again: %v", err)
	}
	for code, want := range map[string]runner.Status{
		failCode: runner.StatusTestFail, compileCode: runner.StatusCompileError, timeoutCode: runner.StatusTimeout,
	} {
		out, err := e.svc.Run(ctx, "a", code)
		if err != nil || out.Result.Status != want || out.Grade != 0 {
			t.Fatalf("run %s: %+v %v", want, out, err)
		}
	}
	out, err := e.svc.Run(ctx, "a", passCode)
	if err != nil || out.Result.Status != runner.StatusPass || out.Grade == 0 || out.NextDays < 1 {
		t.Fatalf("pass: %+v %v", out, err)
	}
	if _, err := e.svc.Run(ctx, "a", passCode); !errors.Is(err, session.ErrNoActiveAttempt) {
		t.Fatalf("run finished: %v", err)
	}
	cur, err := e.svc.Current(ctx)
	if err != nil || !cur.Finished || cur.FinalStatus != session.FinalPass || len(cur.HintsShown) != 1 {
		t.Fatalf("current: %+v %v", cur, err)
	}
	diff, err := e.svc.Diff(ctx, "a")
	if err != nil || diff.SolutionCode != "SECRET" || diff.UserCode != passCode {
		t.Fatalf("diff: %+v %v", diff, err)
	}
	if _, err := e.svc.Diff(ctx, "b"); !errors.Is(err, session.ErrNoAttempt) {
		t.Fatalf("diff other card: %v", err)
	}
	next, err := e.svc.Next(ctx, false)
	if err != nil || next.ID != "b" {
		t.Fatalf("next: %+v %v", next, err)
	}
	if e.box.Len() != 1 {
		t.Fatalf("previous sandbox not cleaned: %d", e.box.Len())
	}
}

func TestWrongCard(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.Run(ctx, "a", passCode); !errors.Is(err, session.ErrNoActiveAttempt) {
		t.Fatalf("no attempt: %v", err)
	}
	if _, err := e.svc.Next(ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GiveUp(ctx, "zzz", ""); !errors.Is(err, session.ErrNoActiveAttempt) {
		t.Fatalf("wrong card: %v", err)
	}
}

func TestRecordFailureKeepsAttemptLocked(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.Next(ctx, false); err != nil {
		t.Fatal(err)
	}
	e.store.fail = true
	if _, err := e.svc.Run(ctx, "a", passCode); err == nil {
		t.Fatal("run: want error")
	}
	if _, err := e.svc.GiveUp(ctx, "a", passCode); err == nil {
		t.Fatal("giveup: want error")
	}
	if _, err := e.svc.Diff(ctx, "a"); !errors.Is(err, session.ErrSolutionLocked) {
		t.Fatalf("diff: %v", err)
	}
	e.store.fail = false
	out, err := e.svc.GiveUp(ctx, "a", "last words")
	if err != nil || out.Grade != int(srs.GradeAgain) {
		t.Fatalf("giveup: %+v %v", out, err)
	}
	if d, err := e.svc.Diff(ctx, "a"); err != nil || d.UserCode != "last words" {
		t.Fatalf("diff: %+v %v", d, err)
	}
}

func TestNextWithUnreadableDecksFails(t *testing.T) {
	e := newEnv(t)
	e.deck.err = deck.ErrRootUnreadable
	if _, err := e.svc.Next(context.Background(), false); !errors.Is(err, deck.ErrRootUnreadable) {
		t.Fatalf("err=%v", err)
	}
}

func TestCloseCleansSandbox(t *testing.T) {
	e := newEnv(t)
	if _, err := e.svc.Next(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Close(); err != nil || e.box.Len() != 0 {
		t.Fatalf("len=%d err=%v", e.box.Len(), err)
	}
}
