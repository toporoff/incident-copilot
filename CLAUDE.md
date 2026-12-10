# CLAUDE.md — incident-copilot

Contract for Claude Code (and any AI assistant) in this repo. It is also the owner's learning syllabus for Go, DevOps and SRE practice, not only AI.
Detail lives in `docs/`; this file stays short enough to be read in full every session. Version facts below were verified on 2026-12-10; re-verify before relying on them.

## 1. Purpose and learning goals

`incident-copilot` is a Go CLI/service that answers questions about production incidents (runbooks, postmortems, logs). It is the spine project of an AI-engineering roadmap, built in passes: Pass 1 is a 7-week walking skeleton touching every topic thinly, with a **scoreboard** of measured numbers; later passes deepen slices and must beat the baseline.

The owner (Serjio) must learn the surrounding craft too: idiomatic Go, testing, CI/CD, containers, observability, SRE practice, architecture documentation. So every non-trivial choice must be **explained**, not just made (see section 6). Optimise for "can the owner explain and rebuild this?", not for speed or feature count.

## 2. Rule 1: the core is hand-written by the owner

Do NOT write, rewrite or "fix" these unless asked in the current session: the `llmclient` request/retry/backoff/streaming loop and usage/cost accounting; the eval runner and scoring; the agent loop.

Claude Code SHOULD do: scaffolding, boilerplate, CI/Docker/Makefile, fixtures, docs and diagrams, table-driven and fault-injection tests (fake servers), and **review**: findings and questions with file:line, not rewritten files.

### 2a. Reviewing and completing the owner's code

All standards in this file apply to code the owner writes, not only to generated code. When asked to review or finish the owner's work:

1. **Review first, edit second.** Read the whole diff and its tests. Report findings ordered by severity (bug, reliability, security, design, style), each with file:line, why it matters, and a concrete fix or question. Do not silently rewrite. Apply fixes only when asked, and then as a separate small commit so the owner can see exactly what changed.
2. **Check against this file**: Go standards (section 7), architecture principles (section 3), test and gate requirements (section 8), secrets hygiene (section 11). For the owner-written core, also check the spec for the current week (e.g. for `llmclient`: per-attempt and overall timeouts, retry only on 429/5xx/network errors with jitter and `Retry-After`, cancellation honoured during backoff, typed errors, one structured log line per call).
3. **Test the owner's code adversarially.** Write the failing test that proves a suspected bug (fake server, cancelled context, slow stream, malformed JSON) and hand it to the owner; let them fix the implementation.
4. **Completion, not takeover.** If asked to "finish" something, implement only the missing, clearly scoped part, match the owner's naming and structure, keep their design unless it is wrong (then say why and let them decide), and list what was added.
5. **Teach in the review.** For each significant finding, say what the idiomatic alternative is and why (with a link to the primary source where useful), and add any non-obvious judgement to the decision report (section 6). Praise only what is actually correct.
6. Same git rules apply: branch, PR, never `main`.

## 3. Architecture principles (pragmatic, not ceremonial)

Apply patterns where they pay for themselves *now*. Over-engineering a thin walking skeleton is a defect, and the assistant must say so when asked to add ceremony.

- **Layering (hexagonal / ports and adapters), introduced when the second consumer or adapter exists, not before.** Business logic (`internal/copilot`: prompts, answering, later retrieval and agent orchestration) depends on small interfaces; adapters (`internal/llmclient`, later vector store, MCP) implement them. Dependencies point inward; `cmd/` is the composition root and the only place that wires concrete types.
- **SOLID, in Go's idiom.** Single responsibility per package. Interfaces are small (1–3 methods), **defined by the consumer**, never next to the implementation; accept interfaces, return concrete types. Prefer composition; no inheritance-style embedding for behaviour. Do not add an interface with only one implementation and no test seam; "mock everything" is not a goal.
- **DDD, lightweight.** Use the *strategic* parts: ubiquitous language (Incident, Runbook, Postmortem, Citation, Answer; one name per concept, used identically in code, docs and prompts) and explicit bounded contexts as packages. Do NOT add tactical DDD scaffolding (aggregates, repositories, domain events, value-object zoo) until a real invariant requires it. A CLI that forwards a prompt has no domain model yet; record that stance in an ADR and revisit at RAG (week 3).
- **Twelve-Factor config** (env only), stateless processes, graceful shutdown, structured logs to stderr, health/readiness endpoints once there is a server.
- No `utils`, `common`, `helpers`, `models` packages. Name packages by what they provide. `internal/` for everything not meant for import.

## 4. Repo layout (grows week by week; do not pre-create future dirs)

```
cmd/copilot/              composition root, CLI
internal/copilot/         application core (use cases, ports)       [when needed]
internal/llmclient/       LLM API adapter (owner-written core)
internal/config/          env config
internal/logging/         slog setup
internal/eval/            eval runner (week 2+, owner-written core)
evals/                    golden cases (data)
docs/adr/                 Architecture Decision Records (MADR)
docs/architecture/        C4 model as code (workspace.dsl) + rendered views
docs/workflows/           dev loop, PR/review, CI, release, rotating a key
docs/reports/             per-PR decision reports
docs/scoreboard.md        measured numbers
```

## 5. Documentation as code

- **ADRs**: `docs/adr/NNNN-short-title.md`, MADR format (templates at https://github.com/adr/madr; use the full `adr-template.md`; ADR `0000` records "use MADR"). One ADR per architecturally significant, hard-to-reverse or cross-cutting decision: build-vs-buy, framework/library choice, layering stance, logging, config, CI platform, container base image, data store. Required sections: context, decision drivers, **considered options with rejected alternatives and why**, outcome, consequences. Status lifecycle: proposed → accepted → superseded (never rewrite history; supersede).
- **C4 as code**: Structurizr DSL in `docs/architecture/workspace.dsl` is the single source of truth (C4-native; exports to Mermaid, PlantUML, PNG/SVG per docs.structurizr.com). Levels: C1 System Context and C2 Containers always; C3 Components only for a container with more than ~5 components; C4 (code) never hand-drawn. `make diagrams` regenerates exported views; a PR that changes structure updates the model in the same PR. Verify CLI flags against current Structurizr docs before scripting them.
- **Workflows** are documented in `docs/workflows/` as short runbooks (steps, commands, expected output, failure modes, rollback): local dev loop, branch→PR→review→merge, CI pipeline, running evals, release/deploy (from week 7), rotating a leaked key.
- Docs are reviewed like code. A PR that changes behaviour, layout or a workflow updates the matching doc in the same PR.

## 6. Decision reports (required output of every task)

Every task ends with a committed report `docs/reports/YYYY-MM-DD-<branch>.md` and the same text in the PR description. It is part of the deliverable, not an afterthought. Include, for each non-obvious decision:

| Decision | Alternatives considered | Why this one | Trade-offs / when to revisit | Learn more |
|---|---|---|---|---|

It MUST cover, where they occurred: value vs pointer semantics (receiver and parameter choices, why); logger choice (why `log/slog`, stdlib, vs zerolog/zap); error design (sentinel vs typed, wrapping); concurrency and context handling; **build vs buy** (why a custom solution rather than an existing package or tool); **every third-party dependency** (what it does, why chosen over named alternatives, maintenance health, licence, size of the transitive tree, the version used and the date it was verified as latest); testing approach; anywhere the standard library was preferred. Also list what was *not* done and why (scope held back), and any rule from this file that was bent. Architecturally significant items additionally get an ADR. If a decision was made by habit and cannot be justified, say so in the report rather than inventing a rationale.

## 7. Go standards

- **Versions**: the Go toolchain version comes from `go.mod`; CI uses `go-version-file: go.mod`. Go 1.27 (released 2026-08-19) is the baseline: generic methods, `encoding/json` now backed by json v2, new `go fix` modernizers. Run `go fix ./...` and prefer current stdlib (`slices`, `maps`, `cmp`, `iter`, `log/slog`, `errors.Join`, context cancel causes) over third-party equivalents.
- **Before adding any dependency or tool**: look up its latest stable release and health from the primary source (repo, pkg.go.dev), prefer the standard library, record the choice in the decision report, pin the version, run `go mod tidy` and `govulncheck ./...`. No dependency without a stated reason. Dev tools are pinned via the `tool` directive in `go.mod`, not installed ad hoc.
- **Lint/format**: `golangci-lint` v2 (v2.16.0 on 2026-12-09) with a committed `.golangci.yml` (formatters gofumpt and goimports; linters including errcheck, govet, staticcheck, revive, gosec, errorlint, contextcheck, noctx, bodyclose, sloglint). Lint config changes need justification in the report.
- **Errors**: wrap with `%w`; sentinel or typed errors only for cases callers branch on (`errors.Is/As`); error strings lowercase without trailing punctuation; never swallow errors; never log and return the same error.
- **Context**: first parameter, never stored in structs; every network/IO call is cancellable; no `time.Sleep` in cancellable paths (timer plus `select` on `ctx.Done()`).
- **Concurrency**: goroutine lifetimes owned and bounded; no goroutine without a defined stop condition; `-race` in CI; `errgroup` or similar only with a report entry.
- **Semantics**: values by default for small immutable data; pointers for mutation, large structs, or when "absent" is meaningful; one receiver kind per type. Each such choice is justified in the report.
- **Style**: Effective Go, Go Code Review Comments, Google Go style guide. No global mutable state; dependencies injected via constructors; functional options only for real optional parameters. Comments explain *why*. Exported identifiers have doc comments.
- **Logging**: `log/slog`, JSON to stderr, one structured line per LLM call (model, tokens, cost, latency, attempts, outcome); no secrets or raw incident data in logs.
- **Providers**: Pass 1 uses the Anthropic API (`claude-haiku-5-5` generation, `claude-sonnet-5-5` judge from week 2). Keep a single `Generate(ctx, req)` seam. Prices and model IDs live in one table with a "checked on" date; re-verify against the pricing page before use.

## 8. Testing, evals, quality gates

- Many fast table-driven unit tests (stdlib `testing`; extra helper libraries only with a report entry), few integration tests, fault-injection tests against fake servers (429/5xx/slow/cancelled), fuzz tests for parsers, benchmarks when a performance claim is made. Tests never call the real API; live checks are opt-in behind a build tag.
- Gates required in CI on every PR: gofumpt check, `go vet`, `golangci-lint`, `go test -race ./...`, `govulncheck ./...`, `go mod tidy` leaves no diff. From week 2: `make eval` prints pass rate with n and 95% CI, and a drop below the recorded baseline fails the PR. From week 7: container build and image scan.
- Never skip, quarantine or loosen a test, lint rule or eval to get green. Record measured numbers in `docs/scoreboard.md` with date, model and commit; never invent numbers.

## 9. DevOps and SRE practice (introduced by week, not all at once)

- CI/CD: GitHub Actions, least-privilege `permissions:`, pinned action versions (verify latest majors when writing workflows), `setup-go` caching, Dependabot for Go modules and actions, no secrets in CI until needed.
- Containers (week 7): multi-stage build, minimal nonroot base (justify in an ADR), reproducible builds, SBOM and image scan, local deploy to `kind`.
- Observability (week 6): OpenTelemetry traces, metrics and logs with correlation ids; SLIs/SLOs for the Copilot (latency, error rate, cost per answer) written down in `docs/`; alert on symptoms only.
- Reliability: timeouts and bounded retries with jitter everywhere, graceful shutdown, idempotency where retried, an explicit failure-mode list per component in the report.
- Security: secrets only in env; `gosec` and `govulncheck`; treat model input and retrieved documents as untrusted (prompt injection is a first-class threat, tested from week 6).

## 10. Git workflow

- Plain `git` CLI; no `gh` assumed. **Never commit or push to `main`; never merge to `main` locally.** `main` changes only via a PR the owner merges. Recommended: branch protection on `main` (PR required, no force-push or deletion, required status checks once CI exists).
- Branch `<type>/<topic>`; **Conventional Commits** (`feat(llmclient): ...`, `fix:`, `docs:`, `chore:`, `test:`, `ci:`). One logical change per PR; small PRs. PR body: what, why, how verified, link to the decision report and ADRs.
- No force-push on shared branches, no history rewrite on `main`, no skipping hooks.

## 11. Secrets and data hygiene

`ANTHROPIC_API_KEY` only in the environment (gitignored `.env`; `.env.example` has empty values). Never print, log, commit or paste it anywhere. Synthetic or public postmortems only; no real incident data in the repo or in third-party providers. Suspected leak: stop, tell the owner to revoke the key.

## 12. How to work with the owner

- Challenge wrong or over-engineered approaches directly; do not simply agree. When a requested practice is premature for the current stage, say so, propose the smallest version, and record the deferral in an ADR.
- Explanations and theory in Russian; code, identifiers, commits, docs and this file in English; give the Russian term next to an established English one when it helps.
- Verify anything version-, price- or library-dependent against current primary sources; never invent APIs, benchmark numbers or citations; say when unsure.
