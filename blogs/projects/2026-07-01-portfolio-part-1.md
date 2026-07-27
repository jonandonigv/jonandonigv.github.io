---
title: "Building This Site, Part 1: Markdown to HTML"
date: 2026-07-01
type: project
series: building-this-site
seriesPart: 1
summary: "Designing the content pipeline: YAML frontmatter, goldmark, and an in-memory index built at startup."
tags: [go, markdown]
---
This is the first part of the series about how this very site is built.

## The idea

No database, no CMS. Posts are Markdown files in a `blogs/` directory, parsed
once at startup into an in-memory index. Publishing means committing a file
and redeploying.

## Frontmatter

Every post starts with YAML metadata:

```yaml
---
title: "Building This Site, Part 1"
date: 2026-07-01
type: project
series: building-this-site
seriesPart: 1
---
```

The loader validates it aggressively — unknown types, a `series` without a
`seriesPart`, duplicate slugs — because a broken post should stop the deploy,
not silently render a broken page.

## Rendering

`goldmark` converts the body to HTML with GitHub-flavored extensions and
Chroma-powered syntax highlighting. Templates only ever see pre-converted,
trusted `template.HTML`.

In part 2 I'll cover the HTTP layer and the htmx filter swaps.
