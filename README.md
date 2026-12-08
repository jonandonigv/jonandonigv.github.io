# portfolio-site

Personal portfolio and blog. Static site built with **Hugo**, deployed to **GitHub Pages**
via GitHub Actions. Content is Markdown with YAML frontmatter in `content/`. No database,
no JS build step, no SPA. Brutalist dark-only aesthetic.

## Commands

```bash
hugo server -D          # dev server with drafts (:1313)
hugo                    # build to public/
hugo --minify           # production build
```

## Project layout

```text
content/        Markdown content (blog posts, projects, contact, now)
layouts/        Hugo templates
static/         Assets (css/, js/, cv.pdf)
hugo.toml       Site config (baseURL, params, markup)
.github/        GitHub Actions (Pages deploy workflow)
docs/           ADRs, research
GLOSSARY.md     Domain vocabulary
AGENTS.md       Working agreement for agents
CODING_STANDARDS.md  Reviewer judgement rules
```

## Content model

Post types: `blog`, `essay`, `now`. See `GLOSSARY.md`.

- `content/blog/` — posts (blog / essay / now)
- `content/projects/` — one Markdown file per showcased project (repo/live links, stack, featured flag)
- `content/contact/` — contact page
- `content/now/` — now index

Mock content lives in `content/` and must be removed before deployment; drafts are
excluded by default unless `-D`.

## Deployment

GitHub Pages via `.github/workflows/hugo.yaml`. Continuous deploy from `master`;
conventional commits. Pages source must be set to "GitHub Actions" in repo settings.
Mock content must be removed and placeholder contact values in `hugo.toml` replaced before
enabling.

## Docs

- `GLOSSARY.md` — post types and vocabulary
- `docs/adr/0005-rebuild-on-hugo-github-pages.md` — stack decision
- `AGENTS.md` — agent guidance
- `CODING_STANDARDS.md` — reviewer rules
