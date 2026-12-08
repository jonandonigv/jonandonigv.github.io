# Coding standards (review)

Read during review, not implementation. Rules here are judgement calls a guardrail cannot enforce.

## Sticky elements must not overlap flowing content

A `position: sticky` (or fixed) element that sits inline above scrolling content will stick and let content scroll under/over it, producing overlap. Prefer a sidebar layout for persistent chrome (e.g. table of contents); if inline, do not make it sticky.

- Bad: `.toc { position: sticky; top: 2rem }` placed above the article in a single column.
- Good: TOC in a sticky sidebar (`.post-layout` grid) on wide screens; non-sticky block on mobile.

## Prefer `write` over `edit` for multi-line or whole-file changes

`edit` requires an exact unique match and is fragile for multi-line blocks (escaped newlines, indentation). For whole-file rewrites or changes spanning several lines, use `write` to replace the file. Reserve `edit` for small, single-location substitutions.
