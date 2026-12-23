package sandbox

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"dreet-dojo/internal/deck"
)

func card(t *testing.T) deck.Card {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod": "module kata\n", "kata.go": "stub", "kata_test.go": "tests", "more_test.go": "more",
		"solution.go": "SECRET", "meta.yaml": "id: x", "prompt.md": "p",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return deck.Card{ID: "c", DirPath: dir, EntryFile: "kata.go", StubCode: "stub", Solution: "SECRET"}
}

func newManager(t *testing.T) (Manager, string) {
	t.Helper()
	root := t.TempDir()
	m, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	return m, root
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestPrepareNeverCopiesSolution(t *testing.T) {
	m, root := newManager(t)
	ws, err := m.Prepare(card(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(ws.SessionID) != 32 || ws.Dir != filepath.Join(root, ws.SessionID) || ws.CardID != "c" || ws.EntryFile != "kata.go" {
		t.Fatalf("workspace = %+v", ws)
	}
	want := []string{"go.mod", "kata.go", "kata_test.go", "more_test.go"}
	if got := names(t, ws.Dir); !slices.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
	info, err := os.Stat(filepath.Join(ws.Dir, "kata_test.go"))
	if err != nil || info.Mode().Perm() != 0o444 {
		t.Fatalf("test file mode = %v %v", info.Mode(), err)
	}
	other, err := m.Prepare(card(t))
	if err != nil || other.SessionID == ws.SessionID {
		t.Fatalf("second workspace: %+v %v", other, err)
	}
}

func TestPrepareRejectsBadCard(t *testing.T) {
	m, root := newManager(t)
	for _, entry := range []string{"", "solution.go", "../x.go", "a_test.go"} {
		c := card(t)
		c.EntryFile = entry
		if _, err := m.Prepare(c); err == nil {
			t.Errorf("entry %q accepted", entry)
		}
	}
	c := card(t)
	c.DirPath = filepath.Join(c.DirPath, "missing")
	if _, err := m.Prepare(c); err == nil {
		t.Error("missing card directory accepted")
	}
	if left := names(t, root); len(left) != 0 {
		t.Errorf("leftovers: %v", left)
	}
}

func TestWriteAndReadCode(t *testing.T) {
	m, _ := newManager(t)
	ws, err := m.Prepare(card(t))
	if err != nil {
		t.Fatal(err)
	}
	if code, err := m.ReadCode(ws); err != nil || code != "stub" {
		t.Fatalf("read = %q %v", code, err)
	}
	// A symlink planted by exercise code must be replaced, not followed.
	outside := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(ws.Dir, "kata.go")
	if err := os.Remove(entry); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, entry); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ReadCode(ws); err == nil {
		t.Fatal("read followed a symlink")
	}
	// A pipe must be refused without blocking.
	if err := os.Remove(entry); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(entry, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ReadCode(ws); err == nil {
		t.Fatal("read accepted a pipe")
	}
	if err := m.WriteCode(ws, "new"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(outside); string(b) != "keep" {
		t.Fatalf("victim = %q", b)
	}
	if code, err := m.ReadCode(ws); err != nil || code != "new" {
		t.Fatalf("read = %q %v", code, err)
	}
	if got := names(t, ws.Dir); len(got) != 4 {
		t.Fatalf("temp file left: %v", got)
	}
}

func TestWriteCodeStaysInside(t *testing.T) {
	m, root := newManager(t)
	ws, err := m.Prepare(card(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Workspace{
		{SessionID: ws.SessionID, Dir: ws.Dir, EntryFile: "../escape.go"},
		{SessionID: ws.SessionID, Dir: root, EntryFile: "escape.go"},
		{SessionID: "..", Dir: filepath.Dir(root), EntryFile: "escape.go"},
	} {
		if err := m.WriteCode(bad, "x"); err == nil {
			t.Errorf("write accepted: %+v", bad)
		}
		if _, err := m.ReadCode(bad); err == nil {
			t.Errorf("read accepted: %+v", bad)
		}
	}
	if err := m.Cleanup(Workspace{Dir: root}); err == nil {
		t.Error("cleanup of the root accepted")
	}
}

func TestCleanupIsIdempotent(t *testing.T) {
	m, root := newManager(t)
	ws, err := m.Prepare(card(t))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := m.Cleanup(ws); err != nil {
			t.Fatal(err)
		}
	}
	if left := names(t, root); len(left) != 0 {
		t.Fatalf("left: %v", left)
	}
}

// Only session directories are removed, so a mistyped --work cannot wipe a
// directory holding something else.
func TestNewRemovesOnlyLeftoverSessions(t *testing.T) {
	root := t.TempDir()
	leftover := filepath.Join(root, "0123456789abcdef0123456789abcdef")
	for _, dir := range []string{leftover, filepath.Join(root, "precious")} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(root); err != nil {
		t.Fatal(err)
	}
	if got := names(t, root); !slices.Equal(got, []string{"notes.txt", "precious"}) {
		t.Fatalf("root = %v", got)
	}
	if _, err := New(filepath.Join(root, "fresh")); err != nil {
		t.Fatalf("missing root: %v", err)
	}
}
