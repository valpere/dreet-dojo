# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Source of truth

`docs/` is the spec, written in Ukrainian. Read the relevant doc before changing behaviour or contracts:

- `docs/use-cases.md`: UC-01..07, including alternative flows and the HTTP codes each one returns.
- `docs/requirements.md`: data model (`@schema`), REQ-FR, REQ-NFR, REQ-CON and REQ-AC requirements in
  tumanomir markup, plus out of scope.
- `docs/architecture.md`: components, dependency direction, stack, deployment topology, and ADR-1..9.
- `docs/hld.md`: module contracts (Go signatures), deck format, grading/SM-2/queue rules, flows, the
  HTTP API, `dreet serve` flags, deviations from the original ТЗ (§7), and open questions (§8).

The original design conversation lives in `../context/` and is history only. Where it disagrees with
`docs/`, `docs/` wins. When a change alters a contract, update `docs/` in the same PR.

Markup rule: a bracketed `[REQ-…]` tag defines a requirement and needs a `-> [FUN|LOG|PHY-…]` trace before the next
tag. Anywhere else, refer to a requirement without brackets (REQ-FR-07). tumanomir counts every bracketed tag as a
new definition.

Status: Go skeleton (`deck`, `session`, `api`, `mock`, CLI), the web UI and the 15-card starter deck. `runner`, `srs`, `sandbox` are stubs, so
only `serve --mock` runs and `validate` exits 2. Docker image and compose work
with the mock override only.

## What it is

**DreetDojo** is a "bare-wire coding dojo": a local-first, Dockerized trainer that restores hands-on
coding fluency. It uses timed micro-drills, checks them with a real compiler and tests, schedules
reviews with spaced repetition (adapted SM-2), and gives you a *sterile* editor with no autocomplete
and no AI. Go comes first; other languages are added as new `Runner` implementations.

Naming:

| What | Name |
| --- | --- |
| Brand | `DreetDojo` |
| Repo and Go module | `dreet-dojo` |
| Binary | `dreet` (`cmd/dreet`, `serve` / `validate`) |
| Docker service and user | `dreet`, UID 10001 |
| Database | `/data/dreet.db` |
| Starter deck | `decks/go-drills-01/` |

## Ownership boundary (STRICT)

The whole point of the project is that Val writes the core logic by hand.

- **HUMAN-OWNED:** `internal/runner/`, `internal/srs/`, `internal/sandbox/`.
  - Allowed for the agent: package stubs, exported interfaces and types, test harnesses, and
    reviewing Val's code when asked.
  - Never fill in TODO bodies there on your own initiative.
  - If a human-owned contract blocks you, propose the change in `docs/hld.md` §3 and wait for
    approval.
- **AGENT-OWNED:** `cmd/dreet/`, `internal/{api,deck,session,web,mock}/`, `web/`, `decks/`,
  `Dockerfile`, `docker-compose.yml`, `Makefile`.
- `--mock` wires the fakes from `internal/mock` in place of the three human-owned packages. This lets
  you check the API and the Docker image end to end before the real implementations exist.

## Architecture in one paragraph

`cmd/dreet` wires everything together. `internal/api` is a thin `net/http` transport over
`internal/session`, which owns the active attempt (server-side timer, counters, solution unlock).
Keep business logic out of `api`, because a stdio JSON-RPC transport is planned on top of `session`.

`session` orchestrates four packages through their interfaces:

| Package | Role |
| --- | --- |
| `deck` | Read-only cards from `/app/decks` |
| `sandbox` | `/work/<session_id>` on tmpfs; never contains `solution.go` |
| `runner` | `go test -race -json`, in its own process group, killed on timeout |
| `srs` | SQLite store plus the pure `EvaluateGrade` / `ScheduleSM2` |

`deck`, `srs` and `runner` are leaf packages. `internal/web` embeds `web/dist`.

## Hard invariants

- **Sterile editor.**
  - Use an explicit CodeMirror extension list. No `basicSetup`, `autocompletion`, `closeBrackets`,
    snippets, LSP or AI.
  - Keep only syntax highlighting, auto-indent, bracket matching, and backend diagnostics.
  - Keys: `Ctrl+S` run, `Alt+H` hint, `Alt+D` diff, `Alt+N` next.
- **Solution stays locked.** `solution.go` is never copied into `/work`, and is never returned by the
  API before the attempt ends in `pass` or `giveup` (403 until then).
- **Threat model: honest user** (`docs/architecture.md` §5.1, ADR-9). Exercise code runs in the same
  container and as the same UID as `dreet`. Never claim isolation of solutions, the DB or the network
  from exercise code in the docs or the code.
- **Binary build.** `dreet` is built with `CGO_ENABLED=0`, with SQLite from `modernc.org/sqlite`.
  Routing is stdlib `net/http` only. Any new third-party Go dependency needs a justification row in
  `docs/architecture.md`.
- **Runtime image.** Use `golang:1.26-bookworm`, **never alpine**: `-race` needs glibc and CGO.
  Pre-warm `GOCACHE` at build time; it must stay writable via a named volume (ADR-2).
- **Compose.**
  - Publish only on `127.0.0.1:8787`.
  - Run as UID 10001 with `read_only`, `cap_drop: ALL`, `no-new-privileges`, `pids_limit: 128`,
    `mem_limit: 1g` and `cpus: 2.0`.
  - Mount `/work` and `/tmp` as tmpfs; `/tmp` must allow exec.
  - `/data` is the named volume `dreet-data`, not a bind mount, so UID 10001 owns it. `down -v` wipes
    the history.
- **Go version.** Go 1.26+ for the core and for card `go.mod` files.

## Verification (before reporting done)

`make check` is the pre-merge gate (also what `/fix-review` runs): `tumanomir check docs/`, `gofmt`, `go vet` and
`go test -race` on `./cmd` and `./internal`, plus `node --test` and the `tsc` + Vite build of `web/` (needs Node 22.18+). Commands:

```bash
make check                                         # pre-merge gate
go vet ./... && go test -race ./...
go test -race -run TestName ./internal/<pkg>/      # single test
make web && go build ./cmd/dreet                  # frontend must embed cleanly
dreet validate --decks ./decks                     # required after any deck/card change
tumanomir check docs/                              # required after any docs/ change: K_drift must stay [ok]
docker compose -f docker-compose.yml -f docker-compose.mock.yml up -d --build  # after Dockerfile/compose changes;
                                                   # check GET /api/health; drop the override once runner/srs/sandbox exist
```

Open the UI with `chromium --app=http://127.0.0.1:8787`.

## Git

`main` is protected by a ruleset: PRs only, no force-push, no deletion. Work on `<type>-<slug>`
branches and squash-merge. No required CI checks yet.

PR review: `/fix-review <PR>` (project-local, `.claude/skills/fix-review/`; three Ollama Cloud rounds, Claude as
arbiter). No API key needed: `:cloud` models go through the signed-in local daemon on `localhost:11434`; `OLLAMA_API_KEY`
is optional (canon since 2026-11-24, ported from here). After review, land with `minions/pr-land.sh <PR>`. The skill is a
deployed copy of `~/wrk/common_claude/skills/fix-review/`: change canon first, then sync diff-first.

## Agent tooling

- `./minions/` holds the agent's own helpers (catalog: `minions/TOOLS.md`). Nothing the service, a hook or CI depends
  on may live there. A tool the product needs is a utility and belongs in the codebase.
- `./tmp/` is gitignored scratch. When a `tmp/` script starts being reused, promote it to `minions/` and add a
  `TOOLS.md` line.
- Spec measurements (tumanomir corpus, snapshots, reports) live in `../context/tumanomir/`; take them with
  `minions/spec-measure.sh`. The instrument is pinned in `../context/tumanomir/.tumanomir.yaml`, and calibration
  needs every corpus row to share it.
- Session tooling (local, gitignored state; hook registration lives only in the gitignored
  `.claude/settings.local.json`, so set it up again by hand on a fresh clone):
  - `.claude/hooks/session-index.sh` runs on Stop and mines the session into `.claude/sessions.db`.
  - `/session-end` writes a manual handoff `.claude/session-state.md`, read only on request; `/recall` searches
    past sessions.
  - The systemd timer `session-maintain-dreet-dojo` runs embed + distill nightly.
- `/self-learn log` records sourced mistakes and wins in `_patterns/`. Raw `*.jsonl` is gitignored; the `.md`
  summaries are tracked. ADRs stay in `docs/architecture.md` §7.
- Second opinion from several independent models: `~/wrk/common_claude/minions/council -p "…"` (or
  `council prompt.md`; `-a agy,opencode,codex,mirror`). It is read-only and writes to `tmp/council/<ts>/`. Call it
  by path and never copy it into this repo. Treat its answers as opinions to verify.
