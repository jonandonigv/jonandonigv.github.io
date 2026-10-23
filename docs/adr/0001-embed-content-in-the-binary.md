# Embed content in the binary

**Status:** accepted (2026-10-23)

The deployment artifact on Vercel's Go runtime contains only the compiled server plus files declared in `includeFiles`; `blogs/` and `projects.yaml` would not ship. We embed them with `go:embed` at build time and move the loaders to `fs.FS`, while `DEV=true` reads `os.DirFS(".")` so writing stays live. Templates and `public/` were already embedded, so this makes content follow the same path.

## Considered options

- **`includeFiles` + on-disk content** — works, but relies on an undocumented working directory, a read-only filesystem, and still needs a rebuild for every content change.
- **A volume, object store or CMS** — adds an operating surface and a network dependency for a personal site whose content is already Git.
- **Embed (chosen)** — one artifact, no cwd coupling, no runtime content reads.

## Consequences

- Publishing is a deploy. That was already true: the index is built at startup, so a content edit always required a restart.
- A content-only change cannot be rolled out without a rebuild; rollback reverts content together with the binary, which is the desired coupling.
- `go:embed` cannot filter, so draft markdown and draft images ship inside the production binary even though the loader excludes them. Nothing secret belongs in a draft. This is an accepted exposure, not a bug.
- Tests run the same `fs.FS` code against `fstest.MapFS` and `testdata/`, so dev and production cannot drift.
- Reversing this decision means reintroducing a content filesystem at runtime and a deploy configuration for it; it is recorded because a future reader will wonder why content lives in Git *and* in the binary.
