package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
)

// Exit codes of "dreet validate".
const (
	exitOK      = 0
	exitInvalid = 1
	exitInfra   = 2
)

// report writes a line of the validation report; a lost line does not change
// the exit code.
func report(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// validate applies the structural and behavioural rules of docs/hld.md §2.3.
func validate(ctx context.Context, decksDir string, runners runner.Registry, out io.Writer) int {
	cards, err := deck.NewLoader().LoadAll(decksDir)
	if errors.Is(err, deck.ErrRootUnreadable) {
		report(out, "%v\n", err)
		return exitInfra
	}
	code := exitOK
	if err != nil {
		report(out, "%v\n", err)
		code = exitInvalid
	}
	if len(cards) == 0 {
		report(out, "no valid cards found\n")
		return exitInvalid
	}
	valid := 0
	for _, c := range cards {
		problem, err := checkCard(ctx, c, runners)
		switch {
		case err != nil:
			report(out, "%s: %v\n", c.ID, err)
			return exitInfra
		case problem != "":
			report(out, "%s: %s\n", c.ID, problem)
			code = exitInvalid
		default:
			valid++
		}
	}
	report(out, "%d valid card(s)\n", valid)
	return code
}

// checkCard requires the stub to fail and the solution to pass cleanly.
func checkCard(ctx context.Context, c deck.Card, runners runner.Registry) (string, error) {
	r, ok := runners.Get(c.Lang)
	if !ok {
		return fmt.Sprintf("language %q is not supported", c.Lang), nil
	}
	stub, err := check(ctx, r, c, c.StubCode)
	if err != nil {
		return "", err
	}
	if stub.Status != runner.StatusTestFail && stub.Status != runner.StatusCompileError {
		return fmt.Sprintf("stub must fail, got %s", stub.Status), nil
	}
	sol, err := check(ctx, r, c, c.Solution)
	if err != nil {
		return "", err
	}
	if sol.Status != runner.StatusPass || len(sol.Diagnostics) > 0 {
		return fmt.Sprintf("solution must pass cleanly, got %s\n%s", sol.Status, sol.RawOutput), nil
	}
	return "", nil
}

// check runs code as the entry file in a fresh directory without solution.go.
func check(ctx context.Context, r runner.Runner, c deck.Card, code string) (res runner.Result, err error) {
	dir, err := os.MkdirTemp("", "dreet-validate-*")
	if err != nil {
		return res, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	tests, err := filepath.Glob(filepath.Join(c.DirPath, "*_test.go"))
	if err != nil {
		return res, err
	}
	for _, src := range append(tests, filepath.Join(c.DirPath, "go.mod")) {
		b, err := os.ReadFile(src)
		if err != nil {
			return res, err
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(src)), b, 0o600); err != nil {
			return res, err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, c.EntryFile), []byte(code), 0o600); err != nil {
		return res, err
	}
	return r.Check(ctx, dir)
}
