// Package runner checks a sandbox with the real toolchain of a language.
//
// HUMAN-OWNED: the agent only declares contracts and stubs here (docs/hld.md §3.3).
package runner

import (
	"context"
	"errors"
	"time"
)

// ErrNotImplemented marks a stub that is still to be written by hand.
var ErrNotImplemented = errors.New("runner: not implemented yet (use --mock)")

// Status is the outcome of one check.
type Status string

// Check statuses.
const (
	StatusPass         Status = "pass"
	StatusCompileError Status = "compile_error"
	StatusTestFail     Status = "test_fail"
	StatusTimeout      Status = "timeout"
)

// Diagnostic points at a line of a sandbox file.
type Diagnostic struct {
	File     string // relative to workDir
	Line     int    // 1-based
	Col      int    // 1-based; 0 if unknown
	Severity string // "error" | "warning"
	Message  string
}

// Result is what a check produced.
type Result struct {
	Status      Status
	Duration    time.Duration
	Diagnostics []Diagnostic
	RawOutput   string // tail of at most 64 KB
}

// Runner checks code of one language. An error means an infrastructure
// failure; failures of the user's code are a Result.
type Runner interface {
	Lang() string
	Check(ctx context.Context, workDir string) (Result, error)
}

// Registry finds a Runner by card language.
type Registry interface {
	Get(lang string) (Runner, bool)
	Langs() []string
}

// NewDefaultRegistry returns the registry with all supported runners.
func NewDefaultRegistry() (Registry, error) {
	// TODO(val): register GoRunner.
	return nil, ErrNotImplemented
}
