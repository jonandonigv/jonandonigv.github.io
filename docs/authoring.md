# Authoring guide

How content is authored and previewed for this Hugo site.

## Local loop

```bash
hugo server -D       # dev server with drafts (:1313)
hugo                 # build to public/
hugo --minify        # production build
```

- Content is Markdown with YAML frontmatter in `content/`.
- Templates and CSS are in `layouts/` and `static/`.
- Hugo reads content at build time; restart `hugo server` after structural changes if needed.

## Content locations

| Type | Folder |
| --- | --- |
| Blog posts / essays / now | `content/blog/` |
| Projects | `content/projects/` |
| Contact | `content/contact/` |
| Now index | `content/now/` |

## Frontmatter

Common fields: `title`, `date`, `summary`. Blog posts also use `type` (`blog`, `essay`, `now`), `tags`, `project`, `draft`. Projects use `stack`, `repo`, `featured`, `status`.

## Mock content

Mock content lives in `content/` and must be removed before deployment (see `docs/deploy-checklist.md`).

## Non-negotiables

- Accessibility: WCAG 2.2 AA.
- Security: Hugo's goldmark renderer stays safe (`unsafe = false` in `hugo.toml`).