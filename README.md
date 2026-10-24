# portfolio-site

My personal portfolio and blog. A server-rendered Go application: blog posts are markdown
files with strict YAML frontmatter, parsed into an in-memory index at startup and rendered
with `html/template`. No database, no CMS, no JS build step, no SPA.

**Contents**

- [How it works](#how-it-works)
- [Routes](#routes)
- [Content model](#content-model)
- [Project layout](#project-layout)
- [Commands](#commands)
- [Environment](#environment)
- [Drafts and previews](#drafts-and-previews)
- [Deployment](#deployment)
- [Docs](#docs)

## How it works

Everything is decided once, at startup: the content corpus, the project catalogue, the
asset hashes and the parsed templates. After that the process only reads memory and
serves bytes.

```text
main (cmd/server/main.go)
  read config                      PORT, DEV, PREVIEW_DRAFTS, VERCEL_ENV, SITE_URL
  content.Load(contentFS)          walk blogs/, strict frontmatter → index
  content.LoadProjects(contentFS)  projects.yaml, slug-keyed catalogue
  content.LinkProjects(...)        validate project: refs, derive write-up links
  site.HashAssets(publicFS)        SHA-256 of CSS/JS → ?v=<8 hex>
  site.NewRenderer(templateFS)     ParseFS every template once (per request in DEV)
  http.Server                      timeouts + 30 s graceful drain
```

A request stays thin — parse → query the index → render:

```text
GET /blog/deepdive/go-http-routing
  → site.Routes()          stdlib ServeMux, Go 1.22+ patterns
  → Server.blogPost        parse type/slug, look up post, resolve series nav
  → html/template          full page, or the fragment when HX-Request is set
```

**Content is embedded.** `embed.go` pulls `blogs/` and `projects.yaml` into the binary
(ADR-0001), so a deploy is self-contained and a content-only change ships by deploying.
`DEV=true` swaps to `os.DirFS(".")` so writing and design edits stay live without a rebuild.

**Fail loud.** Content is validated before the server exists. Unknown frontmatter keys,
type/folder mismatches, a missing `summary`, duplicate slugs, broken `project:` references,
an `h1` in a body — all of it is collected with `errors.Join` and reported at once, each
error naming the file and field:

```text
load content:
blogs/essays/2026-10-01-x.md: field "summary": required
blogs/projects/2026-09-01-y.md: field "project": unknown project "distrib-kv"
```

Invalid content is fatal in every environment, `DEV=true` included. There is no skip mode.

**Accessibility is part of the build, not a later pass.** One dark palette with measured
contrast, a skip link, named landmarks, one `h1` per page with no skipped levels, a visible
focus ring, focus retained across filter swaps, and no page-level horizontal scroll from
320 px up. Markdown bodies are checked against the same rules before they can render.

## Routes

| Route | What it serves |
| --- | --- |
| `/` | Hero, then **Featured projects / Recent posts / Essays** |
| `/projects` | Every showcased project, 4-up grid, anchors at `#<slug>` |
| `/blog` | All published posts, newest first, type filter chips |
| `/blog?type={type}` | Filtered list; full page or htmx fragment |
| `/blog/{type}/{slug}` | Post page (`deepdive`, `essay`, `project`, `now`) |
| `/blog/series/{series}` | Series index, ordered parts with summaries |
| `/now` | Newest published NOW post |
| `/contact` | Static contact page |
| `/feed.xml`, `/sitemap.xml`, `/robots.txt`, `/favicon.ico` | Crawler surfaces, generated from the index |
| `/healthz` | Plain-text smoke check |
| `/static/…` | CSS, JS, images — hash-versioned, served by Go |
| anything else | Styled 404 with `noindex` |

htmx is used for exactly one thing: swapping the blog filter list without a reload. Every
filter is also a real link, every page works with JavaScript disabled, and the handler
branches on `HX-Request`; there is no other client-side behaviour.

## Content model

Four post types, each doing one job. The type must match the folder it sits in.

| Type | Job | Folder | URL |
| --- | --- | --- | --- |
| `deepdive` | Explains how something works; the artifact is the spine. | `blogs/deepdives/` | `/blog/deepdive/{slug}` |
| `essay` | Argues a point; strip the code and the argument still stands. | `blogs/essays/` | `/blog/essay/{slug}` |
| `project` | Accounts for something I built; optionally linked to a showcased project. | `blogs/projects/` | `/blog/project/{slug}` |
| `now` | Dated snapshot of work, reading and what's next. | `blogs/now/` | `/blog/now/{slug}` |

Files are named `blogs/{folder}/YYYY-MM-DD-slug.md` and open with frontmatter:

```yaml
---
title: "How Go's ServeMux Routing Works"
date: 2026-07-27
type: deepdive
summary: "A tour of the new routing patterns in net/http."   # required on every type
tags: [go, http]                                             # optional
series: building-this-site    # project posts only
seriesPart: 2                 # required with series
project: distribkv            # project posts only; must exist in projects.yaml
draft: false                  # publication state, not a type
---
```

`projects.yaml` is the showcase catalogue: a unique `slug` per project plus title,
description, stack, repo/demo/image links and `featured`. Projects do **not** point at
write-ups; posts do. At startup `LinkProjects` resolves, per project, the series index
containing it, else the newest standalone project post, else no link — so a card can never
link to a dead end and a typo'd `project:` fails startup.

`summary` is required everywhere it is used: cards, home columns, RSS descriptions and
`og:description`. Body headings must start at `h2` and never skip a level; code blocks
render as focusable, horizontally scrollable `pre.chroma`.

## Project layout

```text
cmd/server/        entrypoint: config, wiring, http.Server
internal/content/  post + project model, markdown, loader — pure logic, most tests
internal/site/     handlers, typed page models, rendering, assets, middleware
blogs/             markdown content, one folder per post type
templates/         layouts/, pages/, partials/
public/            static assets served at /static/ (css, js, images)
projects.yaml      showcase catalogue
embed.go           //go:embed blogs projects.yaml templates public
docs/              ADRs, research, authoring guide, a11y record
SPEC.md            the build contract (current truth)
PLAN.md            v1 build history (archive)
GLOSSARY.md        domain vocabulary — post types, draft, series, write-up
```

Conventions: handlers stay thin (parse → call `internal/content` → render); view data is
typed (`site.Page` embedded in per-page structs), never `map[string]any`; only
already-converted post bodies reach templates as `template.HTML`. No new dependencies in
2.0 — stdlib first.

## Commands

```bash
make dev     # DEV=true PREVIEW_DRAFTS=true go run ./cmd/server   (:8080)
make test    # go test ./...
make check   # test + go vet + gofmt check (must print nothing)

go test ./internal/content/   # one package
go test -race ./...           # race detector
go run ./cmd/server           # production view: no drafts, no live reload
```

Content is parsed once at startup: editing markdown, frontmatter, a series or
`projects.yaml` needs a restart. In `DEV=true`, templates, CSS, JS and images are read from
disk per request. There is no watcher by design.

Tests are written red-first. The suite loads the real corpus, parses every template, and
resolves every `/static/...` reference and `/blog/...` link, so broken content or a broken
reference fails before a deploy is built. CI (`.github/workflows/ci.yml`) runs the same
three checks on PRs to `master`.

## Environment

| Variable | Scope | Behaviour |
| --- | --- | --- |
| `PORT` | platform / local | Validated 1–65535; defaults to `8080`; port 0 rejected. |
| `DEV` | local | Disk content, templates and static; templates re-parsed per request. |
| `PREVIEW_DRAFTS` | local, Vercel Preview | Includes drafts. Refuses to start with `VERCEL_ENV=production`. |
| `VERCEL_ENV` | platform | Preview deployments get `X-Robots-Tag: noindex`; production guards drafts. |
| `SITE_URL` | production | Canonical base (`scheme://host[:port]`); falls back to the request host. |

`BLOGS_DIR` and `PROJECTS` no longer exist; content paths are not configurable.

## Drafts and previews

A draft is a publication state, not a post type: `draft: true` keeps the type of the job it
does.

- Production load excludes drafts; a draft URL 404s and never reaches lists, home columns,
  series or the feed.
- `PREVIEW_DRAFTS=true` shows drafts in lists, home, series and at their URL, with a
  `Draft` badge, a banner and `noindex` — while RSS and the sitemap still exclude them.
- Drafts are validated exactly like published posts. A broken draft fails startup.
- Because `go:embed` cannot filter, draft markdown ships inside the binary. Nothing secret
  goes in a draft (ADR-0001).

## Deployment

Vercel free tier, zero config: the repo root `go.mod` + `cmd/server/main.go` are detected
as the Go preset — no `vercel.json`, no build overrides, no include-files, no CDN config.
Build is `go build ./cmd/server`; `$PORT` is injected and honoured; one region.

| Branch | Role |
| --- | --- |
| `master` | Production branch. Merging **is** promotion; Vercel builds it. |
| `post/<slug>`, etc. | Feature branches off `master`; PRs get a preview deployment. |

Previews carry drafts and are `noindex`; productions do not. A rollback is Vercel's
Instant Rollback to the previous production deployment — alias and embedded content revert
together. CI never deploys; it only gates.

## Docs

- [`SPEC.md`](SPEC.md) — build contract: decisions, acceptance criteria, test inventory.
- [`docs/authoring.md`](docs/authoring.md) — writing, previewing and shipping a post.
- [`GLOSSARY.md`](GLOSSARY.md) — post types, series, write-up, deployment vocabulary.
- [`docs/adr/`](docs/adr/) — embedded content, derived write-up links, Go-served assets.
- [`docs/a11y-verification.md`](docs/a11y-verification.md) — the accessibility record.
- [`AGENTS.md`](AGENTS.md) — working agreement for agents on this repo.
