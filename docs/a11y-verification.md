# Accessibility verification

**Status:** in progress — responsive and reflow measurements recorded here for
ticket #26. The per-route axe, keyboard, screen-reader and no-JS matrix lands
with the verification ticket (#29).

## Environment

| Field | Value |
| --- | --- |
| Commit measured | `f3a2624` (layout and templates unchanged from this commit in later docs-only work) |
| Date | 2026-10-24 |
| OS | macOS 27.0.1 (build 26A434) |
| Browser | Google Chrome 156.0.8078.47, headless |
| Emulation | CDP device metrics, DPR 1, viewport height 900 px, cache disabled |
| Content | real corpus (`blogs/` + `projects.yaml`), no drafts |
| Routes | `/`, `/projects`, `/blog`, `/blog?type=essay`, `/blog/deepdive/go-http-routing`, `/blog/series/building-this-site`, `/now`, `/contact`, a styled 404 |

## Reflow (ticket #26)

Reach route at each width, then compare
`document.documentElement.scrollWidth` with `document.documentElement.clientWidth`.
All 45 route × width pairs pass. The client width varies by a scrollbar's 15 px
where Chrome reserves one; equality is what the contract requires.

| Width | Routes | `scrollWidth === clientWidth` | Text spacing 1.4.12 | Notes |
| --- | --- | --- | --- | --- |
| 320 | 9 | pass | pass | home 1 column; projects 1 column; five filter chips wrap onto 3 rows; series links stack |
| 375 | 9 | pass | not re-run | series links stack |
| 768 | 9 | pass | pass | home 2 populated columns (no essays published) with no empty track; labels 1 rem; projects 2 columns |
| 1024 | 9 | pass | not re-run | home 2 populated columns; labels 1.25 rem; projects 4 columns; series links on one row |
| 1440 | 9 | pass | not re-run | container stays `68rem`; no 1280/1536 layout change |
| 384 | 9 | pass | pass | 200 % zoom of a 768 px viewport |
| 512 | 9 | pass | pass | 200 % zoom of a 1024 px viewport |

Text-spacing overrides used: `line-height: 1.5`, `letter-spacing: .12em`,
`word-spacing: .16em`, `p { margin-bottom: 2em }`. No overlap or clipping was
observed and the reflow comparison still matched.

### Component measurements

| Check | Width | Result |
| --- | --- | --- |
| Home columns | 320 | 1 column (`273 px` content) |
| Home columns | 768 | 2 equal columns (`358.5 px` each); no empty third track |
| Home columns | 1024 | 2 equal columns (`485.5 px` each) |
| Home column label | 768 | `18 px` (1 rem) |
| Home column label | 1024 | `23.75 px` (1.25 rem of Pico's 19 px root) |
| Projects grid | 320 / 768 / 1024 | 1 / 2 / 4 columns |
| Series prev-next | 375 / 1024 | `column` / `row` |
| Blog filters | 320 | 5 links on 3 rows, `flex-wrap: wrap`, no chip cut off |
| Header | 768 / 1024 / 1440 | no overflow after zeroing Pico's last-list margin |

## Not yet recorded

- axe DevTools per route at 1440 and 375.
- Lighthouse accessibility on `/`, `/blog`, a post and `/projects`.
- WAVE and Nu advisory passes.
- Keyboard pass per template at 375 and 1024, JS on and off.
- VoiceOver + Safari pass per template.
- Reduced-motion computed-style check.
- Contrast sampling (the palette pairs are pinned by Go tests, but the browser
  sample is still part of the record).

These belong to the accessibility verification ticket (#29) and the launch
gate in `SPEC.md` §5.6.
