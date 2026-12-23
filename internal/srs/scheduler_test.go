package srs

import (
	"math"
	"testing"
	"time"
)

var now = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

// REQ-AC-6: every row of the grade table of docs/hld.md §3.4.
func TestEvaluateGrade(t *testing.T) {
	tests := []struct {
		name                  string
		passed                bool
		hints, compile, fails int
		elapsed               time.Duration
		want                  Grade
	}{
		{"giveup", false, 0, 0, 0, time.Second, GradeAgain},
		{"two hints", true, 2, 0, 0, time.Second, GradeAgain},
		{"five compile errors", true, 0, 5, 0, time.Second, GradeAgain},
		{"one hint", true, 1, 0, 0, time.Second, GradeHard},
		{"slow", true, 0, 0, 0, 151 * time.Second, GradeHard},
		{"three compile errors", true, 0, 3, 0, time.Second, GradeHard},
		{"four compile errors", true, 0, 4, 0, time.Second, GradeHard},
		{"four test fails", true, 0, 0, 4, time.Second, GradeHard},
		{"clean and fast", true, 0, 0, 1, 80 * time.Second, GradeEasy},
		{"just over fast", true, 0, 0, 0, 80*time.Second + time.Millisecond, GradeGood},
		{"compile error", true, 0, 1, 0, time.Second, GradeGood},
		{"two test fails", true, 0, 0, 2, time.Second, GradeGood},
		{"limit of good", true, 0, 2, 3, 150 * time.Second, GradeGood},
	}
	for _, tt := range tests {
		got := EvaluateGrade(AttemptInput{
			StartedAt: now, FinishedAt: now.Add(tt.elapsed), TargetSec: 100, Passed: tt.passed,
			HintsUsed: tt.hints, CompileErrors: tt.compile, TestFails: tt.fails,
		})
		if got != tt.want {
			t.Errorf("%s: grade = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// REQ-AC-6: every row of the SM-2 table, with jitter at its neutral value.
func TestScheduleSM2(t *testing.T) {
	neutral := func() float64 { return 0.5 }
	tests := []struct {
		name         string
		g            Grade
		reps         int
		interval, ef float64
		wantReps     int
		wantLapses   int
		wantInterval float64
		wantEF       float64
	}{
		{"again", GradeAgain, 3, 10, 2.5, 0, 1, 1, 2.3},
		{"again at the floor", GradeAgain, 0, 0, 1.4, 0, 1, 1, 1.3},
		{"hard first", GradeHard, 0, 0, 2.5, 1, 0, 1, 2.35},
		{"hard later", GradeHard, 2, 3, 2.5, 3, 0, 3.6, 2.35},
		{"hard never below a day", GradeHard, 1, 0.5, 1.3, 2, 0, 1, 1.3},
		{"good first", GradeGood, 0, 0, 2.5, 1, 0, 1, 2.5},
		{"good second", GradeGood, 1, 1, 2.5, 2, 0, 3, 2.5},
		{"good later", GradeGood, 2, 3, 2.5, 3, 0, 7.5, 2.5},
		{"easy first", GradeEasy, 0, 0, 2.5, 1, 0, 4, 2.65},
		{"easy second", GradeEasy, 1, 4, 2.5, 2, 0, 6, 2.65},
		{"easy later uses the old EF", GradeEasy, 2, 6, 2, 3, 0, 15.6, 2.15},
		{"EF ceiling", GradeEasy, 0, 0, 2.95, 1, 0, 4, 3},
		{"interval ceiling", GradeGood, 5, 50, 2.5, 6, 0, 60, 2.5},
	}
	for _, tt := range tests {
		st := CardState{CardID: "c", DeckID: "d", Reps: tt.reps, IntervalDays: tt.interval, EaseFactor: tt.ef}
		got := ScheduleSM2(st, tt.g, now, neutral)
		if got.CardID != "c" || got.DeckID != "d" || got.Reps != tt.wantReps || got.Lapses != tt.wantLapses ||
			!near(got.IntervalDays, tt.wantInterval) || !near(got.EaseFactor, tt.wantEF) {
			t.Errorf("%s: %+v", tt.name, got)
		}
		if want := now.Add(time.Duration(got.IntervalDays * float64(24*time.Hour))); !got.DueAt.Equal(want) {
			t.Errorf("%s: due %s, want %s", tt.name, got.DueAt, want)
		}
	}
}

func TestScheduleJitter(t *testing.T) {
	run := func(reps int, interval float64, g Grade, r float64) float64 {
		st := CardState{Reps: reps, IntervalDays: interval, EaseFactor: 2.5}
		return ScheduleSM2(st, g, now, func() float64 { return r }).IntervalDays
	}
	if got := run(0, 0, GradeEasy, 0); !near(got, 3.8) {
		t.Errorf("low jitter: %v", got)
	}
	if got := run(0, 0, GradeEasy, 0.9999999999); got <= 4.19 || got > 4.2 {
		t.Errorf("high jitter: %v", got)
	}
	if got := run(1, 1, GradeGood, 0); !near(got, 3) {
		t.Errorf("no jitter below 4 days: %v", got)
	}
	// The ceiling applies after the jitter.
	if got := run(5, 50, GradeGood, 0.999); !near(got, 60) {
		t.Errorf("ceiling: %v", got)
	}
}
