# AGENTS.md

Guidance for coding agents working on this repository.

## Project Overview

Personal portfolio + blog. Static site built with **Hugo**, deployed to **GitHub Pages** via GitHub Actions. Content is Markdown with YAML frontmatter in `content/`. No database, no JS build step, no SPA. Brutalist dark-only aesthetic.

- **SSG**: Hugo (see `hugo.toml`)
- **Content**: `content/blog/` (posts: blog/essay/now), `content/projects/` (showcase), `content/contact/`, `content/now/`
- **Templates**: `layouts/` (Hugo templates), `static/` (assets)
- **Styling**: `static/css/main.css` (Pico-free, dark-only)
- **Deployment**: GitHub Pages via `.github/workflows/hugo.yaml`

## Post types

`blog`, `essay`, `now`. See `GLOSSARY.md`.

## Commands

```bash
hugo server -D          # dev server with drafts (:1313)
hugo                    # build to public/
hugo --minify           # production build
bash scripts/check.sh    # placeholder check + build (mirrors CI)
gh run list --workflow=hugo.yaml   # check deploy health
```

Enable the local guardrail once after clone:
```bash
git config core.hooksPath .githooks
```

CI uses Hugo v0.171.2 (standard, non-extended build from the release deb). Match that version locally to avoid environment-specific build differences (e.g. empty `theme = ""`).

## Conventions

- Content files are Markdown with YAML frontmatter.
- Authoring guide: `docs/authoring.md`.
- Mock content lives in `content/` and must be removed before deployment. See `docs/deploy-checklist.md`.

## Coding standards

Reviewer rules: `CODING_STANDARDS.md` (judgement calls not enforceable by a guardrail).

## Non-negotiables

- Accessibility: WCAG 2.2 AA. No focus-ring regressions, no horizontal scroll.
- Security: no raw HTML injection; Hugo's goldmark renderer stays safe.
