// Package runner checks a sandbox with the real toolchain of a language
// (docs/hld.md §3.3).
package runner

import (
	"context"
	"maps"
	"slices"
	"time"
)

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

type registry map[string]Runner

// NewDefaultRegistry returns the registry with all supported runners.
func NewDefaultRegistry() (Registry, error) {
	g := NewGoRunner()
	return registry{g.Lang(): g}, nil
}

// Get finds the runner of lang.
func (r registry) Get(lang string) (Runner, bool) {
	run, ok := r[lang]
	return run, ok
}

// Langs lists the supported languages in order.
func (r registry) Langs() []string { return slices.Sorted(maps.Keys(r)) }
