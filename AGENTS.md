# AGENTS.md

Guidance for coding agents working on this repository. Read [`SPEC.md`](SPEC.md) first — it is the build contract for the current (2.0) release. [`PLAN.md`](PLAN.md) is the v1 build history; it is not current truth. This file defines **how** we work, not **what** we build.

## Project Overview

Personal portfolio + blog. Server-rendered Go application. Blog posts are Markdown files with YAML frontmatter, parsed into an in-memory index at startup. **No database, no JS build step, no SPA.**

- **Language**: Go (see `go.mod` for version)
- **Router**: stdlib `net/http` ServeMux (Go 1.22+ patterns)
- **Templates**: `html/template`, parsed at startup via `embed` + `template.ParseFS`
- **Content**: `blogs/` + `projects.yaml` embedded in the binary (`go:embed`); dev reads disk
- **Interactivity**: htmx (vendored in `public/js/`) — **blog type filters only**, progressive enhancement
- **Markdown**: `goldmark` (+ `goldmark-highlighting`/Chroma for code blocks)
- **Frontmatter**: YAML (`gopkg.in/yaml.v3`), strict decoding
- **CSS**: Pico CSS (vendored) + one custom stylesheet, dark-only
- **Deployment**: Vercel free tier, zero-config Go; see `SPEC.md` §7

Post types: `deepdive`, `essay`, `project`, `now`. Definitions live in `GLOSSARY.md`; do not invent synonyms.

## Project Structure

```
SPEC.md                   # current build contract — read this first
PLAN.md                   # v1 build history (archive)
cmd/server/main.go        # entrypoint only: config, router wiring, server start
internal/
  content/                # post/project model, markdown conversion, loader (pure logic — most tests live here)
  site/                   # handlers + template rendering (HTTP layer)
blogs/                    # markdown content: deepdives/, essays/, projects/, now/
templates/                # layouts/, pages/, partials/
public/                   # static assets served at /static/ (css, js, images)
docs/
  adr/                    # architecture decision records
  research/               # sourced research behind 2.0 decisions
  authoring.md            # author-facing workflow (commands, drafts, images, ship path)
```

Conventions:

- `internal/` (exactly this name — the compiler enforces privacy). Never create `internals/` or `pkg/`.
- Handlers in `internal/site` must stay thin: parse request → call `internal/content` → render template. Business logic belongs in `internal/content` where it is trivially testable.
- Templates never receive raw markdown; handlers pass pre-converted `template.HTML`.
- View data is typed (`site.Page` embedded in per-page structs), not `map[string]any`.
- New dependencies require justification. **No new modules in 2.0**; prefer stdlib.

## Development Approach: TDD

**This project is built test-first.** Follow red → green → refactor for every behavior change:

1. **Red** — write a failing test that describes the desired behavior. Run it, watch it fail for the right reason.
2. **Green** — write the minimum code to make it pass. No extra features.
3. **Refactor** — clean up with tests staying green. Only then commit-worthy.

Rules:

- No new exported function, handler, or parsing rule without a test written first (or alongside, in the same change).
- Bug fixes start with a test that reproduces the bug.
- Test behavior, not implementation details. Tests should survive refactors.
- Keep tests fast — no network, no real filesystem outside `t.TempDir()` / `fstest.MapFS` / `testdata/`, no sleeping.
- Content bodies must never contain `h1` and must not skip heading levels; the loader enforces it.

### Testing conventions

- Test files live next to the code: `loader.go` → `loader_test.go`, package `content` (not `content_test`) unless testing the public API surface specifically.
- **Table-driven tests** for parsing/validation logic (frontmatter, slugs, series ordering, project links).
- Use `net/http/httptest` (`httptest.NewRequest`, `httptest.NewRecorder`) for handler tests — never bind real ports in tests.
- Sample markdown fixtures go in `internal/content/testdata/` (Go ignores this dir when building). Keep fixtures minimal — one concern per fixture file. Stress fixtures (long titles, long code lines, many tags) live in `internal/content/testdata/stress/` and never ship.
- Use `t.Helper()` in helpers, `t.Run` for subtests with descriptive names.
- Assertions: plain `if got != want` is fine; if a helper is needed use `cmp.Diff` (`go-cmp`) — do not add a heavyweight assertion library.
- Content is loaded through `fs.FS`; test both `fstest.MapFS` and `testdata/` paths.
- Corpus gates load the real `blogs/` + `projects.yaml` and parse every template. Every local `/static/...` reference and internal `/blog/...` link must resolve.
- Preview behavior (`PREVIEW_DRAFTS`, `VERCEL_ENV`, `SITE_URL`) is tested through the same `httptest` handlers — no process spawning.

### What to test (per SPEC.md)

- `internal/content`: four-type validation, required `summary`, strict unknown-key rejection, folder/type agreement, `project:` validation and series agreement, write-up resolution, body heading rules, duplicate slug/seriesPart, draft inclusion, markdown → HTML and focusable `pre.chroma`.
- `internal/site`: each route 200/404, `HX-Request` full-page vs fragment, filter types, home columns, project card links, asset hashing, `SITE_URL` override, preview `noindex`, and the structural accessibility checks listed in `SPEC.md` §5.6.

## Commands

```bash
make dev                     # DEV=true PREVIEW_DRAFTS=true go run ./cmd/server (:8080)
make test                    # go test ./...
make check                   # test + go vet + gofmt check
go run ./cmd/server          # run without drafts/live reload
go test ./...                # run all tests (run before declaring any task done)
go test ./internal/content/  # tests for one package
go test -race ./...          # race detector
go test -cover ./...         # coverage check
go vet ./...                 # static analysis — must be clean
gofmt -l .                   # must print nothing
```

A task is only complete when: tests were written first (or with the change), `make check` passes, and the site still serves manually verified pages.

### CI

`.github/workflows/ci.yml` is the deployable-branch gate (`SPEC.md` §7.4). It runs on pull requests targeting a production branch (`v2` during the trial, `master` from launch) and runs exactly the three checks from the local loop (`SPEC.md` §6.1) on the Go toolchain pinned in `go.mod`:

1. `gofmt -l .` — fails when it prints any file.
2. `go vet ./...`
3. `go test ./...` — the repository's own suite, including the corpus load and template parse.

It holds `contents: read`, uses no secrets, runs no browser automation, and **never deploys** — Vercel builds separately. CI does not replace the manual preview and smoke checks in `SPEC.md` §6.3.

### Environment

| Variable | Scope | Notes |
| --- | --- | --- |
| `DEV` | local | Disk content + templates/static; per-request template parse |
| `PREVIEW_DRAFTS` | local, Vercel Preview | Includes drafts; refuses to start with `VERCEL_ENV=production` |
| `SITE_URL` | production | Canonical base; unset until the domain is attached |
| `PORT` | platform/local | Validated; defaults to 8080 |

`BLOGS_DIR` and `PROJECTS` are removed. Do not reintroduce them.

### Branches

The production branch is `v2` during the trial deployment and `master` from launch onward. Feature branches come off the current production branch. Promotion means merging to it.

## Content Conventions

- Posts live in `blogs/{deepdives,essays,projects,now}/` named `YYYY-MM-DD-slug.md`.
- Frontmatter `type` must match the folder. `title`, `date`, `type` and `summary` are required.
- `series` + `seriesPart` only on multi-part project posts. `project:` only on project posts and validated against `projects.yaml`.
- `draft: true` posts are skipped in production and shown only with `PREVIEW_DRAFTS=true`.
- `projects.yaml` projects need a unique `slug`; they no longer declare a `series`.
- The loader must **fail loudly** on invalid content (all errors at once, naming file and field) — never silently serve broken posts.

## Non-negotiables

- **Graceful degradation**: every htmx interaction must also work as a plain link/form with JS disabled. Handlers branch on the `HX-Request` header.
- **Accessibility**: WCAG 2.2 AA. Do not merge work that fails the gate in `SPEC.md` §5 — no focus-ring regressions, no page-level horizontal scroll, no skipped headings.
- **Minimal changes**: implement only what the current phase of `SPEC.md` requires. No speculative features, no premature abstractions.
- **Security**: `html/template` auto-escaping stays on; only trusted, already-converted post bodies are rendered as `template.HTML`. Never inject raw user input into templates.
- **Deployment**: content is embedded, assets are Go-served, and static URLs are hash-versioned. Do not add `vercel.json`, `includeFiles`, a CDN config, or a build step.
- If you change structure, routes, commands, or conventions, update `SPEC.md` and this file in the same change. Record hard-to-reverse decisions in `docs/adr/` and vocabulary in `GLOSSARY.md`.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues on `jonandonigv/portfolio-site`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five canonical roles, each label string equal to its name: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context repo: `GLOSSARY.md` at the repo root + ADRs in `docs/adr/`, created lazily as terms and decisions get resolved. See `docs/agents/domain.md`.
