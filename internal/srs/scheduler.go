package srs

import "time"

// EvaluateGrade derives the grade from attempt telemetry.
func EvaluateGrade(in AttemptInput) Grade {
	// TODO(val): rules table in docs/hld.md §3.4.
	panic("srs.EvaluateGrade: not implemented")
}

// ScheduleSM2 computes the next state of a card. rnd returns a value in [0, 1).
func ScheduleSM2(st CardState, g Grade, now time.Time, rnd func() float64) CardState {
	// TODO(val): SM-2 table in docs/hld.md §3.4.
	panic("srs.ScheduleSM2: not implemented")
}
