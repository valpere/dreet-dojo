package session_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/sandbox"
	"dreet-dojo/internal/session"
	"dreet-dojo/internal/srs"
)

// REQ-AC-5 with the real deck, sandbox, runner and store: the go-05 → go-07
// chain unlocks by passing, the history survives a restart, and the diff opens.
func TestProgressiveChainWithRealComponents(t *testing.T) {
	ctx := context.Background()
	decks, data, work := t.TempDir(), t.TempDir(), t.TempDir()
	chain := []string{"go-05-snake-types", "go-06-snake-step", "go-07-snake-full"}
	for _, name := range chain {
		src := os.DirFS(filepath.Join("..", "..", "decks", "go-drills-01", name))
		if err := os.CopyFS(filepath.Join(decks, "d", name), src); err != nil {
			t.Fatal(err)
		}
	}

	start := func() (*session.Manager, func()) {
		t.Helper()
		box, err := sandbox.New(work)
		if err != nil {
			t.Fatal(err)
		}
		runners, err := runner.NewDefaultRegistry()
		if err != nil {
			t.Fatal(err)
		}
		store, err := srs.Open(filepath.Join(data, "dreet.db"))
		if err != nil {
			t.Fatal(err)
		}
		svc := session.New(session.Config{
			Decks: deck.NewLoader(), Sandbox: box, Runners: runners, Store: store,
			DecksDir: decks, NewPerDay: 3,
		})
		if err := svc.Sync(ctx); err != nil {
			t.Fatal(err)
		}
		return svc, func() {
			if err := errors.Join(svc.Close(), store.Close()); err != nil {
				t.Fatal(err)
			}
		}
	}

	cards, err := deck.NewLoader().LoadAll(decks)
	if err != nil {
		t.Fatal(err)
	}
	solutions := map[string]string{}
	for _, c := range cards {
		solutions[c.ID] = c.Solution
	}

	svc, stop := start()
	var ids []string
	for i := range chain {
		view, err := svc.Next(ctx, false)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, view.ID)
		// The stub does not pass, and the next stage stays locked behind it.
		out, err := svc.Run(ctx, view.ID, view.Code)
		if err != nil || out.Result.Status == runner.StatusPass {
			t.Fatalf("%s stub: %+v %v", view.ID, out.Result, err)
		}
		if _, err := svc.Next(ctx, false); !errors.Is(err, session.ErrAttemptInProgress) {
			t.Fatalf("next during %s: %v", view.ID, err)
		}
		if _, err := svc.Diff(ctx, view.ID); !errors.Is(err, session.ErrSolutionLocked) {
			t.Fatalf("diff of unfinished %s: %v", view.ID, err)
		}
		out, err = svc.Run(ctx, view.ID, solutions[view.ID])
		if err != nil || out.Result.Status != runner.StatusPass {
			t.Fatalf("%s stage %d: %s %v\n%s", view.ID, i, out.Result.Status, err, out.Result.RawOutput)
		}
		diff, err := svc.Diff(ctx, view.ID)
		if err != nil || diff.UserCode != solutions[view.ID] || diff.SolutionCode != solutions[view.ID] {
			t.Fatalf("diff of %s: %v", view.ID, err)
		}
	}
	if want := []string{"go-05", "go-06", "go-07"}; !slices.Equal(ids, want) {
		t.Fatalf("order = %v", ids)
	}
	before, err := svc.Stats(ctx)
	if err != nil || before.ReviewedToday != 3 {
		t.Fatalf("stats = %+v %v", before, err)
	}
	stop()

	svc, stop = start()
	defer stop()
	after, err := svc.Stats(ctx)
	if err != nil || after.ReviewedToday != 3 {
		t.Fatalf("stats after restart = %+v %v", after, err)
	}
	if _, err := svc.Next(ctx, false); !errors.Is(err, srs.ErrNoCardsDue) {
		t.Fatalf("next after restart: %v", err)
	}
}

// A giveup on the first stage must not unlock the second one.
func TestGiveUpKeepsTheChainLocked(t *testing.T) {
	ctx := context.Background()
	decks := t.TempDir()
	for _, name := range []string{"go-05-snake-types", "go-06-snake-step"} {
		src := os.DirFS(filepath.Join("..", "..", "decks", "go-drills-01", name))
		if err := os.CopyFS(filepath.Join(decks, "d", name), src); err != nil {
			t.Fatal(err)
		}
	}
	box, err := sandbox.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := srs.Open(filepath.Join(t.TempDir(), "dreet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	svc := session.New(session.Config{
		Decks: deck.NewLoader(), Sandbox: box, Store: store, DecksDir: decks, NewPerDay: 3,
	})
	if err := svc.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	view, err := svc.Next(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GiveUp(ctx, view.ID, view.Code); err != nil {
		t.Fatal(err)
	}
	if next, err := svc.Next(ctx, false); !errors.Is(err, srs.ErrNoCardsDue) {
		t.Fatalf("next after giveup = %s %v", next.ID, err)
	}
}
