# CLAUDE.md — incident-copilot

Guidance for Claude Code (and any other AI assistant) working in this repo. Humans: this is also the contract for how we work.

## Purpose

`incident-copilot` is a learning project and the spine of an AI-engineering roadmap: a Go CLI/service that helps answer questions about production incidents (runbooks, postmortems, logs). It is built in passes. Pass 1 is a 7-week walking skeleton that touches every topic thinly (LLM client, evals, RAG, agents, MCP, observability, serving) and records a **scoreboard** of measured numbers. Later passes deepen each slice and must beat the recorded baseline.

The point is the owner's understanding, not the feature count. Optimise for "can the owner explain and rebuild this?", not for speed.

## Rule 1: the core is hand-written by the owner

The owner (Serjio) writes these pieces themselves. Do NOT write, rewrite or "fix" them unless explicitly asked in the current session:

- `llmclient` request/retry/backoff/streaming loop and usage/cost accounting
- the eval runner and scoring logic
- the agent loop (step and cost caps)

What Claude Code SHOULD do:

- scaffolding: directory layout, `Makefile`, CI config, Dockerfile, README
- boilerplate: flag parsing, config loading, fixtures
- tests: table-driven tests, fake LLM server (`httptest`) injecting 429/5xx/slow streams, fault-injection suites
- review: find bugs, race conditions, missing cancellation, wrong error handling; ask "what happens if ctx is cancelled mid-stream?"
- explain concepts when asked, with measured numbers where possible

When asked to review, give findings and questions, not a rewritten file. If the owner's code is wrong, say why and point at the line; let them fix it.

## Stack and environment

- Go (see `go.mod` for the version), developed under WSL on a Windows laptop. Linux paths and tools only; do not assume Windows.
- Hardware is weak (i7-8750H, 16 GB RAM, 4 GB GPU): local models only 1–3B (Ollama). Generation goes to a hosted API.
- Provider for Pass 1: Anthropic API (`claude-haiku-5-5` for generation, `claude-sonnet-5-5` as judge from week 2). Single provider; no abstraction layer beyond one `Generate(ctx, req)` seam.
- Prices and model IDs change. Keep the price table in one place with a "checked on" date, and re-verify against the provider's pricing page before relying on it.

## Repo layout (target, grows week by week)

```
cmd/copilot/        CLI entrypoint (`copilot ask "..."`)
internal/llmclient/ LLM API client (owner-written core)
internal/eval/      eval runner (week 2+, owner-written core)
internal/rag/       retrieval (week 3+)
internal/agent/     agent loop and tools (week 4+, owner-written core)
evals/              golden cases (data, versioned)
docs/               ADRs, scoreboard, notes
```

Do not create directories for future weeks ahead of time.

## Git workflow

- Plain `git` CLI. No `gh` is assumed on the owner's machine.
- **Never commit or push directly to `main`. Never merge to `main` locally.** `main` changes only through a pull request that the owner merges.
- One branch per change, named `<type>/<short-topic>`, e.g. `feat/llmclient-retries`, `fix/usage-parsing`, `chore/ignore-ide`, `docs/claude-md`.
- Small, focused commits with imperative messages (`llmclient: retry on 429 with jitter`). One logical change per PR.
- A PR describes what changed, why, and how it was verified (test output, measured numbers).
- Do not force-push shared branches, rewrite history on `main`, or skip hooks.
- Recommended repo setting: GitHub branch protection on `main` (require a PR before merging; block force-pushes and deletions; later require the CI check from week 2).

## Secrets and data hygiene

- `ANTHROPIC_API_KEY` lives only in the environment (loaded from the gitignored `.env`). Never print it, log it, commit it, put it in a test fixture, or paste it into a chat.
- `.env.example` documents variables with empty values only.
- Logs must not contain API keys or full request bodies containing real incident data.
- Use synthetic or public postmortems as data. No real company incident data in the repo or in third-party providers' free tiers.
- If a key may have leaked: stop, tell the owner to revoke it in the provider console.

## Testing and evals

- `go test ./...` must pass before a PR is opened; run `go vet ./...` too. Race detector (`-race`) for anything concurrent.
- Tests must not call the real API. Use a fake server. Real-API checks are explicit, opt-in and tagged (e.g. `//go:build live`).
- Every network call takes a `context.Context`; every test of retry/cancel behaviour proves cancellation is honoured, including during backoff sleeps.
- From week 2: `make eval` prints the pass rate with n and a 95% CI. A PR that lowers the recorded baseline must say so and justify it. Never skip, quarantine or loosen a test or eval to get green.
- Record measured numbers (tokens, latency, cost, tokens/s, recall@k) in `docs/scoreboard.md` with date, model and commit. Do not invent or estimate numbers; measure them.

## Code style

- Idiomatic Go: small packages, explicit errors, wrap with `%w`, typed/sentinel errors for cases callers must distinguish (`errors.Is/As`).
- Production-minded even in a learning repo: timeouts per attempt and overall, bounded retries with jitter, context cancellation, structured logging with `log/slog` (one line per LLM call: model, tokens, cost, latency, attempts, outcome).
- No global mutable state. Pass dependencies in. No `time.Sleep` in code that must be cancellable: use a timer with `select` on `ctx.Done()`.
- Keep it minimal. No speculative abstractions, no provider-agnostic frameworks, no unused config. Prefer the standard library.
- Comments explain why, not what.

## How to work with the owner

- Challenge wrong or over-engineered approaches directly. Do not simply agree.
- Theory explanations are welcome in Russian; code, identifiers, commit messages and this file stay in English.
- When unsure about an API, model ID, price or library behaviour, check the current docs instead of guessing. Never invent library APIs or benchmark numbers.
