package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/sandbox"
	"dreet-dojo/internal/srs"
)

// Config holds the dependencies of a Manager. A nil Clock means time.Now.
type Config struct {
	Decks     deck.Loader
	Sandbox   sandbox.Manager
	Runners   runner.Registry
	Store     srs.Store
	DecksDir  string
	NewPerDay int
	Clock     func() time.Time
}

// Manager implements Service. All operations are serialised.
type Manager struct {
	cfg Config
	mu  sync.Mutex
	cur *Attempt
}

var _ Service = (*Manager)(nil)

// New returns a Manager without an attempt.
func New(cfg Config) *Manager {
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &Manager{cfg: cfg}
}

// Sync reloads the decks and syncs card metadata into the store. Invalid cards
// are logged and skipped.
func (m *Manager) Sync(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sync(ctx)
}

func (m *Manager) sync(ctx context.Context) error {
	cards, err := m.cfg.Decks.LoadAll(m.cfg.DecksDir)
	if errors.Is(err, deck.ErrRootUnreadable) {
		// Syncing an empty set would deactivate every card.
		return err
	}
	if err != nil {
		slog.Warn("invalid cards skipped", "err", err)
	}
	metas := make([]srs.DeckCardMeta, len(cards))
	for i, c := range cards {
		metas[i] = srs.DeckCardMeta{CardID: c.ID, DeckID: c.DeckID, PrereqID: c.PrereqID, SortOrder: c.SortOrder, Tags: c.Tags}
	}
	return m.cfg.Store.SyncCards(ctx, metas)
}

// Current returns the current attempt, finished or not.
func (m *Manager) Current(context.Context) (CardView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur == nil {
		return CardView{}, ErrNoAttempt
	}
	return m.view()
}

// Next starts an attempt on the next due card.
func (m *Manager) Next(ctx context.Context, ahead bool) (CardView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur != nil && !m.cur.Finished {
		return CardView{}, ErrAttemptInProgress
	}
	if err := m.sync(ctx); err != nil {
		return CardView{}, err
	}
	now := m.cfg.Clock()
	state, err := m.cfg.Store.NextDue(ctx, now, srs.NextOptions{Ahead: ahead, NewPerDay: m.cfg.NewPerDay})
	if err != nil {
		return CardView{}, err
	}
	card, ok := m.cfg.Decks.Get(state.CardID)
	if !ok {
		return CardView{}, fmt.Errorf("card %q is due but not loaded", state.CardID)
	}
	ws, err := m.cfg.Sandbox.Prepare(card)
	if err != nil {
		return CardView{}, err
	}
	m.cleanup()
	m.cur = &Attempt{Card: card, WS: ws, State: state, StartedAt: now}
	return m.view()
}

// Run writes the code and checks it. A client disconnect does not cancel the check.
func (m *Manager) Run(ctx context.Context, cardID, code string) (RunOutcome, error) {
	ctx = context.WithoutCancel(ctx)
	m.mu.Lock()
	defer m.mu.Unlock()
	a, err := m.active(cardID)
	if err != nil {
		return RunOutcome{}, err
	}
	r, ok := m.cfg.Runners.Get(a.Card.Lang)
	if !ok {
		return RunOutcome{}, fmt.Errorf("no runner for language %q", a.Card.Lang)
	}
	if err := m.cfg.Sandbox.WriteCode(a.WS, code); err != nil {
		return RunOutcome{}, err
	}
	res, err := r.Check(ctx, a.WS.Dir)
	if err != nil {
		return RunOutcome{}, err
	}
	out := RunOutcome{Result: res}
	switch res.Status {
	case runner.StatusPass:
		if err := m.finish(ctx, FinalPass); err != nil {
			return RunOutcome{}, err
		}
		out.Grade, out.NextDays = a.Grade, a.NextDays
	case runner.StatusCompileError:
		a.CompileErrors++
	case runner.StatusTestFail, runner.StatusTimeout:
		a.TestFails++
	default:
		return RunOutcome{}, fmt.Errorf("unknown check status %q", res.Status)
	}
	return out, nil
}

// Hint reveals the next hint.
func (m *Manager) Hint(_ context.Context, cardID string) (HintView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, err := m.active(cardID)
	if err != nil {
		return HintView{}, err
	}
	if a.HintsUsed >= len(a.Card.Hints) {
		return HintView{}, ErrHintsExhausted
	}
	a.HintsUsed++
	return HintView{Index: a.HintsUsed, Total: len(a.Card.Hints), Text: a.Card.Hints[a.HintsUsed-1]}, nil
}

// GiveUp stores the code and closes the attempt with grade Again.
func (m *Manager) GiveUp(ctx context.Context, cardID, code string) (GiveUpOutcome, error) {
	ctx = context.WithoutCancel(ctx)
	m.mu.Lock()
	defer m.mu.Unlock()
	a, err := m.active(cardID)
	if err != nil {
		return GiveUpOutcome{}, err
	}
	if err := m.cfg.Sandbox.WriteCode(a.WS, code); err != nil {
		return GiveUpOutcome{}, err
	}
	if err := m.finish(ctx, FinalGiveUp); err != nil {
		return GiveUpOutcome{}, err
	}
	return GiveUpOutcome{Grade: a.Grade, NextDays: a.NextDays}, nil
}

// Diff returns the user's code and the solution of a finished attempt.
func (m *Manager) Diff(_ context.Context, cardID string) (DiffView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur == nil || m.cur.Card.ID != cardID {
		return DiffView{}, ErrNoAttempt
	}
	if !m.cur.UnlockedSolution {
		return DiffView{}, ErrSolutionLocked
	}
	code, err := m.cfg.Sandbox.ReadCode(m.cur.WS)
	if err != nil {
		return DiffView{}, err
	}
	return DiffView{UserCode: code, SolutionCode: m.cur.Card.Solution}, nil
}

// Stats returns the 30-day summary.
func (m *Manager) Stats(ctx context.Context) (srs.Stats, error) {
	return m.cfg.Store.Stats(ctx, m.cfg.Clock(), m.cfg.NewPerDay)
}

// Close removes the sandbox of the current attempt.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur == nil {
		return nil
	}
	err := m.cfg.Sandbox.Cleanup(m.cur.WS)
	m.cur = nil
	return err
}

func (m *Manager) active(cardID string) (*Attempt, error) {
	if m.cur == nil || m.cur.Finished || m.cur.Card.ID != cardID {
		return nil, ErrNoActiveAttempt
	}
	return m.cur, nil
}

// finish records the attempt; the solution unlocks only if that succeeds.
func (m *Manager) finish(ctx context.Context, status string) error {
	a := m.cur
	state, grade, err := m.cfg.Store.RecordAttempt(ctx, srs.AttemptInput{
		CardID: a.Card.ID, StartedAt: a.StartedAt, FinishedAt: m.cfg.Clock(), TargetSec: a.Card.TargetSec,
		CompileErrors: a.CompileErrors, TestFails: a.TestFails, HintsUsed: a.HintsUsed,
		Passed: status == FinalPass,
	})
	if err != nil {
		return fmt.Errorf("record attempt: %w", err)
	}
	a.State, a.Grade, a.NextDays = state, int(grade), int(math.Ceil(state.IntervalDays))
	a.Finished, a.FinalStatus, a.UnlockedSolution = true, status, true
	return nil
}

func (m *Manager) cleanup() {
	if m.cur == nil {
		return
	}
	if err := m.cfg.Sandbox.Cleanup(m.cur.WS); err != nil {
		slog.Warn("sandbox cleanup failed", "dir", m.cur.WS.Dir, "err", err)
	}
}

func (m *Manager) view() (CardView, error) {
	a := m.cur
	code, err := m.cfg.Sandbox.ReadCode(a.WS)
	if err != nil {
		return CardView{}, err
	}
	c := a.Card
	return CardView{
		ID: c.ID, Lang: c.Lang, Title: c.Title, Format: c.Format, PromptMD: c.PromptMD, Code: code,
		TargetSec: c.TargetSec, HintsTotal: len(c.Hints), HintsUsed: a.HintsUsed,
		HintsShown: c.Hints[:a.HintsUsed], StartedAt: a.StartedAt, Finished: a.Finished,
		FinalStatus: a.FinalStatus, Grade: a.Grade, NextDays: a.NextDays, State: a.State,
	}, nil
}
