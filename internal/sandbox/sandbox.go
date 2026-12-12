// Package sandbox manages the per-session work directories.
//
// HUMAN-OWNED: the agent only declares contracts and stubs here (docs/hld.md §3.2).
package sandbox

import (
	"errors"

	"dreet-dojo/internal/deck"
)

// ErrNotImplemented marks a stub that is still to be written by hand.
var ErrNotImplemented = errors.New("sandbox: not implemented yet (use --mock)")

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

// New clears leftovers under root and returns a Manager for it.
func New(root string) (Manager, error) {
	// TODO(val): implement.
	return nil, ErrNotImplemented
}
