package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
)

// execRunner is a test harness only, enough to tell pass from fail; it is not
// the GoRunner of internal/runner (no process group, diagnostics or statuses).
type execRunner struct{}

func (execRunner) Lang() string { return "go" }

func (execRunner) Check(ctx context.Context, dir string) (runner.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-race", "-count=1", "-timeout=5s", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "GOPROXY=off", "GOTOOLCHAIN=local", "GORACE=atexit_sleep_ms=0")
	out, err := cmd.CombinedOutput()
	res := runner.Result{Status: runner.StatusPass, RawOutput: string(out)}
	switch {
	case ctx.Err() != nil || strings.Contains(res.RawOutput, "panic: test timed out"):
		res.Status = runner.StatusTimeout
	case err != nil:
		res.Status = runner.StatusTestFail
	}
	return res, nil
}

// REQ-AC-2: the starter deck holds 15 cards, each with a failing stub and a
// solution that passes under -race.
func TestStarterDeck(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the toolchain for every card")
	}
	cards, err := deck.NewLoader().LoadAll("../../decks")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 15 {
		t.Errorf("cards = %d, want 15", len(cards))
	}
	for i, c := range cards {
		if c.SortOrder != i+1 || len(c.Hints) < 2 {
			t.Errorf("%s: order %d (want %d), %d hints", c.ID, c.SortOrder, i+1, len(c.Hints))
		}
	}
	var report strings.Builder
	if code := validate(context.Background(), "../../decks", registry{execRunner{}}, &report); code != exitOK {
		t.Errorf("validate exit %d:\n%s", code, report.String())
	}
}
