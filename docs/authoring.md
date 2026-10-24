# Authoring guide

How a post gets written, previewed and published. The build contract is
[`SPEC.md`](../SPEC.md) §6; this page is the author-facing version of it.

## The local loop

```bash
make dev     # DEV=true PREVIEW_DRAFTS=true go run ./cmd/server  (:8080)
make test    # go test ./...
make check   # test, then go vet ./..., then gofmt -l . (must print nothing)
```

- **Content loads once at startup.** Editing markdown, frontmatter, a series or
  `projects.yaml` requires stopping and restarting `make dev`.
- Templates, CSS, JS and `public/` images are read from disk on every request
  in dev, so those edits appear on refresh.
- There is no file watcher, no `fsnotify`, and no `air`. The restart is the
  mechanism.
- `go run ./cmd/server` serves the same content without drafts and without the
  live-reload conveniences; use it to check the production view.

## File naming

Posts live in the folder for their type and are named
`YYYY-MM-DD-slug.md`:

| Type | Folder | URL |
| --- | --- | --- |
| `deepdive` | `blogs/deepdives/` | `/blog/deepdive/{slug}` |
| `essay` | `blogs/essays/` | `/blog/essay/{slug}` |
| `project` | `blogs/projects/` | `/blog/project/{slug}` |
| `now` | `blogs/now/` | `/blog/now/{slug}` |

The slug is `[a-z0-9-]+`. It defaults to the filename minus the date prefix and
may be overridden with `slug:`. A slug only has to be unique within its type.

## Frontmatter

Every file starts and ends its YAML block with `---`:

```yaml
---
title: "How Go's ServeMux Routing Works"
date: 2026-07-27
type: deepdive            # deepdive | essay | project | now
slug: go-http-routing     # optional; defaults to the filename slug
summary: "A tour of the new routing patterns in net/http."
tags: [go, http]          # optional
series: building-this-site # optional; project posts only
seriesPart: 2             # required with series; positive integer
draft: false              # optional; publication state, not a type
---
```

| Field | Rule |
| --- | --- |
| `title` | Required, non-blank. |
| `date` | Required, `YYYY-MM-DD`. Drives ordering; it is not checked against the filename. |
| `type` | Required and must match the folder (`essays/` ⇒ `essay`). |
| `slug` | Optional, `[a-z0-9-]+`, unique per type. |
| `summary` | Required on all four types. Feeds cards, home columns, RSS and `og:description`. |
| `tags` | Optional. |
| `series` | Project posts only. Shared by the parts of one write-up. |
| `seriesPart` | Required with `series`, positive, unique within the series. Forbidden without `series`. |
| `draft` | Optional. See below. |

Unknown keys are errors: a typo is rejected, not silently dropped.

## Drafts

`draft: true` withholds a post from publication; it is a state, not a type. The
post keeps the type of the job it does.

- **Default load (production view):** drafts are validated but excluded from
  the index. Their URLs 404, and they do not appear in lists, home columns,
  series indexes, RSS or the sitemap.
- **`PREVIEW_DRAFTS=true` (local and Vercel Preview):** drafts appear in the
  blog list, home columns, series pages and at their direct URL. Cards carry a
  monochrome `Draft` badge; the post itself shows a draft banner and sends
  `noindex`. RSS and the sitemap still exclude them.
- Drafts are validated exactly like published posts even when they are
  excluded. A broken draft fails startup.
- `PREVIEW_DRAFTS=true` with `VERCEL_ENV=production` **refuses to start**. The
  error names both variables. Never set `PREVIEW_DRAFTS` on Production.
- `go:embed` cannot filter files, so draft markdown ships inside the
  production binary. Nothing secret belongs in a draft (ADR-0001).

`make dev` enables drafts for you.

## Images

Store post images at:

```
public/images/posts/<slug>/<file>
```

and reference them from markdown by their public path:

```markdown
![Request flow through the mux](/static/images/posts/go-http-routing/flow.png)
```

- Write meaningful alt text for informative images and `alt=""` for decorative
  ones. This is a review rule, not a loader error.
- Export a sensibly sized WebP, PNG or JPEG. There is no resize, format or
  image-hash pipeline.
- Only CSS and JS receive content-hash cache busting at startup.
- There is no cover or hero field in 2.0.

## Writing rules the loader enforces

The post body is markdown converted by goldmark. The loader rejects content
that would break the page structure:

- no `h1` in a body — the page title is the only `h1`;
- the first body heading must be `h2`, and no level may skip;
- a markdown-style table must use a header row (GFM guarantees it);
- code blocks render as focusable, horizontally scrollable `pre.chroma`.

## Reading validation errors

Validation runs at startup and reports **every** broken file in one fatal
error, naming the content-relative path and the field:

```
load content:
blogs/essays/2026-10-01-x.md: field "summary": required
blogs/essays/2026-10-01-x.md: type "deepdive" does not match folder "essays"
blogs/essays/2026-10-01-x.md: field "slug": duplicate "x" for type "essay" (also used by blogs/essays/2026-09-01-x.md)
```

Fix everything the error lists, restart, and it will be clean. There is no
skip mode, including in `DEV=true`.

`make test` also loads the real corpus, parses every template and resolves
local `/static/...` references and internal `/blog/...` links, so a broken
reference fails before a deployment is built.

## Preview checklist

Open the Vercel preview from the pull request and confirm:

- the post renders: title, date, summary and tags are correct;
- a draft is absent from `/feed.xml` and `/sitemap.xml`, and its page sends
  `noindex`;
- images load at desktop and 320 px, with no page-level horizontal scroll;
- internal links resolve; series prev/next and the series index are correct;
- canonical, `og:title` and `og:description` are correct for the post.

`VERCEL_ENV=preview` adds `X-Robots-Tag: noindex` to every response, so a
preview never competes with production in search.

## Ship path

| Step | You do | The deploy does |
| --- | --- | --- |
| Local | Write, `make dev`, proofread the draft | — |
| Branch | `post/<slug>` off the production branch (`v2` during the trial, `master` from launch) | — |
| Preview | Push; open a PR with the diff and the preview link | Preview build with drafts and `noindex` |
| Verify | Work the preview checklist above | — |
| Publish | Squash-merge to the production branch | Production build; content is embedded |
| Smoke | Post returns 200; feed and sitemap include it; `/healthz` returns 200; no draft URLs are live | Serves the embedded content |
| Rollback | Instant Rollback to the previous production deployment | Alias and content revert together |

Timing: preview build is roughly one to three minutes, promotion is seconds,
and the whole loop is under about ten minutes including checks.

## Reference

- [`SPEC.md`](../SPEC.md) §3 (content model), §6 (authoring loop)
- [`GLOSSARY.md`](../GLOSSARY.md) — post types, draft, series, write-up
- [`docs/adr/0001-embed-content-in-the-binary.md`](adr/0001-embed-content-in-the-binary.md)
