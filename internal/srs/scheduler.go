package srs

import (
	"math"
	"time"
)

const (
	minEase      = 1.3
	maxEase      = 3.0
	maxInterval  = 60.0
	jitterFrom   = 4.0
	day          = 24 * time.Hour
	againPenalty = 0.20
	hardPenalty  = 0.15
	easyBonus    = 0.15
)

// EvaluateGrade derives the grade from attempt telemetry; the first matching
// rule of docs/hld.md §3.4 wins.
func EvaluateGrade(in AttemptInput) Grade {
	elapsed := in.FinishedAt.Sub(in.StartedAt).Seconds()
	target := float64(in.TargetSec)
	switch {
	case !in.Passed || in.HintsUsed >= 2 || in.CompileErrors >= 5:
		return GradeAgain
	case in.HintsUsed == 1 || elapsed > 1.5*target || in.CompileErrors >= 3 || in.TestFails >= 4:
		return GradeHard
	case in.CompileErrors == 0 && in.TestFails <= 1 && elapsed <= 0.8*target:
		return GradeEasy
	}
	return GradeGood
}

// ScheduleSM2 computes the next state of a card. rnd returns a value in [0, 1).
func ScheduleSM2(st CardState, g Grade, now time.Time, rnd func() float64) CardState {
	reps, interval, ease := st.Reps, st.IntervalDays, st.EaseFactor
	switch g {
	case GradeAgain:
		st.Reps, st.Lapses = 0, st.Lapses+1
		interval, ease = 1, max(minEase, ease-againPenalty)
	case GradeHard:
		st.Reps++
		if reps == 0 {
			interval = 1
		} else {
			interval = max(1, interval*1.2)
		}
		ease = max(minEase, ease-hardPenalty)
	case GradeGood:
		st.Reps++
		switch reps {
		case 0:
			interval = 1
		case 1:
			interval = 3
		default:
			interval *= ease
		}
	case GradeEasy:
		st.Reps++
		switch reps {
		case 0:
			interval = 4
		case 1:
			interval = 6
		default:
			interval *= ease * 1.3
		}
		ease = min(maxEase, ease+easyBonus)
	}
	if interval >= jitterFrom {
		interval *= 0.95 + 0.1*rnd()
	}
	st.IntervalDays = min(maxInterval, interval)
	// Rounded to a millionth, so that 2.5+0.15 stays 2.65 across many steps.
	st.EaseFactor = math.Round(ease*1e6) / 1e6
	st.DueAt = now.Add(time.Duration(st.IntervalDays * float64(day)))
	return st
}
