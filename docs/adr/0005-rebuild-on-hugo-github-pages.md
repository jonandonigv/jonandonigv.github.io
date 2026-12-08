# Rebuild the site on Hugo and host it on GitHub Pages

**Status:** accepted (2026-12-08)

The Go server + static-export stack was correct but felt chaotic to work on: restart-on-edit, strict validators, a Go codebase to maintain, and a publishing loop that discouraged writing. The new version is a complete rebuild aimed at making writing and showing work feel easy. GitHub Pages is the host, so the site must be static.

## Decision

Adopt **Hugo** as the SSG and **GitHub Pages** as the host, deployed through the official Hugo GitHub Actions workflow. Content is Markdown with YAML frontmatter in `content/`. Styling is plain CSS (no Dart Sass) layered on a brutalist dark-only shell, with a rebuilt reading surface (measure, line-height, syntax highlighting + copy button, TOC, reading time). Mock content (3 projects, 3 essays, 3 blog posts) ships for development and is removed before launch.

Post types simplify to **blog / essay / now**. Showcase projects become one Markdown file per project. Series, tags-as-navigation, and the "project" post type are dropped.

## Considered options

- **Keep Go + static export** — one renderer, existing tests, but preserves the authoring pain we are fixing.
- **Astro (Bun)** — great component model, but a Node toolchain and heavier maintenance for a content site.
- **Eleventy** — flexible but DIY (images, TOC, highlighting are plugins).
- **Hugo (chosen)** — zero Node toolchain, instant live reload, markdown-native, first-class Pages support, built-in highlighting/TOC/reading time.

## Consequences

- The Go codebase, tests, and Vercel pipeline are retired; the repo becomes a Hugo project.
- Publishing is `git push` → Actions build → Pages deploy. No server, no `/healthz`, no response security headers.
- Content authoring moves to Obsidian (local) + git push.
- Custom domain attaches later; `baseURL` is injected by the workflow.
- Branch protection and PR flow stay; stale branches are pruned.