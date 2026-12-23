// Package sandbox manages the per-session work directories (docs/hld.md §3.2).
package sandbox

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"dreet-dojo/internal/deck"
)

const (
	solutionFile = "solution.go"
	idBytes      = 16
	testMode     = 0o444
	codeMode     = 0o644
	dirMode      = 0o700
)

var (
	errOutside = errors.New("sandbox: path outside of the workspace")
	errEntry   = errors.New("sandbox: invalid entry file")

	sessionName = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// Workspace is one session directory.
type Workspace struct {
	SessionID string // 128 bits from crypto/rand, hex
	CardID    string
	Dir       string // /work/<session_id>
	EntryFile string
}

// Manager prepares and cleans session directories. solution.go never gets there.
type Manager interface {
	Prepare(card deck.Card) (Workspace, error)
	WriteCode(ws Workspace, code string) error
	ReadCode(ws Workspace) (string, error)
	Cleanup(ws Workspace) error
}

type manager struct {
	root string
}

// New removes leftover session directories under root and returns a Manager.
func New(root string) (Manager, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, dirMode); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() && sessionName.MatchString(e.Name()) {
			if err := os.RemoveAll(filepath.Join(abs, e.Name())); err != nil {
				return nil, err
			}
		}
	}
	return manager{root: abs}, nil
}

// Prepare creates a directory holding go.mod, the stub and the tests.
func (m manager) Prepare(card deck.Card) (Workspace, error) {
	entry := card.EntryFile
	if entry != filepath.Base(entry) || !strings.HasSuffix(entry, ".go") ||
		strings.HasSuffix(entry, "_test.go") || entry == solutionFile {
		return Workspace{}, fmt.Errorf("%w: %q", errEntry, entry)
	}
	id := make([]byte, idBytes)
	_, _ = rand.Read(id) // never fails
	ws := Workspace{SessionID: hex.EncodeToString(id), CardID: card.ID, EntryFile: entry}
	ws.Dir = filepath.Join(m.root, ws.SessionID)
	if err := os.Mkdir(ws.Dir, dirMode); err != nil {
		return Workspace{}, err
	}
	if err := fill(ws.Dir, card); err != nil {
		return Workspace{}, errors.Join(err, os.RemoveAll(ws.Dir))
	}
	return ws, nil
}

func fill(dir string, card deck.Card) error {
	tests, err := filepath.Glob(filepath.Join(card.DirPath, "*_test.go"))
	if err != nil {
		return err
	}
	for _, src := range tests {
		if err := copyFile(src, filepath.Join(dir, filepath.Base(src)), testMode); err != nil {
			return err
		}
	}
	if err := copyFile(filepath.Join(card.DirPath, "go.mod"), filepath.Join(dir, "go.mod"), codeMode); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, card.EntryFile), []byte(card.StubCode), codeMode)
}

func copyFile(src, dst string, mode fs.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, mode)
}

// inside checks that ws is a session of this manager.
func (m manager) inside(ws Workspace) error {
	if !sessionName.MatchString(ws.SessionID) || ws.Dir != filepath.Join(m.root, ws.SessionID) {
		return errOutside
	}
	return nil
}

func (m manager) entryPath(ws Workspace) (string, error) {
	if err := m.inside(ws); err != nil {
		return "", err
	}
	path := filepath.Join(ws.Dir, ws.EntryFile)
	if filepath.Dir(path) != ws.Dir {
		return "", errOutside
	}
	return path, nil
}

// WriteCode replaces the entry file atomically.
func (m manager) WriteCode(ws Workspace, code string) (err error) {
	path, err := m.entryPath(ws)
	if err != nil {
		return err
	}
	// The name has no .go suffix, so a leftover would not be compiled.
	tmp, err := os.CreateTemp(ws.Dir, ".write-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmp.Name()))
		}
	}()
	_, werr := tmp.WriteString(code)
	if err := errors.Join(werr, tmp.Chmod(codeMode), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// ReadCode returns the entry file. Anything but a regular file is refused, so
// that a link or pipe left by exercise code is not followed.
func (m manager) ReadCode(ws Workspace) (code string, err error) {
	path, err := m.entryPath(ws)
	if err != nil {
		return "", err
	}
	// The type is checked on the open file, so it cannot be swapped in between.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %s is not a regular file", errEntry, ws.EntryFile)
	}
	b, err := io.ReadAll(f)
	return string(b), err
}

// Cleanup removes the session directory; a missing one is not an error.
func (m manager) Cleanup(ws Workspace) error {
	if err := m.inside(ws); err != nil {
		return err
	}
	return os.RemoveAll(ws.Dir)
}
