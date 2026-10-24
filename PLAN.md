# Portfolio Website — v1 Build Plan (archive)

> **This file is the v1 build history.** It records how the site was built through Phase 7. For the 2.0 public launch, read [`SPEC.md`](SPEC.md) — it supersedes this file wherever they disagree.
>
> What changed in 2.0: content is embedded in the binary instead of read from disk (`BLOGS_DIR`/`PROJECTS` are gone); `hx-boost` is removed; essays are a fourth post type; project write-up links are derived from posts; drafts are a preview-only publication state; load-more and `fsnotify` are not in 2.0. Architecture decisions are in [`docs/adr/`](docs/adr/).

A personal portfolio + blog built with **Go**, **html/template (tmpl)**, and **htmx**. Blog posts are written in **Markdown** and converted to HTML at startup (no database, no external CMS).

---

## 1. Goals & Requirements

- **Portfolio**: showcase projects with descriptions, tech stack, links (repo / live demo).
- **Blog** with three post types:
  - **Deepdives** — long-form posts going deep on a single topic.
  - **Project posts** — write-ups about projects; can be a **single post** or a **multi-part series**.
  - **NOW posts** — a snapshot of what you're currently working on, refreshed roughly monthly (inspired by nownownow.com).
- **Markdown workflow**: drop a `.md` file with frontmatter into a folder → it appears on the site automatically.
- **Server-rendered** with Go templates, enhanced with htmx for partial updates (no SPA).

---

## 2. Tech Stack

| Concern             | Choice                                                     | Why                                                                                                                                     |
| ------------------- | ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Language            | Go                                                         | Fast, single binary, great stdlib                                                                                                       |
| HTTP router         | `net/http` (Go 1.22+ ServeMux)                             | You only have a handful of routes; stdlib is enough. Swap in `chi` later if needed                                                      |
| Templating          | `html/template`                                            | Stdlib, auto-escapes HTML, composable layouts                                                                                           |
| Interactivity       | htmx (vendored in `public/`)                               | Partial swaps for blog filtering/navigation without a JS build step                                                                     |
| Markdown            | `github.com/yuin/goldmark`                                 | De-facto standard Go markdown renderer, extensible                                                                                      |
| Frontmatter         | `gopkg.in/yaml.v3` (+ `adrg/frontmatter` if preferred)     | Parse YAML metadata from each post                                                                                                      |
| Syntax highlighting | `github.com/alecthomas/chroma` via `goldmark-highlighting` | Server-side code highlighting, no client JS                                                                                             |
| CSS                 | **Pico CSS** _(recommendation)_                            | Classless-ish, semantic HTML looks good by default, built-in dark mode, **zero build step** — pairs perfectly with server-rendered tmpl |

**CSS alternatives** (decision point — pick one in Phase 6):

- **Pico CSS** (recommended): drop one file in `public/css`, get a clean look immediately, customize with CSS variables. Best effort-to-result ratio.
- **Tailwind (standalone CLI)**: more design control, utility classes inline in templates, but adds a build step to watch/rebuild CSS.
- **Hand-rolled CSS**: total control and no dependencies, but slower to get something polished.

---

## 3. Project Structure

Proposed layout (note: rename `internals` → `internal` — the Go compiler only enforces package privacy for directories named exactly `internal`; move `pkg/main.go` → `cmd/server/main.go`, since `pkg/` is conventionally for importable libraries, not executables):

```
portfolio-site/
├── PLAN.md
├── go.mod
├── embed.go                   # package portfolio: embeds templates/ + public/ into the binary
├── projects.yaml              # portfolio project data (featured flag, links, series)
├── cmd/
│   └── server/
│       └── main.go            # entrypoint: config, router wiring, server start
├── internal/
│   ├── content/
│   │   ├── post.go            # Post model + frontmatter struct
│   │   ├── loader.go          # scan blogs/, parse md → in-memory Index
│   │   ├── markdown.go        # goldmark setup, md → HTML
│   │   └── project.go         # projects.yaml loader
│   ├── site/
│   │   ├── handlers.go        # HTTP handlers
│   │   └── render.go          # template parsing/caching, render helpers
├── blogs/                     # content (markdown lives here)
│   ├── deepdives/
│   │   └── 2026-07-27-go-http-routing.md
│   ├── projects/
│   │   └── 2026-06-01-portfolio-part-1.md
│   └── now/
│       └── 2026-07-01-now.md
├── templates/
│   ├── layouts/
│   │   └── base.html          # <head>, nav, footer, htmx script
│   ├── pages/
│   │   ├── home.html
│   │   ├── projects.html
│   │   ├── blog_list.html
│   │   ├── blog_post.html
│   │   ├── series.html
│   │   └── now.html
│   └── partials/
│       ├── post_card.html     # one post in a list (reused by htmx swaps)
│       ├── post_list.html
│       └── series_nav.html    # prev/next within a series
└── public/                    # static assets, served under /static/
    ├── css/
    │   ├── pico.min.css
    │   └── custom.css         # your overrides / theme variables
    ├── js/
    │   └── htmx.min.js
    └── images/
```

---

## 4. Content Model

Every markdown file starts with YAML frontmatter:

```yaml
---
title: "How Go's ServeMux Routing Works"
date: 2026-07-27
type: deepdive # deepdive | project | now
slug: go-http-routing # optional; defaults to filename without date prefix
summary: "A tour of the new routing patterns in net/http."
tags: [go, http]
series: building-this-site # optional — only for multi-part project posts
seriesPart: 2 # optional — order within the series
draft: false # drafts are skipped (unless dev mode)
---
Markdown body starts here...
```

Rules:

- **`type`** comes from frontmatter (validated against the folder it's in: `blogs/deepdives/`, `blogs/projects/`, `blogs/now/`).
- **`series` + `seriesPart`**: project posts sharing the same `series` value are grouped and ordered by `seriesPart`, enabling prev/next navigation and a series index page. A project post _without_ `series` is a standalone post.
- **NOW posts**: only the **latest** NOW post is featured at `/now`; older ones stay accessible in the blog archive as a history of what you were doing.
- **Filename convention** `YYYY-MM-DD-slug.md` keeps the folder chronologically sorted; the date in frontmatter is the source of truth.

URL scheme:

| Route                   | Content                                                                               |
| ----------------------- | ------------------------------------------------------------------------------------- |
| `/`                     | Home: intro, featured projects, latest NOW excerpt, recent posts                      |
| `/projects`             | Portfolio project showcase (data-driven from a `projects.yaml` or hardcoded template) |
| `/blog`                 | All posts, newest first, with type filter chips                                       |
| `/blog?type=deepdive`   | Filtered list (htmx partial swap — see §6)                                            |
| `/blog/{type}/{slug}`   | Individual post, e.g. `/blog/deepdive/go-http-routing`                                |
| `/blog/series/{series}` | Series index: all parts of a project series in order                                  |
| `/now`                  | Latest NOW post                                                                       |

---

## 5. Markdown Pipeline

1. **Startup load** (in `internal/content/loader.go`):
   - Walk `blogs/` recursively, read every `.md` file.
   - Split frontmatter from body (`adrg/frontmatter` or manual split + `yaml.v3`).
   - Validate: required fields present, `type` matches folder, `seriesPart` present if `series` is.
   - Convert body → HTML via goldmark (enable: GitHub-flavored markdown extension, syntax highlighting, auto heading IDs for anchor links).
   - Store posts in an in-memory index:
     - `[]Post` sorted by date desc (for lists)
     - `map[type+slug]Post` (for detail pages)
     - `map[series][]Post` sorted by `seriesPart` (for series pages)
     - pointer to latest NOW post
2. **Fail loudly**: if a file fails to parse, log the error and refuse to start (or skip in dev mode) — better to catch content errors at deploy time than serve a broken page.
3. **Reload strategy** (pick one):
   - **Simple (recommended to start)**: restart the server on new posts. Fine for a personal site — publishing = git push + redeploy.
   - **Nice-to-have later**: `fsnotify` watcher that rebuilds the index on file changes, or an `AdminReload()` endpoint. Note it in the plan, don't build it first.
4. **Templates never see markdown** — handlers pass `template.HTML` (already-converted, trusted content) into `blog_post.html`.

---

## 6. htmx Usage

Keep htmx purposeful — enhance, don't rebuild the page in JS:

- **`hx-boost` on nav links**: full pages, swapped body — instant-feeling navigation with zero extra endpoints.
- **Blog type filter** on `/blog`: chips for _All / Deepdives / Projects / NOW_. Each chip issues `hx-get="/blog?type=X"` with `hx-target="#blog-content"` and `hx-push-url=true`. The handler returns:
  - the full page for normal requests, or
  - just the `partials/blog_list_fragment.html` fragment (filters + post list inside one `#blog-content` wrapper, single atomic swap) when `HX-Request` header is present.
- **"Load more" pagination** (once you have enough posts): a button with `hx-get="/blog?page=2"`, `hx-swap="beforeend"` to append the next batch of `post_card` fragments.
- Everything must **degrade gracefully without JS** — filters also work as plain links, pagination as plain links. htmx only smooths the experience.

---

## 7. Implementation Phases

Work through these in order; each phase ends in a runnable site.

### Phase 0 — Housekeeping

- [x] Rename `internals/` → `internal/`, move `pkg/main.go` → `cmd/server/main.go`.
- [x] `go get github.com/yuin/goldmark gopkg.in/yaml.v3 github.com/alecthomas/chroma/v2 github.com/yuin/goldmark-highlighting/v2` (add `adrg/frontmatter` if used).
- [x] Download `htmx.min.js` and `pico.min.css` into `public/` (vendored, no CDN dependency).

### Phase 1 — Server skeleton & base layout

- [x] `cmd/server/main.go`: ServeMux, static file serving (`/static/` → `public/`), listen on `:8080` (port from env var).
- [x] `internal/site/render.go`: parse all templates at startup (`template.ParseFS` + `embed` so the binary is self-contained), with a dev mode that re-parses per request.
- [x] `templates/layouts/base.html`: semantic HTML shell (header/nav/main/footer), Pico CSS, htmx script tag.
- [x] Stub home page rendering through the layout. Verify it serves.

### Phase 2 — Markdown engine

- [x] `internal/content/post.go`: `Post` struct + frontmatter parsing + validation.
- [x] `internal/content/markdown.go`: goldmark configured (GFM, highlighting, heading IDs).
- [x] `internal/content/loader.go`: directory walk → validated, sorted in-memory index.
- [x] Unit tests: parsing a valid post, missing frontmatter, bad type, series ordering.
- [x] Add 2–3 sample `.md` files (one per type, one 2-part series) as test content.

### Phase 3 — Blog routes & templates

- [x] `GET /blog` — list page with type filter chips (works as plain links first).
- [x] `GET /blog/{type}/{slug}` — post page: rendered markdown, date, tags, series nav (prev/next + "Part N of M" box linking to the series index) when applicable.
- [x] `GET /blog/series/{series}` — ordered list of parts with summaries.
- [x] `GET /now` — renders the latest NOW post.
- [x] 404 handler for unknown slugs (plus catch-all `"/"` fallback so every unknown path renders the styled `notfound.html`, with robots `noindex`).

### Phase 4 — Portfolio pages

- [x] Decide project data source: `projects.yaml` (title, description, stack, repo/demo links, image, featured flag) — easy to maintain, no template edits.
- [x] `GET /projects` — grid of project cards.
- [x] `GET /` — home: short bio, featured projects, latest posts, latest NOW excerpt.
- [x] Link project cards to their related project blog posts when a matching series exists.

### Phase 5 — htmx enhancement

- [x] Add `hx-boost` to nav.
- [x] Make filter chips use `hx-get` + `hx-target` with the `HX-Request` header check in the handler. _(shipped with MVP)_
- [ ] Add "load more" pagination if post count warrants it.
- [ ] Test with JS disabled to confirm graceful degradation.

### Phase 6 — Styling & polish

- [x] Confirm CSS choice (Pico recommended) and set a theme via CSS custom properties in `custom.css` (accent color, fonts, max width).
- [x] Style: post cards, type badges, series nav box, project grid. (Badges are monochrome bordered chips — matches the editorial concept.)
- [x] Syntax highlighting stylesheet (class-based Chroma theme in `custom.css`: `html.WithClasses(true)` in `markdown.go`, light + dark token palettes on `--code-bg`, all tokens ≥ 4.5:1; keys blue / strings warm brown / numbers green / keywords red for distinct YAML scanning).
- [x] Dark mode: dark-only site — `<html data-theme="dark">` forces the dark palette in `custom.css` regardless of OS setting. (A nav sun/moon toggle was tried and removed; the light palette variables remain in the stylesheet but are never activated.) _(Superseded by `SPEC.md` §5.1: one dark palette; light tokens are deleted.)_
- [x] Favicon + meta tags (Open Graph for link previews). Favicon is `public/images/favicon.svg` (served at `/favicon.ico` and `/static/`); every full page carries absolute `<link rel="canonical">` + `og:url` derived from the request host (honors `X-Forwarded-Proto`, so previews are correct with no env vars), plus an RSS autodiscovery link.

Design inspiration (screenshots, exports) lives in `design/` — gitignored via `.gitignore`, never committed. The current theme implements the brutalist-editorial NOW-page concept from `design/` using system font stacks only (no webfonts): heavy condensed display, monospace labels/body, serif card titles.

### Phase 7 — Extras (optional, post-launch)

- [x] RSS feed (`/feed.xml`) — generated from the post index (RSS 2.0, absolute links).
- [x] `sitemap.xml` — static pages + every post (`lastmod` from frontmatter date) + series indexes. `/robots.txt` serves `Allow: /` plus the absolute sitemap URL.
- [ ] `fsnotify` content hot-reload for local writing.

### Phase 8 — Deployment (Vercel native Go primary, container backup)

- [ ] `embed` templates + `public/` into the binary; `blogs/` + `projects.yaml` stay on disk (committed, read at startup via `BLOGS_DIR`/`PROJECTS` defaults). Binary is not fully self-contained by design. _(Superseded by `SPEC.md` §4.2: content is embedded too; `BLOGS_DIR`/`PROJECTS` are removed.)_
- [ ] Primary: Vercel native Go — Framework Preset `go`, entrypoint `cmd/server/main.go`, root `go.mod`, listen on `$PORT` (fallback `8080` locally). No Build/Install/Output overrides, no `vercel.json` for MVP. No env vars needed unless overriding content paths. Must verify `internal/` builds on preview (full-server build, not `/api` functions). _(Superseded by `SPEC.md` §7: content is embedded, `SITE_URL` is set at domain attach, and `PREVIEW_DRAFTS` is Preview-scoped.)_
- [x] Prod requirements for Vercel Fluid: `http.Server` timeouts + `signal.NotifyContext` graceful shutdown (30s `SIGTERM` grace), `GET /healthz`, `PORT` validation, security/logging middleware in Go (portable). Catch-all styled 404 is done (`mux.HandleFunc("/", s.notFound)` fallback + editorial `notfound.html` hero with link grid + robots `noindex`). Shipped: `cmd/server/port.go` validates `PORT` (1–65535, port 0 rejected, value named in the error) before listening; `http.Server` uses ReadHeaderTimeout 5s / ReadTimeout 10s / WriteTimeout 30s / IdleTimeout 2min; SIGTERM/Ctrl-C drains connections for 30s before forced exit; `GET /healthz` returns 200 `ok` (deploy smoke check); `internal/site/middleware.go` adds stdlib-only security headers (`nosniff`, `DENY` framing, `strict-origin-when-cross-origin`, CSP `script-src 'self'` — no inline JS shipped) on every route and `site.RequestLog(out io.Writer, …)` logs method/path/query/status/duration with the destination injected in `main.go` so it works on any host.
- [ ] Publish workflow: write post → commit → push → Vercel preview → promote to prod. Rollback via preview URL.
- [ ] Backups: none needed — content lives in git.
- [ ] Backup (do NOT commit unless native fails): `Dockerfile.vercel` / `Containerfile.vercel` OCI image (multi-stage `go build -o /server ./cmd/server` + `COPY blogs projects.yaml`, `CMD ["/server"]`, serves `$PORT`). Trigger if native build fails on `internal/`, needs system libs, or hits Function limits. Keeping the file out of root avoids Vercel auto-detecting container over native.

---

## 8. Definition of Done (MVP)

Phases 0–4 complete = MVP:

- Home, projects, blog list/detail, series, and `/now` pages all render server-side.
- Publishing a post = adding one markdown file and restarting.
- Series posts show prev/next navigation.
- Site looks clean on mobile and desktop with the chosen CSS.

Phase 5+ makes it feel fast and polished.
