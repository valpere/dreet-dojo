// Package session owns the single active attempt and orchestrates the other
// packages. It is transport-agnostic (docs/hld.md §3.5).
package session

import (
	"context"
	"errors"
	"time"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/sandbox"
	"dreet-dojo/internal/srs"
)

// Domain errors.
var (
	ErrNoAttempt         = errors.New("no attempt")
	ErrNoActiveAttempt   = errors.New("no active attempt for this card")
	ErrAttemptInProgress = errors.New("current attempt is not finished")
	ErrSolutionLocked    = errors.New("solution locked until attempt is finished")
	ErrHintsExhausted    = errors.New("no more hints")
)

// Final statuses of an attempt.
const (
	FinalPass   = "pass"
	FinalGiveUp = "giveup"
)

// Attempt is the state of the current exercise.
type Attempt struct {
	Card             deck.Card
	WS               sandbox.Workspace
	State            srs.CardState
	StartedAt        time.Time
	CompileErrors    int
	TestFails        int
	HintsUsed        int
	Finished         bool
	FinalStatus      string
	Grade            int
	NextDays         int
	UnlockedSolution bool
}

// CardView is what a client sees of the current attempt.
type CardView struct {
	ID          string
	Lang        string
	Title       string
	Format      deck.Format
	PromptMD    string
	Code        string
	TargetSec   int
	HintsTotal  int
	HintsUsed   int
	HintsShown  []string
	StartedAt   time.Time
	Finished    bool
	FinalStatus string // only when Finished
	Grade       int    // only when Finished
	NextDays    int    // only when Finished
	State       srs.CardState
}

// RunOutcome is the result of one check; Grade and NextDays are set on pass.
type RunOutcome struct {
	Result   runner.Result
	Grade    int
	NextDays int
}

// HintView is one revealed hint; Index is 1-based.
type HintView struct {
	Index int
	Total int
	Text  string
}

// GiveUpOutcome is the result of giving up.
type GiveUpOutcome struct {
	Grade    int
	NextDays int
}

// DiffView holds both sides of the review.
type DiffView struct {
	UserCode     string
	SolutionCode string
}

// Service is the attempt lifecycle.
type Service interface {
	Current(ctx context.Context) (CardView, error)
	Next(ctx context.Context, ahead bool) (CardView, error)
	Run(ctx context.Context, cardID, code string) (RunOutcome, error)
	Hint(ctx context.Context, cardID string) (HintView, error)
	GiveUp(ctx context.Context, cardID, code string) (GiveUpOutcome, error)
	Diff(ctx context.Context, cardID string) (DiffView, error)
	Stats(ctx context.Context) (srs.Stats, error)
}
