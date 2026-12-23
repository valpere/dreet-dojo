package srs

import (
	"cmp"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	_ "modernc.org/sqlite" // the "sqlite" database/sql driver
)

//go:embed schema.sql
var schema string

const (
	statsWindow = 30 * day
	weakTags    = 5

	stateColumns = `card_id, deck_id, reps, lapses, interval_days, ease_factor, due_at`

	// New cards whose prerequisite, if any, was passed at least once.
	newCards = `FROM card_state c
		WHERE active = 1 AND reps = 0 AND lapses = 0 AND due_at = 0
		AND (prereq_card_id IS NULL OR EXISTS
			(SELECT 1 FROM attempts WHERE card_id = c.prereq_card_id AND status = 'pass'))`

	// Cards attempted for the first time since the given moment.
	startedSince = `SELECT COUNT(*) FROM
		(SELECT card_id FROM attempts GROUP BY card_id HAVING MIN(finished_at) >= ?)`
)

type store struct {
	db  *sql.DB
	rnd func() float64
}

// querier is satisfied by *sql.DB and *sql.Tx.
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Open opens or creates the database at path.
func Open(path string) (Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: abs, RawQuery: url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(1)"},
		"_txlock": {"immediate"},
	}.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	// One user, one writer: a single connection rules out SQLITE_BUSY in-process.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", abs, err), db.Close())
	}
	return &store{db: db, rnd: rand.Float64}, nil
}

// Close closes the database.
func (s *store) Close() error { return s.db.Close() }

func (s *store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // a no-op after Commit
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// SyncCards updates the metadata of cards and hides the ones that are gone.
func (s *store) SyncCards(ctx context.Context, cards []DeckCardMeta) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE card_state SET active = 0`); err != nil {
			return err
		}
		for _, c := range cards {
			tags, err := json.Marshal(c.Tags)
			if err != nil {
				return err
			}
			prereq := sql.NullString{String: c.PrereqID, Valid: c.PrereqID != ""}
			if _, err := tx.ExecContext(ctx, `INSERT INTO card_state
				(card_id, deck_id, prereq_card_id, sort_order, tags_json) VALUES (?, ?, ?, ?, ?)
				ON CONFLICT(card_id) DO UPDATE SET deck_id = excluded.deck_id,
				prereq_card_id = excluded.prereq_card_id, sort_order = excluded.sort_order,
				tags_json = excluded.tags_json, active = 1`,
				c.CardID, c.DeckID, prereq, c.SortOrder, string(tags)); err != nil {
				return fmt.Errorf("sync card %s: %w", c.CardID, err)
			}
		}
		return nil
	})
}

func scanState(row *sql.Row) (CardState, error) {
	var st CardState
	var due int64
	err := row.Scan(&st.CardID, &st.DeckID, &st.Reps, &st.Lapses, &st.IntervalDays, &st.EaseFactor, &due)
	if due != 0 {
		st.DueAt = time.Unix(due, 0).UTC()
	}
	return st, err
}

func count(ctx context.Context, q querier, query string, args ...any) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}

// days returns the start of the UTC day of now and of the next one.
func days(now time.Time) (today, tomorrow int64) {
	start := now.UTC().Truncate(day)
	return start.Unix(), start.Add(day).Unix()
}

// NextDue picks a review, then a new card, then with Ahead the earliest review.
func (s *store) NextDue(ctx context.Context, now time.Time, opts NextOptions) (CardState, error) {
	today, tomorrow := days(now)
	st, err := scanState(s.db.QueryRowContext(ctx, `SELECT `+stateColumns+` FROM card_state
		WHERE active = 1 AND due_at > 0 AND due_at < ? ORDER BY due_at, ease_factor LIMIT 1`, tomorrow))
	if !errors.Is(err, sql.ErrNoRows) {
		return st, err
	}
	started, err := count(ctx, s.db, startedSince, today)
	if err != nil {
		return CardState{}, err
	}
	if started < opts.NewPerDay {
		st, err = scanState(s.db.QueryRowContext(ctx,
			`SELECT `+stateColumns+` `+newCards+` ORDER BY deck_id, sort_order, card_id LIMIT 1`))
		if !errors.Is(err, sql.ErrNoRows) {
			return st, err
		}
	}
	if opts.Ahead {
		st, err = scanState(s.db.QueryRowContext(ctx, `SELECT `+stateColumns+` FROM card_state
			WHERE active = 1 AND due_at >= ? ORDER BY due_at, ease_factor LIMIT 1`, tomorrow))
		if !errors.Is(err, sql.ErrNoRows) {
			return st, err
		}
	}
	return CardState{}, ErrNoCardsDue
}

// RecordAttempt grades the attempt and reschedules the card in one transaction.
func (s *store) RecordAttempt(ctx context.Context, in AttemptInput) (CardState, Grade, error) {
	grade := EvaluateGrade(in)
	status := "giveup"
	if in.Passed {
		status = "pass"
	}
	var next CardState
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		st, err := scanState(tx.QueryRowContext(ctx,
			`SELECT `+stateColumns+` FROM card_state WHERE card_id = ?`, in.CardID))
		if err != nil {
			return fmt.Errorf("card %s: %w", in.CardID, err)
		}
		next = ScheduleSM2(st, grade, in.FinishedAt, s.rnd)
		if _, err := tx.ExecContext(ctx, `INSERT INTO attempts (card_id, started_at, finished_at,
			elapsed_sec, target_sec, compile_errors, test_fails, hints_used, status, grade)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			in.CardID, in.StartedAt.Unix(), in.FinishedAt.Unix(),
			int64(in.FinishedAt.Sub(in.StartedAt)/time.Second), in.TargetSec,
			in.CompileErrors, in.TestFails, in.HintsUsed, status, grade); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE card_state SET reps = ?, lapses = ?, interval_days = ?,
			ease_factor = ?, due_at = ?, last_reviewed_at = ? WHERE card_id = ?`,
			next.Reps, next.Lapses, next.IntervalDays, next.EaseFactor,
			next.DueAt.Unix(), in.FinishedAt.Unix(), in.CardID)
		return err
	})
	if err != nil {
		return CardState{}, 0, fmt.Errorf("record attempt: %w", err)
	}
	return next, grade, nil
}

// Stats summarises today and the attempts of the last 30 days.
func (s *store) Stats(ctx context.Context, now time.Time, newPerDay int) (Stats, error) {
	today, tomorrow := days(now)
	var out Stats
	var due, fresh, started int
	for _, q := range []struct {
		dst   *int
		query string
		args  []any
	}{
		{&due, `SELECT COUNT(*) FROM card_state WHERE active = 1 AND due_at > 0 AND due_at < ?`, []any{tomorrow}},
		{&fresh, `SELECT COUNT(*) ` + newCards, nil},
		{&started, startedSince, []any{today}},
		{&out.ReviewedToday, `SELECT COUNT(DISTINCT a.card_id) FROM attempts a
			JOIN card_state c USING (card_id) WHERE c.active = 1 AND a.finished_at >= ?`, []any{today}},
	} {
		n, err := count(ctx, s.db, q.query, q.args...)
		if err != nil {
			return Stats{}, err
		}
		*q.dst = n
	}
	out.DueToday = due + max(0, min(newPerDay-started, fresh))
	if err := s.window(ctx, now.Add(-statsWindow).Unix(), &out); err != nil {
		return Stats{}, err
	}
	return out, nil
}

func (s *store) window(ctx context.Context, since int64, out *Stats) (err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.compile_errors, a.grade, c.tags_json
		FROM attempts a JOIN card_state c USING (card_id)
		WHERE c.active = 1 AND a.finished_at >= ?`, since)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	var total, clean int
	sums := map[string]*TagStat{}
	for rows.Next() {
		var compileErrors, grade int
		var raw string
		if err := rows.Scan(&compileErrors, &grade, &raw); err != nil {
			return err
		}
		var tags []string
		if err := json.Unmarshal([]byte(raw), &tags); err != nil {
			return err
		}
		total++
		if compileErrors == 0 {
			clean++
		}
		for _, tag := range tags {
			if sums[tag] == nil {
				sums[tag] = &TagStat{Tag: tag}
			}
			sums[tag].AvgGrade += float64(grade)
			sums[tag].Attempts++
		}
	}
	if total > 0 {
		out.CleanCompileRate = float64(clean) / float64(total)
	}
	for _, t := range sums {
		t.AvgGrade /= float64(t.Attempts)
		out.WeakTags = append(out.WeakTags, *t)
	}
	slices.SortFunc(out.WeakTags, func(a, b TagStat) int {
		return cmp.Or(cmp.Compare(a.AvgGrade, b.AvgGrade), cmp.Compare(a.Tag, b.Tag))
	})
	out.WeakTags = out.WeakTags[:min(weakTags, len(out.WeakTags))]
	return rows.Err()
}
