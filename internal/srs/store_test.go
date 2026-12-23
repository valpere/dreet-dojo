package srs

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

var ctx = context.Background()

var cards = []DeckCardMeta{
	{CardID: "a", DeckID: "d", SortOrder: 1, Tags: []string{"slices"}},
	{CardID: "b", DeckID: "d", SortOrder: 2, Tags: []string{"maps", "slices"}},
	{CardID: "child", DeckID: "d", PrereqID: "b", SortOrder: 3},
	{CardID: "e", DeckID: "d", SortOrder: 4},
	{CardID: "f", DeckID: "d", SortOrder: 5},
}

func openStore(t *testing.T, path string) Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newStore(t *testing.T) Store {
	t.Helper()
	s := openStore(t, filepath.Join(t.TempDir(), "dreet.db"))
	if err := s.SyncCards(ctx, cards); err != nil {
		t.Fatal(err)
	}
	return s
}

func wantNext(t *testing.T, s Store, at time.Time, opts NextOptions, id string) {
	t.Helper()
	st, err := s.NextDue(ctx, at, opts)
	if id == "" {
		if !errors.Is(err, ErrNoCardsDue) {
			t.Fatalf("next = %+v %v, want no cards", st, err)
		}
		return
	}
	if err != nil || st.CardID != id {
		t.Fatalf("next = %+v %v, want %s", st, err, id)
	}
}

// attempt finishes a card at "at"; hints pick the grade (0: Easy, 1: Hard, 2: Again).
func attempt(t *testing.T, s Store, id string, at time.Time, hints int, passed bool) (CardState, Grade) {
	t.Helper()
	st, g, err := s.RecordAttempt(ctx, AttemptInput{
		CardID: id, StartedAt: at.Add(-10 * time.Second), FinishedAt: at, TargetSec: 100,
		HintsUsed: hints, Passed: passed,
	})
	if err != nil {
		t.Fatal(err)
	}
	return st, g
}

func TestNewCardsFollowOrderAndDailyLimit(t *testing.T) {
	s := newStore(t)
	opts := NextOptions{NewPerDay: 2}
	wantNext(t, s, now, opts, "a")
	st, g := attempt(t, s, "a", now, 0, true)
	if g != GradeEasy || st.Reps != 1 || st.DeckID != "d" || st.EaseFactor != 2.65 || st.DueAt.Before(now) {
		t.Fatalf("state = %+v grade = %d", st, g)
	}
	wantNext(t, s, now, opts, "b")
	attempt(t, s, "b", now, 0, true)
	wantNext(t, s, now, opts, "") // the limit of two is used up
	// The day changes at 00:00 UTC, whatever the zone of the clock.
	wantNext(t, s, time.Date(2026, 3, 10, 23, 59, 59, 0, time.UTC), opts, "")
	wantNext(t, s, time.Date(2026, 3, 11, 3, 0, 0, 0, time.FixedZone("", 3*3600)), opts, "child")
}

func TestPrerequisiteNeedsAPass(t *testing.T) {
	s := newStore(t)
	opts := NextOptions{NewPerDay: 10}
	attempt(t, s, "a", now, 0, true)
	attempt(t, s, "b", now, 0, false)
	wantNext(t, s, now, opts, "e") // child is locked by the giveup
	// A pass graded Again resets reps but still unlocks the child.
	later := now.Add(48 * time.Hour)
	wantNext(t, s, later, opts, "b")
	st, g := attempt(t, s, "b", later, 2, true)
	if g != GradeAgain || st.Reps != 0 || st.Lapses != 2 {
		t.Fatalf("state = %+v grade = %d", st, g)
	}
	wantNext(t, s, later, opts, "child")
}

func TestReviewsComeFirstByDayThenEase(t *testing.T) {
	s := newStore(t)
	evening := time.Date(2026, 3, 9, 20, 0, 0, 0, time.UTC)
	attempt(t, s, "a", evening, 2, true) // due 10.03 20:00
	wantNext(t, s, time.Date(2026, 3, 10, 6, 0, 0, 0, time.UTC), NextOptions{NewPerDay: 3}, "a")
	wantNext(t, s, evening, NextOptions{NewPerDay: 3}, "b") // not yet due
	// Equal due dates: the lower ease factor wins.
	attempt(t, s, "e", evening, 1, true)
	attempt(t, s, "a", evening, 1, true)
	day := time.Date(2026, 3, 10, 6, 0, 0, 0, time.UTC)
	st, err := s.NextDue(ctx, day, NextOptions{})
	if err != nil || st.CardID != "a" {
		t.Fatalf("next = %+v %v", st, err)
	}
}

func TestPracticeAhead(t *testing.T) {
	s := newStore(t)
	wantNext(t, s, now, NextOptions{Ahead: true}, "")
	attempt(t, s, "a", now, 0, true) // ~4 days
	attempt(t, s, "b", now, 2, true) // 1 day
	wantNext(t, s, now, NextOptions{}, "")
	wantNext(t, s, now, NextOptions{Ahead: true}, "b")
}

func TestSyncKeepsScheduleAndHidesRemovedCards(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub dir?#%", "dreet.db")
	s := openStore(t, path)
	if err := s.SyncCards(ctx, cards); err != nil {
		t.Fatal(err)
	}
	attempt(t, s, "a", now, 0, true)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openStore(t, path) // REQ-AC-5: the history survives a restart
	wantNext(t, s, now, NextOptions{NewPerDay: 3}, "b")
	week := now.Add(7 * 24 * time.Hour)
	wantNext(t, s, week, NextOptions{}, "a")

	if err := s.SyncCards(ctx, cards[1:]); err != nil {
		t.Fatal(err)
	}
	wantNext(t, s, week, NextOptions{}, "")
	if err := s.SyncCards(ctx, []DeckCardMeta{{CardID: "a", DeckID: "moved"}}); err != nil {
		t.Fatal(err)
	}
	st, err := s.NextDue(ctx, week, NextOptions{})
	if err != nil || st.DeckID != "moved" || st.Reps != 1 || st.EaseFactor != 2.65 {
		t.Fatalf("after resync: %+v %v", st, err)
	}
}

func TestRecordAttemptRejectsUnknownCard(t *testing.T) {
	s := newStore(t)
	if _, _, err := s.RecordAttempt(ctx, AttemptInput{CardID: "nope", StartedAt: now, FinishedAt: now}); err == nil {
		t.Fatal("unknown card accepted")
	}
	stats, err := s.Stats(ctx, now, 3)
	if err != nil || stats.ReviewedToday != 0 {
		t.Fatalf("stats = %+v %v", stats, err)
	}
}

func TestStats(t *testing.T) {
	s := newStore(t)
	empty, err := s.Stats(ctx, now, 3)
	if err != nil || empty.DueToday != 3 || empty.CleanCompileRate != 0 || len(empty.WeakTags) != 0 {
		t.Fatalf("empty = %+v %v", empty, err)
	}
	attempt(t, s, "a", now.Add(-40*24*time.Hour), 2, false) // outside the window, due long ago
	attempt(t, s, "a", now, 0, true)                        // Easy
	if _, _, err := s.RecordAttempt(ctx, AttemptInput{
		CardID: "b", StartedAt: now, FinishedAt: now.Add(time.Second), TargetSec: 100, CompileErrors: 3, Passed: true,
	}); err != nil {
		t.Fatal(err)
	}
	stats, err := s.Stats(ctx, now.Add(time.Minute), 3)
	if err != nil {
		t.Fatal(err)
	}
	// One new card was started today (b): two of e, f, child remain within the limit.
	if stats.DueToday != 2 || stats.ReviewedToday != 2 || stats.CleanCompileRate != 0.5 {
		t.Fatalf("stats = %+v", stats)
	}
	want := []TagStat{{Tag: "maps", AvgGrade: 2, Attempts: 1}, {Tag: "slices", AvgGrade: 3, Attempts: 2}}
	if len(stats.WeakTags) != 2 || stats.WeakTags[0] != want[0] || stats.WeakTags[1] != want[1] {
		t.Fatalf("tags = %+v", stats.WeakTags)
	}
	if low, err := s.Stats(ctx, now.Add(time.Minute), 0); err != nil || low.DueToday != 0 {
		t.Fatalf("limit below new_today: %+v %v", low, err)
	}
}
