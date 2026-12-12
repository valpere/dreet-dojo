package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dreet-dojo/internal/runner"
)

// fileRunner passes iff kata.go contains "ok".
type fileRunner struct{ err error }

func (fileRunner) Lang() string { return "go" }
func (r fileRunner) Check(_ context.Context, dir string) (runner.Result, error) {
	if _, err := os.Stat(filepath.Join(dir, "solution.go")); err == nil {
		return runner.Result{}, os.ErrExist // solution.go must never sit next to the code
	}
	b, err := os.ReadFile(filepath.Join(dir, "kata.go"))
	if err != nil {
		return runner.Result{}, err
	}
	if strings.Contains(string(b), "ok") {
		return runner.Result{Status: runner.StatusPass}, r.err
	}
	return runner.Result{Status: runner.StatusTestFail}, r.err
}

type registry struct{ r runner.Runner }

func (g registry) Get(lang string) (runner.Runner, bool) { return g.r, lang == "go" }
func (registry) Langs() []string                         { return []string{"go"} }

func card(t *testing.T, lang, stub, solution string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "d", "c")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"meta.yaml": "id: c\nlang: " + lang + "\ntitle: T\nformat: cloze\ntarget_sec: 1\n",
		"prompt.md": "p", "go.mod": "module kata\ngo 1.26\n",
		"kata.go": stub, "kata_test.go": "package kata\n", "solution.go": solution,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestValidateExitCodes(t *testing.T) {
	tests := []struct {
		name string
		root string
		r    fileRunner
		want int
	}{
		{"valid", card(t, "go", "stub", "ok"), fileRunner{}, 0},
		{"stub passes", card(t, "go", "ok", "ok"), fileRunner{}, 1},
		{"solution fails", card(t, "go", "stub", "bad"), fileRunner{}, 1},
		{"unknown lang", card(t, "cobol", "stub", "ok"), fileRunner{}, 1},
		{"no cards", t.TempDir(), fileRunner{}, 1},
		{"unreadable", "/no/such/dir", fileRunner{}, 2},
		{"runner error", card(t, "go", "stub", "ok"), fileRunner{err: os.ErrPermission}, 2},
	}
	for _, tt := range tests {
		if got := validate(context.Background(), tt.root, registry{tt.r}, io.Discard); got != tt.want {
			t.Errorf("%s: exit %d, want %d", tt.name, got, tt.want)
		}
	}
}
