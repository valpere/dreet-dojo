package deck

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodMod = "module kata\n\ngo 1.26\n"

// writeCard creates <root>/d1/<dir> with all required files; files overrides
// content, and an empty override removes the file.
func writeCard(t *testing.T, root, dir, meta string, files map[string]string) {
	t.Helper()
	all := map[string]string{
		"meta.yaml":    meta,
		"prompt.md":    "Do it.\n",
		"go.mod":       goodMod,
		"kata.go":      "package kata\n// TODO\n",
		"kata_test.go": "package kata\n",
		"solution.go":  "package kata\n",
	}
	for k, v := range files {
		all[k] = v
	}
	path := filepath.Join(root, "d1", dir)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range all {
		if content == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(path, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func meta(id, extra string) string {
	return "id: " + id + "\nlang: go\ntitle: T\nformat: cloze\ntarget_sec: 60\n" + extra
}

func TestLoadAllValidCard(t *testing.T) {
	root := t.TempDir()
	writeCard(t, root, "a", meta("go-01", "order: 2\ntags: [x]\nhints: [h1, h2]\n"), nil)
	l := NewLoader()
	cards, err := l.LoadAll(root)
	if err != nil || len(cards) != 1 {
		t.Fatalf("cards=%d err=%v", len(cards), err)
	}
	c, ok := l.Get("go-01")
	if !ok || c.DeckID != "d1" || c.EntryFile != "kata.go" || c.SortOrder != 2 ||
		len(c.Hints) != 2 || c.PromptMD != "Do it.\n" || c.Solution == "" || c.StubCode == "" ||
		!filepath.IsAbs(c.DirPath) {
		t.Fatalf("unexpected card: %+v", c)
	}
}

func TestLoadAllRejects(t *testing.T) {
	tests := []struct {
		name  string
		meta  string
		files map[string]string
		want  string
	}{
		{"missing solution", meta("c", ""), map[string]string{"solution.go": ""}, "solution.go"},
		{"missing tests", meta("c", ""), map[string]string{"kata_test.go": ""}, "_test.go"},
		{"no id", "lang: go\ntitle: T\nformat: cloze\ntarget_sec: 1\n", nil, "id"},
		{"bad format", "id: c\nlang: go\ntitle: T\nformat: nope\ntarget_sec: 1\n", nil, "format"},
		{"zero target", "id: c\nlang: go\ntitle: T\nformat: cloze\ntarget_sec: 0\n", nil, "target_sec"},
		{"entry traversal", meta("c", "entry_file: ../x.go\n"), nil, "entry_file"},
		{"entry solution", meta("c", "entry_file: solution.go\n"), nil, "entry_file"},
		{"entry test", meta("c", "entry_file: a_test.go\n"), nil, "entry_file"},
		{"require", meta("c", ""), map[string]string{"go.mod": goodMod + "require x v1.0.0\n"}, "go.mod"},
		{"toolchain", meta("c", ""), map[string]string{"go.mod": goodMod + "toolchain go1.26.1\n"}, "go.mod"},
		{"old go", meta("c", ""), map[string]string{"go.mod": "module kata\ngo 1.25\n"}, "go.mod"},
		{"wrong module", meta("c", ""), map[string]string{"go.mod": "module other\ngo 1.26\n"}, "go.mod"},
		{"missing prereq", meta("c", "prereq: nope\n"), nil, "prereq"},
		{"self cycle", meta("c", "prereq: c\n"), nil, "cycle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeCard(t, root, "a", tt.meta, tt.files)
			cards, err := NewLoader().LoadAll(root)
			if len(cards) != 0 || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("cards=%d err=%v, want error mentioning %q", len(cards), err, tt.want)
			}
		})
	}
}

func TestLoadAllKeepsValidCardsAndCascades(t *testing.T) {
	root := t.TempDir()
	writeCard(t, root, "ok", meta("ok", ""), nil)
	writeCard(t, root, "dup1", meta("dup", ""), nil)
	writeCard(t, root, "dup2", meta("dup", ""), nil)
	writeCard(t, root, "child", meta("child", "prereq: dup\n"), nil)
	writeCard(t, root, "x", meta("x", "prereq: y\n"), nil)
	writeCard(t, root, "y", meta("y", "prereq: x\n"), nil)
	cards, err := NewLoader().LoadAll(root)
	if len(cards) != 1 || cards[0].ID != "ok" || err == nil {
		t.Fatalf("cards=%+v err=%v", cards, err)
	}
}

func TestLoadAllUnreadableRootKeepsIndex(t *testing.T) {
	root := t.TempDir()
	writeCard(t, root, "a", meta("a", ""), nil)
	l := NewLoader()
	if _, err := l.LoadAll(root); err != nil {
		t.Fatal(err)
	}
	if _, err := l.LoadAll(filepath.Join(root, "missing")); !errors.Is(err, ErrRootUnreadable) {
		t.Fatalf("err=%v", err)
	}
	if _, ok := l.Get("a"); !ok {
		t.Fatal("index was dropped")
	}
}

func TestLoadAllUnreadableDeckSkipsOnlyThatDeck(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := t.TempDir()
	writeCard(t, root, "a", meta("a", ""), nil)
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	cards, err := NewLoader().LoadAll(root)
	if len(cards) != 1 || err == nil || errors.Is(err, ErrRootUnreadable) {
		t.Fatalf("cards=%d err=%v", len(cards), err)
	}
}

func TestLoadAllDropsWholeBrokenChain(t *testing.T) {
	root := t.TempDir()
	writeCard(t, root, "a", meta("a", "prereq: b\n"), nil)
	writeCard(t, root, "b", meta("b", "prereq: c\n"), nil)
	writeCard(t, root, "c", meta("c", "prereq: nope\n"), nil)
	if cards, _ := NewLoader().LoadAll(root); len(cards) != 0 {
		t.Fatalf("cards=%+v", cards)
	}
}

func TestLoadAllNamesFirstDirOfEveryDuplicate(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"one", "two", "three"} {
		writeCard(t, root, dir, meta("dup", ""), nil)
	}
	_, err := NewLoader().LoadAll(root)
	if err == nil || strings.Contains(err.Error(), "(also )") {
		t.Fatalf("err=%v", err)
	}
}
