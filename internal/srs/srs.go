// Package srs stores attempts and schedules reviews.
//
// HUMAN-OWNED: the agent only declares contracts and stubs here (docs/hld.md §3.4).
package srs

import (
	"context"
	"errors"
	"time"
)

// Errors returned by the store.
var (
	ErrNoCardsDue     = errors.New("no cards due for review")
	ErrNotImplemented = errors.New("srs: not implemented yet (use --mock)")
)

// Grade is the computed quality of an attempt.
type Grade int

// Grades.
const (
	GradeAgain Grade = 1
	GradeHard  Grade = 2
	GradeGood  Grade = 3
	GradeEasy  Grade = 4
)

// DeckCardMeta is the card metadata synced into the store.
type DeckCardMeta struct {
	CardID    string
	DeckID    string
	PrereqID  string
	SortOrder int
	Tags      []string
}

// AttemptInput is the telemetry of a finished attempt.
type AttemptInput struct {
	CardID        string
	StartedAt     time.Time
	FinishedAt    time.Time
	TargetSec     int
	CompileErrors int
	TestFails     int
	HintsUsed     int
	Passed        bool // false == giveup
}

// CardState is the schedule of one card.
type CardState struct {
	CardID       string
	DeckID       string
	Reps         int
	Lapses       int
	IntervalDays float64
	EaseFactor   float64
	DueAt        time.Time // zero == new
}

// NextOptions tune the queue.
type NextOptions struct {
	Ahead     bool
	NewPerDay int
}

// Stats is the 30-day summary.
type Stats struct {
	DueToday         int
	ReviewedToday    int
	CleanCompileRate float64
	WeakTags         []TagStat
}

// TagStat is the average grade of one tag.
type TagStat struct {
	Tag      string
	AvgGrade float64
	Attempts int
}

// Store persists card state and attempts.
type Store interface {
	SyncCards(ctx context.Context, cards []DeckCardMeta) error
	NextDue(ctx context.Context, now time.Time, opts NextOptions) (CardState, error)
	RecordAttempt(ctx context.Context, in AttemptInput) (CardState, Grade, error)
	Stats(ctx context.Context, now time.Time, newPerDay int) (Stats, error)
	Close() error
}

// Open opens or creates the database at path.
func Open(path string) (Store, error) {
	// TODO(val): implement.
	return nil, ErrNotImplemented
}
