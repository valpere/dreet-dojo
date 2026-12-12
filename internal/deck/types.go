// Package deck loads and validates exercise cards from disk.
package deck

import "errors"

// ErrRootUnreadable means the decks directory itself could not be read, as
// opposed to single cards being invalid.
var ErrRootUnreadable = errors.New("deck: cannot read decks directory")

// Format is the exercise type.
type Format string

// Exercise formats.
const (
	FormatCloze       Format = "cloze"
	FormatSpec        Format = "spec"
	FormatProgressive Format = "progressive"
	FormatBugfix      Format = "bugfix"
	FormatSkeleton    Format = "skeleton"
)

// Card is one exercise.
type Card struct {
	ID        string
	DeckID    string
	Lang      string
	Title     string
	Format    Format
	PrereqID  string // "" if none
	SortOrder int
	Tags      []string
	TargetSec int
	Hints     []string
	DirPath   string
	EntryFile string
	PromptMD  string
	StubCode  string
	Solution  string // kept in memory only; never written to /work
}

// Loader reads the deck directory.
type Loader interface {
	// LoadAll re-reads the directory and atomically replaces the index. It
	// returns the valid cards; per-card problems are joined into the error.
	LoadAll(rootDir string) ([]Card, error)
	Get(cardID string) (Card, bool)
}
