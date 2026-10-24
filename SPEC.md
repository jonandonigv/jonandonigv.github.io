# Portfolio 2.0 — Build Specification

**Status:** accepted · build-ready · 2026-10-23
**Scope:** the first public launch of the portfolio on Vercel's free tier.
**Source of truth:** this document. It supersedes `PLAN.md` wherever they disagree; `PLAN.md` is kept as the v1 build history.
**Decisions trace:** every rule below comes from a resolved map ticket. Links are in [Appendix C](#appendix-c--decision-sources).
**Appetite:** 3–4 builder-days. The cut order is in [§8](#8-build-order-and-budget). Nothing here may add scope.

This spec is written to be executed without the author of the planning map present. If a rule is ambiguous, it is a bug in this document, not a licence to improvise.

---

## 1. Destination and launch bar

Portfolio 2.0 is an **evolution, not a rebuild**. The Go stack, the markdown-at-startup model, the brutalist-editorial identity and the dark-only palette stay. 2.0 fixes execution — accessibility, responsiveness, content model, authoring loop, deployment — and removes every trace of mock content.

The site ships when **all** of the following are true:

- [ ] Custom domain served over HTTPS; canonical, sitemap and RSS use the domain.
- [ ] WCAG 2.2 AA pass: keyboard, screen reader, reduced motion, 200 % zoom; every cell of `docs/a11y-verification.md` passes.
- [ ] Responsive from 320 px with no page-level horizontal scroll on any route.
- [ ] One real post published through the full loop: branch → preview → verify → promote → smoke.
- [ ] Rollback demonstrated on the production deployment.
- [ ] RSS, sitemap, canonical URLs, `robots.txt` and the styled 404 intact.
- [ ] Zero mock content. At least two real projects, all links public and working.
- [ ] `make check` clean and CI green on the production branch.

---

## 2. Launch IA and content

### 2.1 Routes

| Route | Content |
| --- | --- |
| `/` | Hero, then three columns: **Featured projects / Recent posts / Essays** |
| `/projects` | Every real project, grid of 4 per row, each card anchored `#<slug>` |
| `/blog` | All published posts, newest first, type filter chips |
| `/blog?type={type}` | Filtered list; full page or htmx fragment |
| `/blog/{type}/{slug}` | Post page, `type` ∈ `deepdive`, `essay`, `project`, `now` |
| `/blog/series/{series}` | Series index: ordered parts with summaries |
| `/now` | Latest NOW post |
| `/contact` | Static contact page |
| `/feed.xml`, `/sitemap.xml`, `/robots.txt`, `/favicon.ico`, `/healthz` | Unchanged surfaces |
| anything else | Styled 404 with `noindex` |

Nav: `Projects`, `Blog`, `Now`, `Contact`. The burger (`<details>`) owns those links below 768 px; the inline list is hidden. No `hx-boost`.

### 2.2 Home composition

Three columns, in DOM order: **Featured projects**, **Recent posts**, **Essays**.

- Featured: up to **3** featured projects. Three is a design target, not an invariant: render 2 when only 2 exist; omit the column when none. Never filler.
- Recent: the **4 newest** posts excluding both NOW and essays.
- Essays: the **3 newest** published essays.
- The three columns are disjoint.
- Each column has a more-link: `All projects →` (`/projects`), `All posts →` (`/blog`), `All essays →` (`/blog?type=essay`).
- NOW is not a home column; it keeps its nav link and `/now` page.

The grid reflows when a section is absent — no empty track. Use `repeat(auto-fit, minmax(0, 1fr))` at 768 px and up, not a fixed `repeat(3, …)`.

### 2.3 Purge list (launch-blocking)

Delete or remove:

- `blogs/deepdives/2026-06-20-mock-fourth-post.md`.
- `projects.yaml`: `Portfolio Site`, `MockPulse`, `MockForge`.
- Every `example.com` link in content.

Nothing else in the repo is mock. If a new placeholder is needed during the build, it goes in `internal/content/testdata/` and never ships.

### 2.4 Content inventory

| Item | State | Owner |
| --- | --- | --- |
| Mock post, MockPulse, MockForge, Portfolio Site entry | delete | build |
| DistribKV + RedProxy entries, descriptions rewritten | edit | author |
| DistribKV + RedProxy standalone `project` write-ups | write | author |
| Fresh NOW, dated at launch | write | author |
| Hero + contact copy | rewrite | author |
| Third real project | optional (design target) | author |

The **Building This Site** series stays typed `project`, keeps its URLs and series navigation, and has **no** `project:` field and no project entry. It is archive content, not showcase content.

Writing runs in parallel with the build from Day 1; the content must be in the preview by Day 4. Which post proves the publish loop is whichever real piece lands first — DistribKV, RedProxy or the fresh NOW.

---

## 3. Content model

### 3.1 Four types, one job each

| Type | Job | Folder | URL |
| --- | --- | --- | --- |
| `deepdive` | Explains how something works; the artifact is the spine. | `blogs/deepdives/` | `/blog/deepdive/{slug}` |
| `essay` | Argues a point or explores an idea; the argument is the spine. | `blogs/essays/` | `/blog/essay/{slug}` |
| `project` | Accounts for something built; optionally linked to a showcase project. | `blogs/projects/` | `/blog/project/{slug}` |
| `now` | Dated snapshot of work, reading, and what's next. | `blogs/now/` | `/blog/now/{slug}` |

Boundary test, essay vs deepdive: **strip the code — if the argument still stands, it's an essay; if the post collapses, it's a deepdive.** A project post is distinguished by ownership framing and the optional `project:` link, not by topic.

Glossary definitions live in `GLOSSARY.md`; do not invent synonyms in code, templates or docs.

### 3.2 Frontmatter schema

```yaml
---
title: "How Go's ServeMux Routing Works"
date: 2026-07-27
type: deepdive            # deepdive | essay | project | now
slug: go-http-routing     # optional; defaults to the filename slug
summary: "A tour of the new routing patterns in net/http."
tags: [go, http]          # optional
series: building-this-site # optional; project posts only
seriesPart: 2             # required with series; positive
project: distribkv        # optional; project posts only
draft: false              # optional; publication state, not a type
---
```

| Field | Rule |
| --- | --- |
| `title` | Required, non-blank. |
| `date` | Required, `YYYY-MM-DD`. Source of truth for ordering; **not** validated against the filename. |
| `type` | Required, one of the four values, and must match the folder it sits in (`essays/` ⇒ `essay`). |
| `slug` | Optional, `[a-z0-9-]+`, unique per type. Defaults to the filename without the date prefix. |
| `summary` | **Required for all four types**, non-blank. Feeds cards, home columns, RSS descriptions and `og:description`. |
| `tags` | Optional. |
| `series` | Project posts only. A series name shared by parts. |
| `seriesPart` | Required when `series` is set, positive integer. Forbidden without `series`. |
| `project` | Project posts only. Must match a `slug` in `projects.yaml`. |
| `draft` | Optional. Excluded from the index unless `PREVIEW_DRAFTS=true`. |

Filename convention: `blogs/{folder}/YYYY-MM-DD-slug.md`, slug `[a-z0-9-]+`. Unknown frontmatter keys are errors.

### 3.3 Validation

All content is validated at startup. **Invalid content is fatal in every environment, including `DEV=true`.** There is no skip mode.

Mechanics:

- Strict decoding: `yaml.Decoder.KnownFields(true)`. A typo'd key is an error, not a dropped field.
- Errors are collected across the corpus with `errors.Join`; startup reports **every** broken file at once.
- Every error names the path relative to the content root and the field.
- Drafts are validated exactly like published posts, even when they are excluded from the index.

Required messages (shape, not exact prose):

```
blogs/essays/2026-10-01-x.md: field "summary": required
blogs/essays/2026-10-01-x.md: type "deepdive" does not match folder "essays"
blogs/essays/2026-10-01-x.md: field "project": only allowed on type "project"
blogs/essays/2026-10-01-x.md: field "slug": duplicate "x" for type "essay" (also used by blogs/essays/2026-09-01-x.md)
blogs/projects/2026-09-01-y.md: field "project": unknown project "distrib-kv"
blogs/projects/2026-09-01-y.md: field "series": parts of series "distribkv" disagree on project ("distribkv" vs "redproxy")
```

Also enforced:

- Folder/type mismatch (including a `.md` file outside a known type folder, and an unknown directory under `blogs/`).
- Duplicate `type/slug`, naming both files. The same slug under different types is legal.
- Duplicate `seriesPart` within a series, naming both files.
- `project` slug format and existence in `projects.yaml`; a project referenced by no post is legal.
- Every part of a multi-part series declares the **same** `project` value, or none.

Startup wiring: `log.Fatalf("load content:\n%v", err)` so the full list is one log entry.

### 3.4 `projects.yaml`

```yaml
projects:
  - slug: distribkv
    title: DistribKV
    description: "..."
    stack: [go, raft, grpc]
    repo: https://github.com/jonandonigv/distribKV
    demo: ""                # optional
    image: ""               # optional
    featured: true
```

- `slug` is **required**, `[a-z0-9-]+`, unique. It is the join key with posts and the `#anchor` on `/projects`.
- `series` is **removed** from the schema. Posts are the sole source of truth for write-up links.
- `title` required. `description`, `stack`, `repo`, `demo`, `image`, `featured` as today.
- Unknown keys are errors (`KnownFields(true)`).
- Errors name `projects.yaml` and the project title or index, e.g. `projects.yaml: project 2 ("RedProxy"): field "slug": duplicate "redproxy"`.

### 3.5 Write-up resolution (two-phase load)

`content.Load` does not know about projects. Project links are resolved after both files are parsed:

```go
idx, err      := content.Load(contentRoot, content.LoadOptions{IncludeDrafts: includeDrafts})
projects, err := content.LoadProjects(contentRoot)
projects, err  = content.LinkProjects(idx, projects) // validates refs, fills WriteUpURL
```

Resolution rule, per project slug:

1. If any **series** contains a published post with `project: <slug>`, pick the series whose newest part has the latest date → link to its **series index**.
2. Otherwise, pick the **newest standalone** post with `project: <slug>` → link to that post.
3. Otherwise, no write-up link.

A series is the canonical write-up; individual parts never link from a card. Drafts are absent from the index in production, so a draft-only write-up resolves to no link. The post page links back to `/projects#<slug>` whenever its `project` is set.

### 3.6 Index and queries

The index keeps its shape — sorted slice, `type/slug` map, series map, latest NOW pointer — with these additions:

- `Post.Project string` and an unexported `sourcePath` (relative to the content root, e.g. `blogs/essays/x.md`) used in error messages.
- Essays are a first-class type; `ByType(TypeEssay)` powers the home column and filter.
- `RecentExcluding(n int, types ...Type) []Post` replaces `RecentNonNow`; home Recent is `RecentExcluding(4, TypeNow, TypeEssay)`.
- `Published() []Post` returns the posts crawler surfaces may expose. RSS and the sitemap use it so drafts never leak, even when the index was built with `LoadOptions.IncludeDrafts`.
- Sorting is deterministic: date descending, then slug ascending on equal dates.
- `Project.WriteUpURL string` and `Project.WriteUpKind` (`series` / `post` / none) are populated by `LinkProjects`; `Project.Series` is deleted.

### 3.7 Publication states and drafts

- Default load excludes drafts. A draft URL 404s in production.
- `PREVIEW_DRAFTS=true` includes drafts in the blog list, home columns, series index and at their direct URL.
- Drafts carry a monochrome `Draft` badge on cards and a banner on the post page.
- Draft pages send `<meta name="robots" content="noindex">`.
- `/now` keeps serving the newest **published** NOW post; a draft NOW stays in the blog list and at its direct URL.
- Drafts never appear in RSS or sitemap.
- `PREVIEW_DRAFTS=true` together with `VERCEL_ENV=production` refuses to start.
- Accepted exposure: `go:embed` cannot filter, so draft markdown and images ship inside the production binary. Nothing secret goes in a draft. This is recorded as an addendum to ADR-0001.

---

## 4. Architecture

### 4.1 Decision matrix

Verdicts: **Keep** (no change), **Change** (2.0 work), **Risk** (keep, exposure named), **Cut** (not in 2.0).

#### Routing, runtime, ops

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| stdlib `ServeMux` (Go 1.22+ patterns) | Keep | `chi` buys route groups and middleware chaining we don't use. |
| Route shape `/blog/{type}/{slug}` + `/blog/series/{series}` | Keep | `essay` slots in unchanged. |
| Catch-all styled 404 with `noindex` | Keep | Every unknown path stays on-brand. |
| Stdlib middleware: security headers + request log | Keep | Portable; revisit CSP only if inline JS appears. |
| Timeouts, 30 s graceful shutdown, `PORT` validation, `/healthz` | Keep | Matches the Vercel free-tier runtime. |
| Plain-text `/healthz` | Keep | Deploy smoke check without parsing HTML. |

#### Rendering

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| `html/template` + `ParseFS`/`embed` | Keep | Stdlib, auto-escaping, self-contained binary. |
| Per-page template sets; dev re-parses per request | Keep | Template edits in dev don't need a restart. |
| Buffer-then-write render | Keep | Template errors become a clean 500. |
| `HX-Request` branch for fragments | Keep | One handler; add focus + status per §5. |
| `map[string]any` view data | **Change** | Typed per-page structs with embedded `Page`; ~1–2 h. |
| Thin handlers, logic in `internal/content` | Keep | Move card/view shaping into content queries. |
| Add `asset` template func + conditional static cache headers | **Change** | Replaces the manual `?v=10`; ~1 h. |

#### Content

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| YAML frontmatter, manual delimiter split + `yaml.v3` | Keep | `adrg/frontmatter` adds a dependency for no gain. |
| Markdown → HTML at startup | Keep | No per-request parse. |
| goldmark + GFM + Chroma classes + heading IDs | Keep | Class-based output is what `custom.css` themes. |
| In-memory index | Keep | Extend with essays and project resolution. |
| No database | Keep | Content is git. |
| On-disk content read with `os.ReadFile` | **Change** | Embed `blogs/` + `projects.yaml`; loaders take `fs.FS`; `os.DirFS` only when `DEV=true`. ~2–3 h. |
| Fail-loud startup validation | Keep | Extend rules in §3.3; fatal in every environment. |
| Drafts skipped by the loader | Keep | Visibility switch is `PREVIEW_DRAFTS` (§6). |
| Startup-only load, restart-on-save | Keep | No watcher. |
| Duplicate slug detection per type | Keep | Extend to project slugs. |
| Four-type content model + required `summary` + `project:` join | **Change** | Decided in the content-model ticket; ~1–1.5 days. |
| Two-phase load + project cross-validation | **Change** | `Load` → `LinkProjects`; ~2–3 h. |

#### Interactivity and CSS

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| htmx vendored, progressive enhancement only | Keep | Every path works as a plain link. |
| `hx-boost` on the nav | **Change** | Remove it (focus/scroll/AA edge cases). Keep the `isBoosted` guard and its test. |
| Blog filter chips with one atomic fragment swap | Keep | Add focus + `aria-live`; still plain links without JS. |
| "Load more" pagination | **Cut** | Not warranted at launch. |
| No JS build step | Keep | |
| Pico CSS + one custom stylesheet, dark-only, system fonts | Keep (risk) | AA failures originate in Pico defaults; overrides in §5, not a Pico replacement. |

#### SEO and static assets

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| In-process RSS / sitemap / robots / favicon | Keep | Always in sync with the index. |
| Absolute URLs derived from the request | **Change** | Optional `SITE_URL` override; request host stays the fallback. ~0.5 h. |
| Per-page canonical + OG tags + 404 `noindex` | Keep | |
| `/static/` served by Go (`FileServerFS`) | Keep (risk) | Every asset is an invocation on Vercel; accepted, CDN move post-launch. |
| Manual `?v=` cache bust on `custom.css` | **Change** | Startup content hash for CSS/JS; `immutable` only for versioned URLs. |

#### Dependencies and deployment

| Decision | Verdict | Cost / rationale |
| --- | --- | --- |
| 5 modules (goldmark, highlighting, Chroma, yaml.v3, regexp2) | Keep / freeze | **No new dependencies** in 2.0. Reject `fsnotify`, `adrg/frontmatter`, view/template libraries. |
| Go 1.26.3 on Vercel's Go runtime (Beta) | Risk | Verify on the first preview; contingency is the container, not a stack change. |
| No `vercel.json`, zero-config Go | Keep | Confirm framework detection in the first build log. |
| Static contact page, no form backend | Keep | Nothing to operate. |

### 4.2 Content delivery: embed at build time

Production content is embedded; dev reads disk. This is **ADR-0001**.

```go
// embed.go
//go:embed blogs projects.yaml
var contentFS embed.FS

// Content returns the repo-root content filesystem: blogs/ + projects.yaml.
func Content() fs.FS { return contentFS }
```

`cmd/server/main.go`:

```go
var contentRoot fs.FS = portfolio.Content()
if dev {
    contentRoot = os.DirFS(".")
}
idx, err := content.Load(contentRoot, content.LoadOptions{IncludeDrafts: previewDrafts})
```

- `content.Load(root fs.FS, opts LoadOptions)` walks `blogs/` with `fs.WalkDir`, reads with `fs.ReadFile`, and records source paths as `blogs/...`.
- `content.LoadProjects(root fs.FS)` reads `projects.yaml` from the root.
- `DEV=true` selects `os.DirFS(".")` for content, templates and static assets, and re-parses templates per request.
- `BLOGS_DIR` and `PROJECTS` are **removed**. They are not read anywhere.
- No `vercel.json` and no `includeFiles`. Content-only changes ship by deploy, which is already how the site publishes.

### 4.3 Env vars

| Variable | Scope | Default | Behaviour |
| --- | --- | --- | --- |
| `PORT` | platform / local | `8080` | Validated 1–65535; port 0 rejected; named in the error. |
| `DEV` | local only | `false` | Disk content + templates/static from disk; per-request template parse. |
| `PREVIEW_DRAFTS` | local + Vercel **Preview** | `false` | Includes drafts. Refuses to start with `VERCEL_ENV=production`. |
| `VERCEL_ENV` | platform | unset | Preview noindex header + production draft guard. |
| `SITE_URL` | production (set at domain attach) | unset | Absolute base for canonical/sitemap/RSS/robots. Validated at startup. |

Exactly one Vercel env var at launch: `PREVIEW_DRAFTS=true` on Preview. `SITE_URL` is added when the domain is attached.

### 4.4 Canonical host

- `SITE_URL`, when set, is the absolute base: `scheme://host[:port]`, no trailing slash, no path. Invalid values are fatal at startup.
- When unset, the base is derived from the request (`X-Forwarded-Proto`, then `Host`) as today, so previews are self-canonical.
- Canonical URLs keep the query string, so filtered list pages are self-canonical.
- `robots.txt`'s `Sitemap:` line and every RSS/sitemap link use the same base.
- On preview deployments (`VERCEL_ENV=preview`), middleware adds `X-Robots-Tag: noindex`. Production does not.

### 4.5 View models

Replace `map[string]any` with typed structs. The shared `Page` embeds into every page model; its fields promote, so templates keep using `.Title`, `.Description`, etc.

```go
package site

type Page struct {
    Title       string
    Description string
    OGType      string // "website" | "article"
    Canonical   string
    NoIndex     bool
}

type HomePage struct {
    Page
    Featured []ProjectCard
    Recent   []content.Post
    Essays   []content.Post
}

type BlogListPage struct {
    Page
    Posts      []content.Post
    Filter     string // "" | "deepdive" | "essay" | "project" | "now"
    FilterName string // "All posts" or the visible chip label
    Status     string // "Showing N posts"
    HX         bool   // true only in a fragment response; emits autofocus on the active chip
}

type PostPage struct {
    Page
    Post    content.Post
    Nav     *seriesNav
    Project *content.Project // set when Post.Project resolves; renders the /projects#<slug> backlink
}

type SeriesPage struct { Page; Name string; Parts []content.Post }
type ProjectsPage struct { Page; Rows [][]ProjectCard }
type NowPage struct { Page; Post content.Post }
type ContactPage struct{ Page }
type NotFoundPage struct{ Page }

// ProjectCard is a catalogue project in a page context. Level is 2 directly
// under a page h1 and 3 inside a home column under its section h2; Anchor
// emits the /projects#<slug> target.
type ProjectCard struct {
    content.Project
    Level  int
    Anchor bool
}
```

`ProjectCards(projects, level, anchor)` wraps a slice for the handlers; card heading level travels in the view data, never hard-coded in the shared partial.

Card heading level is contextual: project cards use `h2` on `/projects`, `/contact` and 404 (directly under the page `h1`) and `h3` inside a home column (under its section `h2`). Pass the level in the card view data; do not hard-code one level in a shared partial.

### 4.6 Asset versioning

- At startup, hash every `public/css/*.css` and `public/js/*.js` with SHA-256; the version is the first 8 hex characters.
- A template func `asset(path string) string` returns `/static/<path>?v=<hash>`. `base.html` uses it for `pico.min.css`, `custom.css` and `htmx.min.js`. The manual `?v=10` is removed.
- `/static/` is served by a wrapper around `http.FileServerFS`:
  - `?v=` matching the current hash → `Cache-Control: public, max-age=31536000, immutable`.
  - Otherwise → `Cache-Control: public, max-age=300`.
  - Images and favicon keep a short max-age; the favicon's 1-day cache is unchanged.
- Unknown files keep the FileServer's own 404.

### 4.7 htmx scope

- Remove `hx-boost="true"` from the header nav.
- Keep the filter swap: `hx-get`, `hx-target="#blog-content"`, `hx-swap="outerHTML"`, `hx-push-url="true"`, one atomic `#blog-content` wrapper.
- Keep the `HX-Request` / `HX-Boosted` branch and its test; the boosted branch becomes unreachable but harmless.
- The fragment renders identically to the list area of the full page.
- Focus returns to the active chip; the result count is announced from a status region outside `#blog-content` (§5).
- No load-more, no other htmx interactions.

### 4.8 Handlers

Handlers stay parse → call → render. New rules:

- `blogList`: valid types are the four `content.Type` values; an unknown `?type=` returns 400. The fragment response is the same view model as the full page.
- `blogPost`: resolves a series nav with `Position` (`before` / `after`) so the two asides can be named distinctly.
- `home`: builds Featured (cap 3), Recent (`RecentExcluding(4, now, essay)`), Essays (`ByType(essay)` first 3).
- `projectsPage`: rows of 4; each project needs a stable `id` anchor.
- Draft badges require `Post.Draft` on the page and card view data.
- Typed models throughout; no `map[string]any`.

### 4.9 Markdown pipeline

- Keep goldmark GFM, auto heading IDs, Chroma classes.
- `toHTML` also validates body headings via a goldmark AST walk:
  - No `h1` inside a body.
  - The first body heading must be exactly `h2`; no level may skip more than one.
  - A violation is a content error naming the file, e.g. `blogs/essays/x.md: body heading level 1 is not allowed; start at h2`.
- Every `pre.chroma` gets `tabindex="0"`. Implement with a Chroma `PreWrapper` (`chromahtml.WithPreWrapper`) that emits `<pre class="chroma" tabindex="0">`; covered by a Go test.
- Tables must have `<th>` header cells; GFM already guarantees a header row.
- Post pages wrap the rendered body in `<div class="post-body">` so prose and code styling applies (the v1 post page lacked this; `/now` already has it).

---

## 5. Accessibility and responsive contract

Target: **WCAG 2.2 AA**, dark-only, no JS build step. This section is acceptance criteria, not inspiration.

### 5.1 Palette and contrast

One palette. **Merge the dark token set into `:root`**, then **delete** the dormant light tokens, the `prefers-color-scheme: dark` block and the light Chroma token set. Set `color-scheme: dark`. `data-theme="dark"` may stay as a marker; nothing may switch palettes.

| Pair (dark) | Ratio | Use |
| --- | --- | --- |
| `--ink` `#f2ede1` on `--paper` `#161310` | 15.84:1 | body, headings |
| `--muted` `#a39c8b` on `--paper` | 6.77:1 | eyebrows, summaries, footer |
| `--muted` on `--code-bg` `#221e17` | 6.07:1 | Chroma comments |
| `--muted` on `.hl` composite `#24382a` | 4.59:1 | comments on highlighted lines (floor) |
| `--accent` `#2fbf8f` on `--paper` | 7.90:1 | focus ring, dot |
| `--paper` on `--accent` | 7.90:1 | **selection text** |
| `--ink` background with `--paper` text | 15.84:1 | active chip |
| `--line-strong` `#6f6a5e` on `--paper` | 3.44:1 | **inactive chip boundary** |
| `--line` `#2e2a22` on `--paper` | 1.30:1 | decorative rules only — never a control boundary |

Add `--line-strong` and use it for `.filters a` borders. Keep `--line` for separators. Any palette change re-runs this table.

`::selection` must be **paper on accent**, not ink on accent:

```css
::selection { background: var(--accent); color: var(--paper); } /* 7.90:1 */
```

### 5.2 Global contract — every page

**Shell**

- `<html lang="en" data-theme="dark">`; `color-scheme: dark`; theme-color `#161310`.
- Skip link is the **first focusable element** in `<body>`: `<a class="skip-link" href="#main">Skip to content</a>`. Visually hidden until `:focus-visible`, then pinned above the header.
- `<main id="main" tabindex="-1">`; `main:focus { outline: none }` (a container, not a control).
- Header nav `aria-label="Site"`; **one** `<nav>` holds both the desktop list and the burger list, with only one exposed at a time.
- Exactly one `<h1>` per page; headings descend without skipping. Post bodies start at `h2` and never contain `h1`.
- Footer is the only `contentinfo`.
- `<title>` is unique per page; description is present.

**Focus**

```css
:where(a, summary, button, [tabindex="0"]):focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
  box-shadow: none !important;
}
```

The `!important` is required to beat Pico's 1.99:1 `--pico-primary-focus` ring. The indicator is ≥3:1 against both control and surface. Programmatic focus targets use `tabindex="-1"` and are excluded from the ring rule. Nothing is sticky or fixed, so 2.4.11 holds.

**Controls and links**

- Pointer targets ≥24×24 CSS px: burger 40×42, chips ≥29 px tall, nav links ~43 px. Do not shrink padding to solve reflow.
- Repeated card-footer labels carry project context: `Code — DistribKV`, `Live — RedProxy`, `Write-up — Portfolio Site` (`aria-label` or a visually hidden suffix). A bare `Code / Live / Write-up` list fails 2.4.4 in the rotor.
- No `target="_blank"`; if one is ever added, its name must say so.
- Images: meaningful `alt`; decorative `alt=""`; `max-width:100%; height:auto`.

**Motion**

```css
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation-duration: .01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: .01ms !important;
    scroll-behavior: auto !important;
  }
}
```

Pico's 0.2 s transitions are the only motion. No new motion without a reduced-motion fallback.

**No JS**

Nav and burger (`<details>`) work; every chip is a real link to `/blog?type=…`; every post, series, project and contact link works; nothing is hidden behind htmx. The only lost behaviour is focus retention and the result-count announcement.

**Text resilience**

- `overflow-wrap: break-word` on `.display`, `h1`–`h3`, `.post-card-title`, `.project-card h3`, `.series-nav a`, `.tag`, `.badge`, `.brand`, `.site-links a`, and `.post-body` prose/links — **not** on `pre`.
- Bodies must not open with `h1`, must not skip heading levels, and tables must have `<th>` cells. A table that can overflow gets its own focusable scroll wrapper; no table may force page-level horizontal scroll.
- `pre.chroma` scrolls internally (`overflow-x:auto`) and is keyboard-scrollable (`tabindex="0"`). Inline code does not scroll.

### 5.3 Responsive contract

Breakpoints match Pico: **768 px** and **1024 px**. Test at **320, 375, 768, 1024, 1440**.

| Width | Nav | Home | Projects | Filters | Series prev/next |
| --- | --- | --- | --- | --- | --- |
| **320–767** | brand + burger, inline links hidden | 1 column | 1 column | wrap to multiple rows | stacked, one link per row |
| **768–1023** | inline links, burger hidden | 3 columns, labels **1rem** | 2 columns | wrap if needed | side by side when they fit |
| **≥1024** | inline links | 3 columns, labels 1.25rem | 4 columns | single row when it fits | side by side |

Rules:

- `.filters { flex-wrap: wrap; row-gap: .5rem; }` closes the 320 px 338→320 overflow.
- `.site-links { margin-right: 0; }` neutralises Pico's `nav ul:last-of-type` negative margin (the 768–1360 px header overflow).
- Delete `white-space: nowrap` from `.home-col .section-label`; labels may wrap. Use 1rem between 768–1023 so "Featured projects" fits at 768 without `nowrap`.
- `.series-nav nav { flex-direction: column; }` below 576 px.
- Home columns reflow when a section is absent — `repeat(auto-fit, minmax(0, 1fr))` or equivalent, verified with a fixture that has no essays.
- Container stays `max-width: 68rem`; no layout change at Pico's 1280/1536 breakpoints.
- **No page-level horizontal scroll at any width**: `document.documentElement.scrollWidth === document.documentElement.clientWidth` on every route. The only internal scrollers are `pre.chroma` and explicitly wrapped wide tables.
- **200 % zoom** and the 1.4.12 text-spacing overrides lose nothing and cause no overlap; labels may wrap to two lines.

### 5.4 Page-by-page acceptance

| Route | Structure and screen reader | Keyboard and state | Responsive |
| --- | --- | --- | --- |
| `/` | One `h1`; three `<section>`s each with an `h2` (Featured projects / Recent posts / Essays); cards `h3`; absent section leaves no empty track; card links named with project context | DOM order = visual order; no trap; skip link lands on main | 1 col <768; 3 cols ≥768; labels 1rem 768–1023; no overlap under text spacing; 320 no h-scroll |
| `/projects` | `h1`; each project card title is `h2`; stack tags are text; empty state present | Footer links named per project; no focus traps | 1 / 2 / 4; long titles and tags wrap; 320 |
| `/blog` and every `?type=…` | `h1`; a heading naming the list (`h2`, visible or `.sr-only`) so card `h3`s do not skip; chips in a named `role="group" aria-label="Filter posts by type"`; "All posts"; exactly one `aria-current="true"` | Chips tabbable in order; Enter swaps list; **focus returns to the active chip**; `role="status"` announces "Showing N posts"; full-page chips are plain links | 5 chips wrap at 320 with no cut-off; fragment renders identically to the list area |
| Post `/blog/{type}/{slug}` | `h1` = title; body starts at `h2`; no `h1` in body; two series blocks are `<aside>`s with **unique** names (`Series navigation before post` / `Series navigation after post`), each containing a named `<nav>`; project backlink to `/projects#<slug>` | Code blocks reachable and arrow-scrollable; series prev/next reachable; no external-tab traps | Long titles wrap; code scrolls internally; series links stack <576; 320 |
| `/blog/series/{series}` | `h1`; ordered list of parts; long names wrap; dates are text | Part links only | 320; summaries wrap |
| `/now` | `h1`; `h2+` body; same body rules as a post | — | Same as post |
| `/contact` | `h1`; card titles `h2`; email/GitHub/X/LinkedIn links | No new-tab surprise; accessible names are the visible addresses/handles | Single column at 320; grid auto-fits; long addresses wrap |
| `404` | `h1`; card titles `h2`; `noindex` stays | Links | 320 |

Implementation notes:

- The `/blog` list heading may be `.sr-only` ("All posts", "Essays", …); the visible `h1` is "Blog".
- A series post renders the series block twice; use the before/after suffixes.
- Card heading level is contextual — see §4.5.

### 5.5 Filter swap: focus and status

The v1 swap drops focus to `<body>` and announces nothing. Fix, without changing the single-swap wrapper:

- The active chip in the fragment carries `autofocus` **only when `HX-Request` is present**. Full pages never emit it.
- The full page contains a persistent `<p id="blog-status" role="status" class="sr-only">Showing N posts</p>` **outside** `#blog-content`.
- The fragment updates it out of band with `hx-swap-oob="true"`.
- The `#blog-content` wrapper is preserved; chips, list and count render identically full-page and fragment.
- Back navigation returns to the previous filter (htmx `hx-push-url`).

A live region inserted with the swapped subtree is not reliably announced — it must already exist in the page.

### 5.6 Verification and gate

**Browser tooling (no new toolchain)**

- **axe DevTools** on every route at 1440 and 375: gate on **zero critical/serious**; fix every moderate or record it as intentional with a reason.
- **Lighthouse** accessibility on `/`, `/blog`, one post, `/projects`: no failed accessibility audits (100 target).
- **WAVE** second opinion; **Nu** advisory for duplicate IDs and structural errors. Judge only the full-page DOM — `hx-*` attributes and fragment-only `autofocus` are expected noise.
- **Reflow** on every route at 320/768/1024/1440: `scrollWidth === clientWidth`.
- **Text spacing**: inject `line-height:1.5`, `letter-spacing:.12em`, `word-spacing:.16em`, `p{margin-bottom:2em}`; re-run reflow and check for overlap at 768 and 320; repeat at 200 % zoom.
- **Reduced motion**: emulate the preference; computed transition/animation durations ≤ 0.01 s.
- **Contrast**: sample each pair in §5.1 once; re-run on any palette change.

**Keyboard pass**, per page template at **375 px and 1024 px**, JS on and off:

1. Tab from the URL bar: the skip link is first; Enter jumps to `<main>`.
2. Every stop has a visible ring ≥3:1; order matches visual order; no trap; focus never lands on `BODY` mid-page.
3. Burger at 375: Enter/Space opens; Tab enters the four links; activating a link navigates and closes the menu; the summary is reachable again.
4. Filters: Tab to a chip, Enter; the list swaps, the **active chip keeps focus**, the count is announced; Back returns to the previous filter.
5. Post: code blocks are in the tab order and scroll with arrow keys; series links are reachable before and after the body.
6. Footer links reachable; nothing is obscured (nothing sticky).

**Screen-reader pass**: VoiceOver + Safari, one page per template (home, blog list with a filter active, post, series, now, contact, 404):

- Rotor → Landmarks: one "Site" nav, one main, named series asides/navs; no unnamed groups.
- Rotor → Headings: exactly one `h1`; no skipped levels; the list heading names the current view.
- Rotor → Links: "All posts", the chip labels and the card links make sense out of context.
- Activate a filter: focus lands on the active chip and "Showing N posts" is announced.
- Load the same page with JS disabled: nav, burger, filters-as-links and all content still work.

**Go structural regression tests** (red-first, alongside the change) — `internal/site`:

- skip link is the first focusable element and `#main` exists with `tabindex="-1"`;
- header nav has `aria-label="Site"`;
- exactly one `h1` per page and no skipped heading levels (parse rendered HTML);
- post body contains no `h1` and its headings start at `h2`;
- filter group is named, says "All posts", has exactly one `aria-current="true"`;
- HX fragment: `autofocus` on the active chip only in the fragment; full pages never emit it;
- full page carries the persistent `#blog-status[role=status]`; fragment carries the out-of-band update; the single `#blog-content` wrapper survives;
- series blocks have distinct `aria-label`s;
- project-card footer links carry project-context names;
- every `pre.chroma` has `tabindex="0"`;
- long-title / many-tag / long-code-line fixture renders complete text (no truncation);
- preview (`VERCEL_ENV=preview`) sets `X-Robots-Tag: noindex`; production does not.

`internal/content`:

- a body heading starting at `h1` is rejected; a skipped level is reported;
- the rendered body never contains `h1`.

**Stress fixtures** live in `internal/content/testdata/stress/` (long title, unbroken URL/code line, 12 tags, long series and part names). Tests render them; they never ship.

**Record**: create `docs/a11y-verification.md` at build time with:

- an environment header: commit SHA, date, macOS version, Safari/VoiceOver, Chrome, axe/Lighthouse versions;
- one row per route × check (axe, reflow 320/768/1024/1440, text spacing, keyboard 375/1024, VoiceOver, no-JS) with explicit pass/fail;
- any accepted exception with a link and reason (target: none at launch).

**Pass = every cell passes and the six v1 AA failures are closed**: focus ring contrast, chip border contrast, selection contrast, `/blog` 320 px reflow, header 768–1360 px reflow, section-label `nowrap` text-spacing failure. The launch issue/PR links the record.

---

## 6. Authoring and publish loop

Git-based; no in-browser editing, no watcher.

### 6.1 Local loop

```bash
make dev     # DEV=true PREVIEW_DRAFTS=true go run ./cmd/server
make test    # go test ./...
make check   # test + go vet ./... + gofmt -l (must print nothing)
```

- Content loads once at startup. Editing markdown, frontmatter, series or project links requires a restart.
- `DEV=true` keeps templates, CSS, JS and `public/` images live per request.
- No `fsnotify`, no `air`. Restart is the deliberate mechanism.
- `docs/authoring.md` is created at build time and covers: file naming, frontmatter fields, drafts, image paths and alt text, preview checklist, ship path, and how validation errors read. It must match the Makefile and this spec.

### 6.2 Images

- Path: `public/images/posts/<slug>/<file>`, referenced in markdown as `/static/images/posts/<slug>/<file>`.
- Example: `![Request flow through the mux](/static/images/posts/go-http-routing/flow.png)`.
- Alt text required for informative images; empty alt for decorative. A documented rule, not machine-enforced.
- No resize/format/hash pipeline; the author exports a sensibly sized WebP/PNG/JPEG. Startup hashing is CSS/JS only.
- No cover/hero image field in 2.0.

### 6.3 Ship path

| Step | Author does | Deploy does |
| --- | --- | --- |
| Local | write/edit, `make dev`, proofread the draft | n/a |
| Branch | `post/<slug>` off the **production branch** | n/a |
| Preview | push; open a PR with the diff + preview link | Vercel preview build; drafts visible; `noindex` |
| Verify | preview checklist below | n/a |
| Publish | squash-merge to the production branch | Vercel production deploy |
| Smoke | post URL, `/healthz`, feed, sitemap | serves embedded content |
| Rollback | Instant Rollback to the previous production deployment | alias reverts; content reverts with the binary |

Preview checklist:

- post renders; title, date, summary, tags correct;
- draft absent from RSS/sitemap; draft page `noindex`;
- images load at desktop and 320 px, no horizontal scroll;
- internal links resolve; series prev/next and series index correct;
- meta/OG/canonical correct for the post.

Production smoke: post 200, feed/sitemap include it, `/healthz` 200, no draft URLs.

Timing: preview build ~1–3 minutes; promotion in seconds; whole loop under ~10 minutes including checks.

### 6.4 Failure surfaces

- `go build` does not validate content; parsing happens at process start. Bad content is a **runtime** failure.
- Three gates: (1) local `go run` fails before serving; (2) `go test ./...` loads the real corpus and parses every template; (3) preview deploy returns 500s with `load content: <file>: field …` in Runtime Logs while production is untouched.
- Tests added in the build: corpus load + template parse; asset-reference existence; internal `/blog/...` link resolution against the index. External links stay manual.
- CI: GitHub Actions runs `gofmt -l`, `go vet ./...`, `go test ./...` on PRs to the production branch (§7.4).

### 6.5 Acceptance criteria

- Default load excludes drafts; a draft URL 404s in production. **Test.**
- `PREVIEW_DRAFTS=true` includes drafts in lists/home/series and at their URL, badged, with a banner and `noindex`; feed and sitemap still exclude them. **Test.**
- `PREVIEW_DRAFTS=true` + `VERCEL_ENV=production` refuses to start. **Test.**
- Invalid content fails startup naming path + field; two broken files produce two errors. **Table tests.**
- Unknown frontmatter key, missing `summary`, type/folder mismatch, bad slug, series/project violations each fail with the field named.
- Duplicate slug / `seriesPart` names both files. **Test.**
- Drafts with invalid frontmatter fail exactly like published posts. **Test.**
- Corpus test loads real content + projects + all templates. **Test.**
- A markdown reference to a missing `/static/...` file fails a test.
- An internal `/blog/...` link to a nonexistent post fails a test.
- `make dev` serves a draft with its badge; `make check` is clean.

---

## 7. Deployment

### 7.1 Production branches

- **Trial now:** `v2` is the production branch. `release` and `pre-release` are deprecated and deleted at launch.
- **At launch:** production branch becomes `master`; `v2` merges into it and stops being a production branch.
- Feature branches are `post/<slug>` (or any descriptive branch) off the current production branch.
- "Promotion" always means **merging to the production branch**. The dashboard's "Promote to Production" (a rebuild) and staged production are not used.

This resolves a wording conflict in the source decisions: wherever an authoring rule says `main`, read "the current production branch" (`v2` during the trial, `master` at launch).

### 7.2 Build and start

- Zero config: root `go.mod` + `cmd/server/main.go` are detected as the Go preset. No `vercel.json`, no Build/Install/Output overrides, no `includeFiles`.
- Build is `go build ./cmd/server`; `$PORT` is injected and honoured; the `8080` fallback is local-only.
- Region: `cdg1`, single, fixed at project creation.
- `go 1.26.3` must be accepted by the toolchain — confirm in the first build log. The Go runtime is Beta; verify behaviour on the first preview.
- `/healthz` is an ordinary route. Vercel documents no platform HTTP health check; the internal 30 s port poll is the only platform gate. `http.Server` timeouts and the 30 s SIGTERM drain keep the function inside the 300 s Hobby ceiling.
- Cold starts are accepted, not mitigated.

### 7.3 Content at deploy time

Content is embedded (ADR-0001). A content-only change needs a deploy; that is already true because the index is built at startup. `PLAN.md` Phase 8's "content stays on disk" line is superseded.

### 7.4 Env, protection, gates

- **Env:** `PREVIEW_DRAFTS=true`, **Preview scope only**. No `DEV`, no `BLOGS_DIR`/`PROJECTS`. `SITE_URL` is unset until the domain is attached.
- **Trial protection:** All Deployments + Vercel Authentication — private while mock content still exists.
- **Launch protection:** Standard Protection, after confirming the production URL is publicly reachable **without** a custom domain. Standard Protection also restricts generated production deployment URLs. If it gates production, turn protection off at launch; previews then rely on `noindex` + unguessable URLs until the domain lands.
- **Preview noindex:** any deployment with `VERCEL_ENV=preview` emits `X-Robots-Tag: noindex` (§4.4).
- **Auto-assign production branch:** on.
- **CI:** a minimal GitHub Actions workflow on PRs to the production branch runs `gofmt -l` (must print nothing), `go vet ./...`, `go test ./...`. This is the only gate before a deployable branch, because Vercel's Go build only runs `go build ./cmd/server`.
- **Free-tier realities:** 1M invocations/month covers pages *and* `/static/*`; 100 deployments/day; 1 h runtime-log retention; 300 s max duration; one region; no uptime monitor (`/healthz` is a manual smoke check).

### 7.5 Definition of "deployment works"

All seven must pass; only then does the domain decision leave the map's fog.

1. Git connected, framework auto-detected as Go, no `vercel.json`, `1.26.3` accepted in the build log.
2. Trial preview: every route 200, embedded content renders, `/static/*`, `/feed.xml`, `/sitemap.xml`, absolute canonical and the styled 404 all correct.
3. Draft behaviour: present with banner + `noindex` on preview; absent (404) in a production build.
4. Production deployment on the current production branch (`v2` during the trial; `master` at launch), `/healthz` 200, first-request cold-start cost recorded.
5. One content-only change carried end-to-end: commit → preview → production.
6. Rollback exercised: deploy, roll back to the previous production deployment, verify, undo.
7. Dashboard sane: invocations well under 1M, region correct, no `FUNCTION_THROTTLED` or 504s in logs.

### 7.6 Domain and launch checklist

The domain is **not a build decision**: no code depends on the name. The build completes domain-agnostically; the domain is a launch gate with a human owner. Any domain the owner controls is acceptable.

Order of operations:

1. **Deployment works** (§7.5).
2. Choose and acquire a domain. Attach it to the Vercel project; set the apex/www preference; one canonical host.
3. Set `SITE_URL=https://<canonical-host>` in the Production environment (no trailing slash). Verify canonical, `og:url`, sitemap, RSS and `robots.txt` use it.
4. HTTPS active with auto-renewal.
5. Confirm production is publicly reachable; preview deployments stay `noindex`.

Launch checklist (all must be ticked):

- [ ] Mocks purged; ≥2 real projects with working public links; no `example.com`.
- [ ] DistribKV + RedProxy write-ups, fresh NOW, hero/contact copy shipped.
- [ ] Real project posts link through `project:`; project cards resolve to the right write-up; post backlinks resolve.
- [ ] `make check` clean; CI green on the production branch.
- [ ] A11y record complete; every cell passes; six v1 failures closed.
- [ ] Deployment-works gate complete.
- [ ] One post published through preview → promote; production smoke passed.
- [ ] Rollback exercised and undone.
- [ ] Domain attached; `SITE_URL` set; canonical/sitemap/RSS correct on the domain.
- [ ] Production public; previews `noindex`; no `PREVIEW_DRAFTS` in Production; no draft URLs live.
- [ ] `/`, `/projects`, `/blog`, a post, `/now`, `/contact`, `/feed.xml`, `/sitemap.xml`, `/robots.txt`, `/healthz`, 404 and favicon all verified.
- [ ] Production branch is `master`; `v2` merged; `release` and `pre-release` deleted.

---

## 8. Build order and budget

Estimates are from the decision tickets; the paths overlap, so this is a critical path, not five separate workstreams. Content writing runs in parallel.

### Day 1 — Content foundation

- Four types, `essays/` folder, `summary` required, strict `KnownFields`, collected errors with paths and fields.
- `projects.yaml` schema (`slug`, drop `series`), two-phase `Load` → `LinkProjects`, write-up resolution, backlink data.
- Table tests and fixtures for every rule in §3.3; existing series/slug tests stay green.

**Gate:** `go test ./internal/content` green; the real corpus loads with essays.

### Day 2 — Architecture and pages

- Embed `blogs/` + `projects.yaml`, `fs.FS` loaders, `DEV` disk path, remove `BLOGS_DIR`/`PROJECTS`.
- Typed page models, asset hashing + static handler, `SITE_URL`, preview `noindex`, htmx scope.
- Home (Featured/Recent/Essays), essay filter, project cards + backlinks, project anchors, contextual card headings, `post-body` wrapper.
- Handler and template tests, including the fragment.

**Gate:** `make check`; every route renders; `/blog?type=essay` works full-page and as a fragment; project cards link correctly.

### Day 3 — Design execution

- Palette consolidation, focus rule, skip link, landmarks, heading order, status region, `autofocus` fragment rule.
- Reflow fixes, breakpoint rules, text resilience, series nav labels, card link names, reduced motion.
- Markdown heading guards + focusable `pre.chroma`.
- Stress fixtures, Go structural tests, first browser pass.

**Gate:** reflow at 320/768/1024/1440 with no page-level scroll; axe zero critical/serious on all routes; keyboard pass at 375/1024.

### Day 4 — Authoring, deploy, launch

- Drafts (`PREVIEW_DRAFTS`, badge, banner, noindex, production guard), Makefile, `docs/authoring.md`, CI workflow.
- Purge mocks; land the real content; corpus/asset/link tests against the real corpus.
- First Vercel preview; deployment-works gate; a11y record; publish one real post; exercise rollback; launch checklist.

**Gate:** launch bar (§1) complete.

### Budget and cut order

The ticket estimates sum to roughly 4–4.5 builder-days; the appetite is 3–4. Verification rides along with each change, so Day 3–4 overlap. If the end of Day 3 is red, apply this cut order, first to last:

1. Drop the Lighthouse 100 target (keep axe).
2. Reduce VoiceOver coverage to home, blog list and post (keep the rest of the matrix).
3. Drop the 1440 px visual eyeball (keep 320/768/1024 and the keyboard 375/1024).
4. Defer non-blocking polish (column micro-spacing, badge styling).
5. Content-model contingency: keep `project:` as validated metadata but resolve card links from a restored `projects.yaml` `series` field; drop the post→project backlink first.

**Never cut:** mock purge, content embedding, draft preview + production guard, the six AA failure fixes, the axe/reflow gate, the keyboard pass, RSS/sitemap/canonical/404, deployment + rollback, one real post through the loop, zero mock content.

Day 4 has **no buffer**. If cuts 1–3 happen, the saved time goes to the deployment gate, not new work.

---

## 9. Definition of done

2.0 is done when:

1. The site is served at the production domain over HTTPS, built zero-config on Vercel from `master`.
2. Every launch-checklist item in §7.6 is ticked.
3. `make check` is clean, CI is green, and `go test ./...` passes locally.
4. `docs/a11y-verification.md` is complete with every cell passing.
5. The content inventory in §2.4 is shipped: two real projects with write-ups, a fresh NOW, rewritten copy, zero mocks.
6. A post has travelled the full loop and a rollback has been demonstrated.
7. `PLAN.md` no longer contradicts this document; `AGENTS.md` points here first and matches the commands and conventions.
8. The three ADRs are accepted and linked from this spec.

---

## 10. Not in 2.0

Explicitly out of scope; do not build, do not partially build:

- Analytics, comments, search, newsletter, contact-form backends.
- Serving `/static/` from Vercel's CDN (post-launch).
- `fsnotify` hot reload, `air`, or any file watcher.
- Pagination / "load more".
- Light theme or honoring `prefers-color-scheme`; a theme toggle.
- A new visual identity, brand system, or redesign.
- Rebuilding on another stack, framework, or host.
- Scheduled publishing, in-browser editing, draft share links.
- An image transform pipeline, cover images, hero images.
- `includeFiles`-based on-disk content at deploy time.
- `BLOGS_DIR` / `PROJECTS` env overrides.
- `projects.yaml` `series` (posts are the source of truth).
- htmx beyond the blog filter swap (`hx-boost` is removed).
- CI browser automation; NVDA/TalkBack claims (not testable on this machine); AAA gating.
- Browser-based per-request markdown conversion, a database, or a CMS.

---

## Appendix A — Test inventory

**`internal/content`**

| Test | Asserts |
| --- | --- |
| essay parses and maps to `essays/` | type `essay`, URL `/blog/essay/{slug}` |
| folder/type mismatch | error names file + both values |
| missing/blank `summary` on each type | error names `summary` |
| unknown frontmatter key | strict decode error |
| `project` on essay/deepdive/now | error names `project` |
| project post with and without `project` | both parse |
| unknown project slug | error names file + field |
| malformed / duplicate project slug | error names the project and slug |
| series parts disagreeing on `project` | error names both files |
| duplicate `type/slug` | error names both files |
| duplicate `seriesPart` | error names both files |
| `seriesPart` without `series` | error |
| body starts at `h1` / skips a level | error names file |
| rendered body never contains `h1` | `h1` absent |
| `pre.chroma` renderer | every code block has `tabindex="0"` |
| write-up resolution | series index preferred; newest standalone fallback; none when draft-only |
| equal dates | deterministic slug tie-break |
| drafts excluded by default / included with options | index contents |
| `LinkProjects` | fills `WriteUpURL` + kind; validates refs |
| `fstest.MapFS` + `testdata/` | loader works on both FS paths |
| duplicate slugs across types | legal |

**`internal/site`**

| Test | Asserts |
| --- | --- |
| every route status | 200/404 as specified |
| HX fragment vs full page | wrapper, status region, `autofocus` only in fragment |
| filter types | four types + unknown → 400 |
| home columns | Featured ≤3, Recent excludes NOW + essays, Essays = 3 newest |
| project cards | series index, standalone post, or no link; contextual heading |
| project backlink | `/projects#<slug>` on the post |
| essay in feed + sitemap | present with absolute URL |
| `SITE_URL` override | canonical/sitemap/RSS/robots use it; invalid → startup error |
| asset versioning | hashed URL; immutable header only on match |
| preview noindex | `X-Robots-Tag` on preview, absent in production |
| skip link + `#main` | first focusable; `tabindex="-1"` |
| nav label | `aria-label="Site"` |
| heading order | one `h1`, no skips, body starts `h2` |
| filter group | named, "All posts", one `aria-current` |
| series labels | distinct before/after aside labels + named navs |
| card link names | project context in accessible name |
| stress fixtures | full text rendered, no truncation |
| security headers + logging | unchanged behaviour |

**Corpus gates (real content)**

| Test | Asserts |
| --- | --- |
| corpus load + template parse | all real posts + projects parse; every template set parses |
| asset references | every local `/static/...` reference in markdown exists under `public/` |
| internal links | every `/blog/...` link resolves against the index |

---

## Appendix B — File change map

**Added:** `SPEC.md`, `docs/adr/0001-embed-content-in-the-binary.md`, `docs/adr/0002-project-write-up-links-derived-from-posts.md`, `docs/adr/0003-static-assets-served-by-the-go-handler.md`, `docs/research/vercel-go.md`, `docs/research/wcag-22-aa.md`, `docs/authoring.md` (build time), `docs/a11y-verification.md` (build time), `Makefile`, `.github/workflows/ci.yml`, `internal/content/testdata/stress/*`, `blogs/essays/`, `templates/partials/{project_card,blog_list_content}.html`.

**Changed:** `embed.go`, `cmd/server/main.go`, `internal/content/{post,loader,project,markdown}.go`, `internal/site/{handlers,render,seo,middleware}.go`, `internal/site/*_test.go`, `templates/layouts/base.html`, `templates/pages/{home,blog_list,blog_post,series,projects,contact,notfound,now}.html`, `templates/partials/{post_card,post_list,post_items,blog_filters,blog_list_fragment,series_nav}.html`, `public/css/custom.css`, `projects.yaml`, `PLAN.md`, `AGENTS.md`, `GLOSSARY.md`.

**Deleted:** `blogs/deepdives/2026-06-20-mock-fourth-post.md`; the three mock project entries; every `example.com` reference.

---

## Appendix C — Decision sources

- [Content IA for launch — what stands where](https://github.com/jonandonigv/portfolio-site/issues/14)
- [WCAG 2.2 AA — the bar this site must clear](https://github.com/jonandonigv/portfolio-site/issues/13) → `docs/research/wcag-22-aa.md`
- [Vercel Go runtime — what the free tier actually supports](https://github.com/jonandonigv/portfolio-site/issues/9) → `docs/research/vercel-go.md`
- [Content model 2.0 — essays and project-linked write-ups](https://github.com/jonandonigv/portfolio-site/issues/17)
- [Design execution contract — accessibility and responsiveness](https://github.com/jonandonigv/portfolio-site/issues/12)
- [Architecture decision audit — every decision gets a line](https://github.com/jonandonigv/portfolio-site/issues/11)
- [Authoring and publish loop — preview, validation, ship path](https://github.com/jonandonigv/portfolio-site/issues/15)
- [Deployment plan — Vercel free tier, previews, promotion, rollback](https://github.com/jonandonigv/portfolio-site/issues/10)
- Map: [Portfolio 2.0 — first public launch](https://github.com/jonandonigv/portfolio-site/issues/8)

ADRs:

- [ADR-0001 — Embed content in the binary](docs/adr/0001-embed-content-in-the-binary.md)
- [ADR-0002 — Project write-up links derived from posts](docs/adr/0002-project-write-up-links-derived-from-posts.md)
- [ADR-0003 — Static assets served by the Go handler](docs/adr/0003-static-assets-served-by-the-go-handler.md)
