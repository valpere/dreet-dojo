package deck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

const (
	defaultEntry = "kata.go"
	solutionFile = "solution.go"
)

type metaFile struct {
	ID        string   `yaml:"id"`
	Lang      string   `yaml:"lang"`
	Title     string   `yaml:"title"`
	Format    Format   `yaml:"format"`
	Prereq    string   `yaml:"prereq"`
	Order     int      `yaml:"order"`
	TargetSec int      `yaml:"target_sec"`
	Tags      []string `yaml:"tags"`
	EntryFile string   `yaml:"entry_file"`
	Hints     []string `yaml:"hints"`
}

// FSLoader is the filesystem Loader. It is safe for concurrent use.
type FSLoader struct {
	mu    sync.RWMutex
	index map[string]Card
}

// NewLoader returns an empty loader.
func NewLoader() *FSLoader { return &FSLoader{} }

// Get returns a card from the last successful load.
func (l *FSLoader) Get(cardID string) (Card, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	c, ok := l.index[cardID]
	return c, ok
}

// LoadAll applies the structural rules of docs/hld.md §2.3 (rule 6 belongs to
// cmd/dreet). If the root is unreadable the previous index is kept.
func (l *FSLoader) LoadAll(rootDir string) ([]Card, error) {
	root, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRootUnreadable, err)
	}
	dirs, errs, err := cardDirs(root)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRootUnreadable, err)
	}

	index := map[string]Card{}
	firstDir := map[string]string{}
	for _, dir := range dirs {
		c, err := loadCard(dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		if first, ok := firstDir[c.ID]; ok {
			errs = append(errs, fmt.Errorf("%s: duplicate id %q (also %s)", dir, c.ID, first))
			delete(index, c.ID)
			continue
		}
		index[c.ID], firstDir[c.ID] = c, dir
	}
	errs = append(errs, pruneBrokenChains(index)...)

	cards := make([]Card, 0, len(index))
	for _, c := range index {
		cards = append(cards, c)
	}
	slices.SortFunc(cards, func(a, b Card) int {
		if n := strings.Compare(a.DeckID, b.DeckID); n != 0 {
			return n
		}
		if n := a.SortOrder - b.SortOrder; n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})

	l.mu.Lock()
	l.index = index
	l.mu.Unlock()
	return cards, errors.Join(errs...)
}

// cardDirs lists <root>/<deck>/<card> directories that hold a meta.yaml. A deck
// that cannot be read is reported in skipped; only the root itself is fatal.
func cardDirs(root string) (dirs []string, skipped []error, err error) {
	decks, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range decks {
		if !d.IsDir() {
			continue
		}
		cards, err := os.ReadDir(filepath.Join(root, d.Name()))
		if err != nil {
			skipped = append(skipped, fmt.Errorf("deck %s: %w", d.Name(), err))
			continue
		}
		for _, c := range cards {
			dir := filepath.Join(root, d.Name(), c.Name())
			if _, err := os.Stat(filepath.Join(dir, "meta.yaml")); c.IsDir() && err == nil {
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs, skipped, nil
}

// pruneBrokenChains removes cards whose prereq chain is missing or cyclic.
func pruneBrokenChains(index map[string]Card) []error {
	var errs []error
	broken := []string{}
	for id, c := range index {
		seen := map[string]bool{id: true}
		for p := c.PrereqID; p != ""; {
			parent, ok := index[p]
			if !ok {
				errs = append(errs, fmt.Errorf("%s: prereq %q is missing or invalid", c.DirPath, p))
				broken = append(broken, id)
				break
			}
			if seen[p] {
				errs = append(errs, fmt.Errorf("%s: prereq cycle through %q", c.DirPath, p))
				broken = append(broken, id)
				break
			}
			seen[p] = true
			p = parent.PrereqID
		}
	}
	for _, id := range broken {
		delete(index, id)
	}
	return errs
}

func loadCard(dir string) (Card, error) {
	var m metaFile
	raw, err := os.ReadFile(filepath.Join(dir, "meta.yaml"))
	if err != nil {
		return Card{}, err
	}
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return Card{}, fmt.Errorf("meta.yaml: %w", err)
	}
	if m.EntryFile == "" {
		m.EntryFile = defaultEntry
	}
	if err := checkMeta(m); err != nil {
		return Card{}, fmt.Errorf("meta.yaml: %w", err)
	}

	files := map[string]string{}
	for _, name := range []string{"prompt.md", "go.mod", m.EntryFile, solutionFile} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return Card{}, fmt.Errorf("required file %s: %w", name, err)
		}
		files[name] = string(b)
	}
	tests, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil || len(tests) == 0 {
		return Card{}, errors.New("no *_test.go file")
	}
	if err := checkGoMod(files["go.mod"]); err != nil {
		return Card{}, fmt.Errorf("go.mod: %w", err)
	}

	return Card{
		ID: m.ID, DeckID: filepath.Base(filepath.Dir(dir)), Lang: m.Lang, Title: m.Title,
		Format: m.Format, PrereqID: m.Prereq, SortOrder: m.Order, Tags: m.Tags,
		TargetSec: m.TargetSec, Hints: m.Hints, DirPath: dir, EntryFile: m.EntryFile,
		PromptMD: files["prompt.md"], StubCode: files[m.EntryFile], Solution: files[solutionFile],
	}, nil
}

func checkMeta(m metaFile) error {
	switch {
	case m.ID == "":
		return errors.New("id is required")
	case m.Lang == "":
		return errors.New("lang is required")
	case m.Title == "":
		return errors.New("title is required")
	case m.TargetSec <= 0:
		return errors.New("target_sec must be > 0")
	}
	switch m.Format {
	case FormatCloze, FormatSpec, FormatProgressive, FormatBugfix, FormatSkeleton:
	default:
		return fmt.Errorf("unknown format %q", m.Format)
	}
	e := m.EntryFile
	if !strings.HasSuffix(e, ".go") || strings.ContainsAny(e, `/\`) || strings.Contains(e, "..") ||
		strings.HasSuffix(e, "_test.go") || e == solutionFile {
		return fmt.Errorf("invalid entry_file %q", e)
	}
	return nil
}

// checkGoMod allows only "module kata" and a go directive of 1.26 or newer.
func checkGoMod(src string) error {
	var module, goVersion bool
	for line := range strings.Lines(src) {
		line, _, _ = strings.Cut(line, "//")
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
		case len(f) == 2 && f[0] == "module" && f[1] == "kata":
			module = true
		case len(f) == 2 && f[0] == "go" && atLeast126(f[1]):
			goVersion = true
		default:
			return fmt.Errorf("line %q is not allowed", strings.TrimSpace(line))
		}
	}
	if !module || !goVersion {
		return errors.New("need 'module kata' and a go 1.26+ directive")
	}
	return nil
}

func atLeast126(v string) bool {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return err1 == nil && err2 == nil && (major > 1 || (major == 1 && minor >= 26))
}
