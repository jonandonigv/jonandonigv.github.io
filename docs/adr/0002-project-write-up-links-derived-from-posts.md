# Project write-up links derived from posts

**Status:** accepted (2026-10-23)

A showcase project's "Write-up" link is derived from the posts, not declared in `projects.yaml`. A project post carries an optional `project: <slug>`; after loading, `content.LinkProjects` resolves each project to the newest series containing it (linking to the series index) or, failing that, to its newest standalone post. `projects.yaml` no longer has a `series` field.

## Considered options

- **Keep `series` in `projects.yaml`** — lets the author curate which write-up a card points at, but duplicates a link the posts already imply and drifts when a series is renamed.
- **Declare the link in both places** — two sources of truth, with no rule for which wins.
- **Derive from posts (chosen)** — one source of truth; adding a post is the whole act of linking it; unknown references fail startup.

## Consequences

- A project card cannot point at a curated older post while a newer one exists. If that need appears, it is a schema change with an explicit priority rule, not a silent override.
- A project without a write-up is legal and renders without the link; a post without a showcase entry is legal too (the site-build series).
- Every part of a multi-part write-up must declare the same `project` or none; startup fails otherwise.
- Project pages link back to `/projects#<slug>`, so the reverse path is also derived rather than stored.
- Drafts are absent from the production index, so a project whose only write-up is a draft resolves to no link in production, as intended.
