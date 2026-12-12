// Package api is the HTTP transport over session.Service (docs/hld.md §3.6, §5).
package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"time"

	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/session"
	"dreet-dojo/internal/srs"
)

const maxBody = 262144

type handler struct {
	svc   session.Service
	langs []string
}

// New returns the /api/ handler.
func New(svc session.Service, langs []string) http.Handler {
	h := handler{svc: svc, langs: langs}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/session/current", h.current)
	mux.HandleFunc("POST /api/session/next", h.next)
	mux.HandleFunc("POST /api/attempt/run", h.run)
	mux.HandleFunc("POST /api/attempt/hint", h.hint)
	mux.HandleFunc("POST /api/attempt/giveup", h.giveUp)
	mux.HandleFunc("GET /api/attempt/diff", h.diff)
	mux.HandleFunc("GET /api/stats", h.stats)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such endpoint")
	})
	return guard(mux)
}

// guard keeps other web pages away from an API that executes code: the Host
// check stops DNS rebinding, and requiring a JSON content type turns any
// cross-origin POST into a preflighted request that is never granted.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			badRequest(w, "unexpected Host header")
			return
		}
		if r.Method == http.MethodPost {
			if t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || t != "application/json" {
				badRequest(w, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type srsMeta struct {
	Reps         int     `json:"reps"`
	Lapses       int     `json:"lapses"`
	EaseFactor   float64 `json:"ease_factor"`
	IntervalDays float64 `json:"interval_days"`
	IsNew        bool    `json:"is_new"`
}

type cardView struct {
	ID          string   `json:"id"`
	Lang        string   `json:"lang"`
	Title       string   `json:"title"`
	Format      string   `json:"format"`
	PromptMD    string   `json:"prompt_md"`
	Code        string   `json:"code"`
	TargetSec   int      `json:"target_sec"`
	HintsTotal  int      `json:"hints_total"`
	HintsUsed   int      `json:"hints_used"`
	HintsShown  []string `json:"hints_shown"`
	StartedAt   string   `json:"started_at"`
	Finished    bool     `json:"finished"`
	FinalStatus string   `json:"final_status,omitempty"`
	Grade       int      `json:"grade,omitempty"`
	NextDays    *int     `json:"srs_next_days,omitempty"`
	SRSMeta     srsMeta  `json:"srs_meta"`
}

type diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type runResponse struct {
	Status      runner.Status `json:"status"`
	DurationMS  int64         `json:"duration_ms"`
	Diagnostics []diagnostic  `json:"diagnostics"`
	RawOutput   string        `json:"raw_output"`
	Grade       int           `json:"grade,omitempty"`
	NextDays    *int          `json:"srs_next_days,omitempty"`
}

type tagStat struct {
	Tag      string  `json:"tag"`
	AvgGrade float64 `json:"avg_grade"`
	Attempts int     `json:"attempts"`
}

type statsView struct {
	DueToday         int       `json:"due_today"`
	ReviewedToday    int       `json:"reviewed_today"`
	CleanCompileRate float64   `json:"clean_compile_rate"`
	WeakTags         []tagStat `json:"weak_tags"`
}

type attemptRequest struct {
	CardID string  `json:"card_id"`
	Code   *string `json:"code"`
}

func (h handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "langs": h.langs})
}

func (h handler) current(w http.ResponseWriter, r *http.Request) {
	v, err := h.svc.Current(r.Context())
	if errors.Is(err, session.ErrNoAttempt) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeCard(w, v, err)
}

func (h handler) next(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Ahead bool `json:"ahead"`
	}
	if err := decode(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		badRequest(w, "invalid request body")
		return
	}
	v, err := h.svc.Next(r.Context(), req.Ahead)
	switch {
	case errors.Is(err, srs.ErrNoCardsDue):
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, session.ErrAttemptInProgress):
		writeError(w, http.StatusConflict, "attempt_in_progress", err.Error())
	default:
		writeCard(w, v, err)
	}
}

func (h handler) run(w http.ResponseWriter, r *http.Request) {
	req, ok := attempt(w, r, true)
	if !ok {
		return
	}
	out, err := h.svc.Run(r.Context(), req.CardID, *req.Code)
	if err != nil {
		attemptError(w, err)
		return
	}
	res := runResponse{
		Status: out.Result.Status, DurationMS: out.Result.Duration.Milliseconds(),
		Diagnostics: []diagnostic{}, RawOutput: out.Result.RawOutput,
	}
	for _, d := range out.Result.Diagnostics {
		res.Diagnostics = append(res.Diagnostics, diagnostic(d))
	}
	if out.Result.Status == runner.StatusPass {
		res.Grade, res.NextDays = out.Grade, &out.NextDays
	}
	writeJSON(w, http.StatusOK, res)
}

func (h handler) hint(w http.ResponseWriter, r *http.Request) {
	req, ok := attempt(w, r, false)
	if !ok {
		return
	}
	v, err := h.svc.Hint(r.Context(), req.CardID)
	if err != nil {
		attemptError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hint_index": v.Index, "hints_total": v.Total, "text": v.Text})
}

func (h handler) giveUp(w http.ResponseWriter, r *http.Request) {
	req, ok := attempt(w, r, true)
	if !ok {
		return
	}
	out, err := h.svc.GiveUp(r.Context(), req.CardID, *req.Code)
	if err != nil {
		attemptError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": session.FinalGiveUp, "grade": out.Grade, "srs_next_days": out.NextDays})
}

func (h handler) diff(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("card_id")
	if id == "" {
		badRequest(w, "card_id is required")
		return
	}
	v, err := h.svc.Diff(r.Context(), id)
	switch {
	case errors.Is(err, session.ErrSolutionLocked):
		writeError(w, http.StatusForbidden, "solution_locked", err.Error())
	case errors.Is(err, session.ErrNoAttempt):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case err != nil:
		internal(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]string{"user_code": v.UserCode, "solution_code": v.SolutionCode})
	}
}

func (h handler) stats(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.Stats(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	v := statsView{DueToday: s.DueToday, ReviewedToday: s.ReviewedToday, CleanCompileRate: s.CleanCompileRate, WeakTags: []tagStat{}}
	for _, t := range s.WeakTags {
		v.WeakTags = append(v.WeakTags, tagStat(t))
	}
	writeJSON(w, http.StatusOK, v)
}

// decode reads exactly one JSON value from a size-limited body.
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON value")
	}
	return nil
}

func attempt(w http.ResponseWriter, r *http.Request, needCode bool) (attemptRequest, bool) {
	var req attemptRequest
	if err := decode(w, r, &req); err != nil || req.CardID == "" || (needCode && req.Code == nil) {
		badRequest(w, "invalid request body")
		return req, false
	}
	return req, true
}

func attemptError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, session.ErrNoActiveAttempt):
		writeError(w, http.StatusConflict, "no_active_attempt", err.Error())
	case errors.Is(err, session.ErrHintsExhausted):
		writeError(w, http.StatusNotFound, "hints_exhausted", err.Error())
	default:
		internal(w, err)
	}
}

func writeCard(w http.ResponseWriter, v session.CardView, err error) {
	if err != nil {
		internal(w, err)
		return
	}
	out := cardView{
		ID: v.ID, Lang: v.Lang, Title: v.Title, Format: string(v.Format), PromptMD: v.PromptMD, Code: v.Code,
		TargetSec: v.TargetSec, HintsTotal: v.HintsTotal, HintsUsed: v.HintsUsed,
		HintsShown: append([]string{}, v.HintsShown...), StartedAt: v.StartedAt.UTC().Format(time.RFC3339),
		Finished: v.Finished,
		SRSMeta: srsMeta{
			Reps: v.State.Reps, Lapses: v.State.Lapses, EaseFactor: v.State.EaseFactor,
			IntervalDays: v.State.IntervalDays, IsNew: v.State.DueAt.IsZero(),
		},
	}
	if v.Finished {
		out.FinalStatus, out.Grade, out.NextDays = v.FinalStatus, v.Grade, &v.NextDays
	}
	writeJSON(w, http.StatusOK, out)
}

func badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, "bad_request", msg)
}

func internal(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "err", err)
	}
}
