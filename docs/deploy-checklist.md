# Deploy checklist

Before deploying (merging to `master`), confirm:

## Mock content removed
- [ ] `content/blog/first-blog.md`
- [ ] `content/blog/second-blog.md`
- [ ] `content/blog/third-blog.md`
- [ ] `content/blog/long-rich-mock.md`
- [ ] `content/blog/tools-i-use.md`
- [ ] `content/blog/reading-code.md`
- [ ] `content/blog/on-shipping-small.md`
- [ ] `content/blog/now-feb-2026.md`
- [ ] `content/now/_index.md` (if placeholder)
- [ ] Keep `content/blog/_index.md` (structural section index; do not remove)

## Placeholder params removed
- [ ] `hugo.toml` `params.intro` is real (not "Mock intro").
- [ ] `params.email`, `params.x`, `params.linkedin` are real (not `you@example.com` / `yourhandle` / `jonandoni`).
- [ ] `params.cv` is set only if a CV PDF exists at the referenced path.

## Repository / CI
- [ ] Repository is public (or on a paid plan) — `gh repo view --json visibility`.
- [ ] Latest `hugo.yaml` workflow run on `master` is green — `gh run list --workflow=hugo.yaml`.

## Build
- [ ] `hugo --minify` succeeds with no warnings.
- [ ] No horizontal scroll at 320 px; focus rings intact (WCAG 2.2 AA).