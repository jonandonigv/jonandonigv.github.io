# AGENTS.md

Guidance for coding agents working on this repository. Read `PLAN.md` first — it contains the full architecture and phased build plan. This file defines **how** we work, not **what** we build.

## Project Overview

Personal portfolio + blog. Server-rendered Go application. Blog posts are Markdown files with YAML frontmatter, parsed into an in-memory index at startup. **No database, no JS build step, no SPA.**

- **Language**: Go (see `go.mod` for version)
- **Router**: stdlib `net/http` ServeMux (Go 1.22+ patterns)
- **Templates**: `html/template`, parsed at startup via `embed` + `template.ParseFS`
- **Interactivity**: htmx (vendored in `public/js/`), progressive enhancement only
- **Markdown**: `goldmark` (+ `goldmark-highlighting`/Chroma for code blocks)
- **Frontmatter**: YAML (`gopkg.in/yaml.v3`)
- **CSS**: Pico CSS (vendored) + one custom stylesheet

## Project Structure

```
cmd/server/main.go        # entrypoint only: config, router wiring, server start
internal/
  content/                # post model, markdown conversion, loader (pure logic — most tests live here)
  site/                   # handlers + template rendering (HTTP layer)
blogs/                    # markdown content: deepdives/, projects/, now/
templates/                # layouts/, pages/, partials/
public/                   # static assets served at /static/ (css, js, images)
```

Conventions:

- `internal/` (exactly this name — the compiler enforces privacy). Never create `internals/` or `pkg/`.
- Handlers in `internal/site` must stay thin: parse request → call `internal/content` → render template. Business logic belongs in `internal/content` where it is trivially testable.
- Templates never receive raw markdown; handlers pass pre-converted `template.HTML`.
- New dependencies require justification. Prefer stdlib.

## Development Approach: TDD

**This project is built test-first.** Follow red → green → refactor for every behavior change:

1. **Red** — write a failing test that describes the desired behavior. Run it, watch it fail for the right reason.
2. **Green** — write the minimum code to make it pass. No extra features.
3. **Refactor** — clean up with tests staying green. Only then commit-worthy.

Rules:

- No new exported function, handler, or parsing rule without a test written first (or alongside, in the same change).
- Bug fixes start with a test that reproduces the bug.
- Test behavior, not implementation details. Tests should survive refactors.
- Keep tests fast — no network, no real filesystem outside `t.TempDir()` / `testdata/`, no sleeping.

### Testing conventions

- Test files live next to the code: `loader.go` → `loader_test.go`, package `content` (not `content_test`) unless testing the public API surface specifically.
- **Table-driven tests** for parsing/validation logic (frontmatter, slugs, series ordering).
- Use `net/http/httptest` (`httptest.NewRequest`, `httptest.NewRecorder`) for handler tests — never bind real ports in tests.
- Sample markdown fixtures go in `internal/content/testdata/` (Go ignores this dir when building). Keep fixtures minimal — one concern per fixture file.
- Use `t.Helper()` in helpers, `t.Run` for subtests with descriptive names.
- Assertions: plain `if got != want` is fine; if a helper is needed use `cmp.Diff` (`go-cmp`) — do not add a heavyweight assertion library.

### What to test (per PLAN.md)

- `internal/content`: frontmatter parsing (valid, missing fields, unknown type, draft handling), filename/date conventions, series grouping + `seriesPart` ordering, latest-NOW selection, markdown → HTML conversion, duplicate slug detection.
- `internal/site`: each route returns 200/404 correctly, `HX-Request` header switches between full page and partial fragment, filter query params, static file serving.

## Commands

```bash
go run ./cmd/server          # run dev server (:8080)
go test ./...                # run all tests (run this before declaring any task done)
go test ./internal/content/  # tests for one package
go test -race ./...          # race detector (run before finishing a phase)
go test -cover ./...         # coverage check
go vet ./...                 # static analysis — must be clean
gofmt -l .                   # must print nothing
```

A task is only complete when: tests were written first (or with the change), `go test ./...` passes, `go vet` and `gofmt` are clean, and the site still serves manually verified pages.

## Content Conventions

- Posts live in `blogs/{deepdives,projects,now}/` named `YYYY-MM-DD-slug.md`.
- Frontmatter `type` must match the folder. `series` + `seriesPart` only on multi-part project posts. `draft: true` posts are skipped.
- The loader must **fail loudly** on invalid content (log error; refuse to start or skip per dev mode) — never silently serve broken posts.

## Non-negotiables

- **Graceful degradation**: every htmx interaction must also work as a plain link/form with JS disabled. Handlers branch on the `HX-Request` header.
- **Minimal changes**: implement only what the current phase of `PLAN.md` requires. No speculative features, no premature abstractions.
- **Security**: `html/template` auto-escaping stays on; only trusted, already-converted post bodies are rendered as `template.HTML`. Never inject raw user input into templates.
- If you change structure, routes, commands, or conventions, update `PLAN.md` and this file in the same change.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues on `jonandonigv/portfolio-site`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context repo: `GLOSSARY.md` at the repo root + ADRs in `docs/adr/`, created lazily as terms and decisions get resolved. See `docs/agents/domain.md`.
