# WCAG 2.2 AA — the bar this site must clear

Ticket #13 · branch `research/wcag-22-aa` · researched 2026-10-22

Scope: server-rendered Go + `html/template`, htmx for progressive enhancement only, Pico CSS +
`public/css/custom.css`, dark-only (`<html lang="en" data-theme="dark">`), no JS build step.
Method: normative text from the WCAG 2.2 Recommendation, intent/exceptions from Understanding, fixes checked
against Techniques; site numbers measured on this branch with headless Chrome over CDP (viewport sizes,
`scrollWidth`, computed styles, keyboard tab walks) and the `custom.css` tokens — reproducible, not guesses.

## 0. Conformance levels, corrected

AA means **every Level A and Level AA criterion**. Several candidates are not AA:

| Candidate | True level | Verdict on this site |
| --- | --- | --- |
| 1.4.1 Use of Color | **A** | Pass (state is not colour-only; `aria-current` present) |
| 1.4.3 Contrast (Minimum) | AA | **Fail** — `::selection` 2.34:1 |
| 1.4.10 Reflow | AA | **Fail** — 320 px filter row; header nav overflow 768–1360 px |
| 1.4.11 Non-text Contrast | AA | **Fail** — focus ring 1.99:1; chip border 1.30:1 |
| 1.4.12 Text Spacing | AA | **Fail** — `nowrap` column label overlaps its neighbour |
| 1.3.1 Info and Relationships | **A** | **Partial** — unnamed group, unlabelled navs/asides |
| 2.4.1 Bypass Blocks | **A** | Pass via landmarks (`main`/`nav`); skip link recommended |
| 2.4.6 Headings and Labels | AA | Partial — “All” filter label is ambiguous |
| 2.4.7 Focus Visible | AA | Pass (ring exists; contrast is the 1.4.11 problem) |
| 2.4.11 Focus Not Obscured (Minimum) | AA *(new in 2.2)* | Pass — nothing sticky/fixed |
| 2.5.8 Target Size (Minimum) | AA *(new in 2.2)* | Pass — burger 40×42, chips 29 px tall |
| 3.2.1 / 3.2.2 / 3.2.6 | **A / A / A** | Pass — no context change, consistent help |
| 3.2.3 / 3.2.4 | AA / AA | Pass — nav order and labels stable |
| 1.4.4 Resize Text | AA | Pass alone; exposed by the 1.4.10/1.4.12 bugs |
| 4.1.3 Status Messages | AA | **Risk** — htmx filter swap is silent |
| 2.5.7 Dragging Movements | AA *(new)* | N/A — no drag interaction |
| 2.3.3 / 2.2.2 / 1.4.13 | **AAA / A / AA** | N/A — no motion, auto-update or hover overlays |
| 3.3.1–4, 3.3.7, 3.3.8 | **A/AA** | N/A — no forms or auth |

**2.4.13 Focus Appearance and 2.4.12 Focus Not Obscured (Enhanced) are AAA**, not AA. **4.1.1 Parsing is
obsolete and removed in WCAG 2.2** — do not test or cite it.

## 1. AA checklist — what bites this site

### 1.4.3 Contrast (Minimum) — AA
**Requirement.** Text ≥ 4.5:1; large text (≥ 24 px, or ≥ 18.66 px bold) ≥ 3:1. Includes selected text and `<pre>` contents.
**Bites.** `--ink`/`--paper` 15.84:1, `--muted`/`--paper` 6.77:1, `--muted`/`--code-bg` 6.07:1, Chroma comments on the `.hl`
line 4.59:1. One failure: `::selection { background: var(--accent); color: #fff }` = **2.34:1**.
**Verify / fix.** Sample each token pair once in the DevTools picker. `::selection { color: var(--ink) }` → 7.90:1.
[SC](https://www.w3.org/TR/WCAG22/#contrast-minimum) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) · [F73](https://www.w3.org/WAI/WCAG22/Techniques/failures/F73)

### 1.4.11 Non-text Contrast — AA
**Requirement.** Visual information needed to identify a control or its **state** ≥ 3:1, including focus indicators.
**Bites.** Pico’s site-wide focus ring is `box-shadow: 0 0 0 2.375px rgba(1,170,255,.375)` (`--pico-primary-focus`, dark).
Composited on `--paper` that is `#0e4c6a` = **1.99:1** — every nav link, card title, chip and the burger. Inactive
`.filters a` borders use `--line` = **1.30:1**; with `text-decoration: none` the border is the only control affordance.
**Verify / fix.** Tab to controls and read the composited ring. Replace it, and lift the chip border:
```css
:where(a, summary, button):focus-visible {
  outline: 2px solid var(--accent) !important; outline-offset: 2px !important; /* 7.90:1 */
  box-shadow: none !important; /* beat Pico's rgba ring */
}
.filters a { border-color: #6f6a5e; } /* 3.44:1 on --paper */
```
[SC](https://www.w3.org/TR/WCAG22/#non-text-contrast) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html) · [G195](https://www.w3.org/WAI/WCAG22/Techniques/general/G195)

### 1.4.10 Reflow — AA
**Requirement.** No two-dimensional scrolling for vertical content at 320 CSS px width (256 px height otherwise).
**Bites.** Measured: `/blog` at 320 px has `documentElement.scrollWidth` **338** vs 320 — the `Now` chip is cut off because
`.filters` is a non-wrapping flex row. Site-wide, Pico’s `nav ul:last-of-type { margin-right: -.5rem }` pushes `.site-links`
9–10 px past the container whenever it is full-width (≈768–1360 px; `max-width: 68rem` scales with Pico’s root font):
`scrollWidth` 762 vs `clientWidth` 753 at 768 px. **Code blocks pass** — they scroll inside `pre.chroma` while the page does
not; Understanding explicitly allows preserving indentation (G224).
**Verify / fix.** At 320 px and 400 % zoom, assert `scrollWidth === clientWidth` on every route.
`.filters { flex-wrap: wrap; row-gap: .5rem }` and `.site-links { margin-right: 0 }` were injected and re-measured:
`/blog` 320→320, header 762→753.
[SC](https://www.w3.org/TR/WCAG22/#reflow) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/reflow.html) · [G224](https://www.w3.org/WAI/WCAG22/Techniques/general/G224)

### 1.4.12 Text Spacing — AA
**Requirement.** With line-height 1.5, paragraph spacing 2em, letter-spacing 0.12em, word-spacing 0.16em, nothing is lost.
**Bites.** `.home-col .section-label { white-space: nowrap }` at ≥768 px: “Featured projects” has `scrollWidth` 218 vs
`clientWidth` 190, overrunning its box by 28 px into the column gap; with the required spacing it is 260 and overlaps “Recent posts”.
**Verify / fix.** Inject the four properties (§3), look for overlap at 768 and 320 px, and repeat at 200 % zoom (1.4.4: all type
is `rem`/`clamp()` with a `rem` floor, so it scales — only `nowrap` loses content). Delete the `nowrap` (wraps to two lines) or
drop that label to `1rem` at 768–900 px. Keep the `::before` dot.
[SC](https://www.w3.org/TR/WCAG22/#text-spacing) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/text-spacing.html)

### 1.4.1 Use of Color — A
**Requirement.** Colour is not the only visual means of conveying information, action, or state.
**Bites.** Nothing fails: the active chip inverts to an `--ink` fill (a luminance change, plus `aria-current="true"`) and body
links keep Pico’s underline. Understanding’s carve-out: a link styled like static text is *not* a 1.4.1 failure, so the
underline-less card-title link is usability polish, not a failure.
**Verify / fix.** “Emulate vision deficiencies → Achromatopsia” and check current/link/hover states. None required.
[SC](https://www.w3.org/TR/WCAG22/#use-of-color) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/use-of-color.html)

### 1.3.1 Info and Relationships — A
**Requirement.** Structure and relationships conveyed visually are programmatically available.
**Bites.** `/blog` has `<div role="group">` with no accessible name (`role=group` is also what makes Pico stretch the chips).
A series post renders **three** unlabelled `nav` landmarks (site + two prev/next `series-nav` blocks in two unlabelled `aside`s).
Heading levels skip (h1 → h3 on `/blog`, `/projects`, `/contact`, `/series`); the W3C headings tutorial calls nesting by rank
best practice, but **no AA criterion requires sequential levels** — cleanup, not a failure.
**Verify / fix.** VoiceOver rotor (`VO+U`) landmarks; `document.querySelectorAll('nav, aside, [role]')` each needs a name.
Add `aria-label="Filter posts by type"` to the group; `aria-label="Site"` on the header nav; `aria-label="Series"` on the
`series_nav.html` nav and `aria-label="Series navigation"` on its `aside`. Give `post_list.html` an `h2` and its cards `h3`
when the list is not already under an `h2`. No visual change.
[SC](https://www.w3.org/TR/WCAG22/#info-and-relationships) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/info-and-relationships.html)

### 2.4.1 Bypass Blocks — A
**Requirement.** A mechanism to skip repeated blocks.
**Bites.** `<main>` + `<nav>` satisfy 2.4.1 through **ARIA11** (landmarks are a listed sufficient technique); not a failure. But
sighted keyboard users get no help skipping the five-item nav.
**Verify / fix.** First Tab should hit a skip link; rotor lists `main`. Add to `base.html`:
`<a class="skip-link" href="#main">Skip to content</a>` and `<main id="main" class="container">`, hidden until `:focus-visible`.
[SC](https://www.w3.org/TR/WCAG22/#bypass-blocks) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/bypass-blocks.html) · [ARIA11](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA11)

### 2.4.6 Headings and Labels — AA
**Requirement.** Headings and labels describe topic or purpose.
**Bites.** Headings are descriptive; the chip labelled **“All”** does not say all *what* and reads “All, Deepdives, Projects, Now”
out of context.
**Verify / fix.** Read the rotor link list with no page context. Rename to “All posts” (+ the group label above).
[SC](https://www.w3.org/TR/WCAG22/#headings-and-labels) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/headings-and-labels.html)

### 2.4.7 Focus Visible — AA
**Requirement.** Some mode of operation shows a visible, non-time-limited focus indicator.
**Bites.** Passes: every link, chip and the burger gets Pico’s 2.375 px ring on Tab (the brand fades it in over 0.2 s; measure
after the transition). Its contrast fails 1.4.11 — the criterion to fix; do not remove the indicator.
**Verify / fix.** Tab every route at 375 and 1024 px; `document.activeElement` must always have a visible ring, including after
an htmx swap. Fix with the 1.4.11 rule.
[SC](https://www.w3.org/TR/WCAG22/#focus-visible) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/focus-visible.html)

### 2.4.11 Focus Not Obscured (Minimum) — AA (new in 2.2)
**Requirement.** A focused component is not *entirely* hidden by author-created content.
**Bites.** Nothing today: no sticky/fixed header, no modals, heading anchors have nothing to land under; the open burger menu is
user-opened and dismissible (Note 2). **Verify / fix.** Tab with the burger open at 375 px and via `#heading` anchors. If a
sticky header ships, add `html { scroll-padding-top: <header height> }` and re-test.
[SC](https://www.w3.org/TR/WCAG22/#focus-not-obscured-minimum) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/focus-not-obscured-minimum.html)

### 2.5.8 Target Size (Minimum) — AA (new in 2.2)
**Requirement.** Pointer targets ≥ 24×24 CSS px, with spacing/equivalent/inline/user-agent/essential exceptions.
**Bites.** Passes, measured: burger `summary` 40×42; chips 29 px tall (57–107 wide); desktop nav links 43 px tall. Card footer
links (“Code”, “Live”, “Write-up”) are ~20 px tall but inline in a text line → **Inline** exception. Don’t shrink padding to
solve 1.4.10.
**Verify / fix.** Measure bounding boxes at 320 and 1024 px. Keep ≥24 px; tighten only horizontal spacing.
[SC](https://www.w3.org/TR/WCAG22/#target-size-minimum) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html)

### 3.2 Predictable and 3.3 Input Assistance — N/A or pass
3.2.1/3.2.2 (A): no context change on focus or input; filters act on activation. 3.2.3/3.2.4/3.2.6: nav order, labels and the
burger’s contents are identical across routes, and the repeated “Contact” link keeps its position. 3.3.x needs input: `/contact`
is `mailto:`/external links only; re-open 3.3.2 (A), 3.3.3 (AA) and 3.3.7 (A) if a form ships. Compare nav DOM and tab order
across two routes; no fix. [3.2.3](https://www.w3.org/TR/WCAG22/#consistent-navigation) · [3.2.6](https://www.w3.org/TR/WCAG22/#consistent-help)

### 4.1.3 Status Messages — AA (htmx risk)
**Requirement.** Status messages are programmatically determinable without receiving focus.
**Bites.** Activating a filter chip with the keyboard swaps `#blog-content` (chips included): measured `document.activeElement`
becomes `BODY`, and the new post count is silent — lost focus (2.4.3, A) plus an unannounced result (4.1.3, AA). Stable `id`s
alone do not fix it; htmx restores focus for boosted navigation, not `outerHTML` swaps.
**Verify / fix.** Focus a chip, press Enter, check `document.activeElement` and listen. Keep the single swap wrapper (the
existing `TestBlogFiltersSwapTogetherWithPosts` depends on it) and: (1) when `isHX(r)`, emit `autofocus` on the chip matching
`.Filter` — htmx focuses `[autofocus]` in swapped content (vendor source, `Ne()`), and full page loads emit nothing, so no
focus steal; (2) add `<p role="status" aria-live="polite" class="sr-only">Showing N posts</p>` to the fragment.
[SC](https://www.w3.org/TR/WCAG22/#status-messages) · [Understanding](https://www.w3.org/WAI/WCAG22/Understanding/status-messages.html)

## 2. Beyond AA — cheap to do while fixing the above

- **2.4.13 Focus Appearance (AAA), 2.4.12 (AAA), 1.4.6 (AAA).** The 2 px `--accent` ring satisfies 2.4.13 for free; nothing
  is sticky (2.4.12); body text 15.84:1 passes 1.4.6 while `--muted` 6.77:1 sits just under the 7:1 bar — leave it.
- **2.4.3 Focus Order (A).** `hx-boost` swaps the body without moving focus or announcing a new page. Focusing `#main` after
  boosted navigation is the remaining htmx rough edge, but not an AA failure.
- **2.4.4 Link Purpose (A) and 2.3.3 (AAA).** “Code / Live / Write-up” are disambiguated by each card’s `h3`; only Pico’s
  0.2 s transitions animate, so gate any new motion behind `prefers-reduced-motion`. Polish: underline `.post-card-title a`,
  which currently looks like a plain heading.

## 3. Verification recipe (no JS build, no new toolchain)

**Automated, browser-only.** axe DevTools on `/`, `/blog`, a post, `/projects`, `/contact`, a 404; Lighthouse and WAVE as
second opinions. Gate on zero axe *critical/serious* issues, triage the rest here; run the Nu checker for duplicate ids.

**Reflow / spacing — console snippet on every route**
```js
// 1.4.10: must be true at 320 px and at 1280 px
document.documentElement.scrollWidth === document.documentElement.clientWidth

// 1.4.12: paste, re-run the line above, then eyeball for overlap
const s = document.createElement('style');
s.textContent = `*{line-height:1.5!important;letter-spacing:.12em!important;
  word-spacing:.16em!important} p{margin-bottom:2em!important}`;
document.head.append(s);
```

**Keyboard + focus (manual, 375 px and 1024 px)**
1. Tab from the URL bar to the footer: skip link first, no trap, focus never lands on `BODY` mid-page.
2. Every stop: ring visible and ≥3:1 (inspect `outline`/`box-shadow`), target ≥24 px.
3. Burger: Enter/Space opens, Tab enters the menu, no focus loss.
4. Filter chip: Enter swaps the list, focus stays on the active chip, count announced.

**Screen reader (VoiceOver).** Rotor → Landmarks: one “site” nav, named series navs, one `main`. Rotor → Headings: unique h1,
no skipped level within a list. Rotor → Links: filter labels make sense out of context.

**Contrast (once per token, repeat on palette change).** Text/background pairs, focus ring, chip border, `::selection`, and
Chroma tokens over `--code-bg` **and** the `.hl` line background. **No-JS pass:** disable JS — nav, burger `<details>`, filters
(plain links) and pagination still work.

## 4. Acceptance checklist (AA gate)

- [ ] `::selection` ≥ 4.5:1 (`--ink` on `--accent`).
- [ ] Focus indicator ≥ 3:1 on every control via `:focus-visible`; inactive chip boundary ≥ 3:1 (or underline it).
- [ ] `scrollWidth === clientWidth` at 320 px on all routes; header nav no longer overflows 768–1360 px.
- [ ] `.filters` wraps; no flex row depends on `nowrap`; column labels wrap under the 1.4.12 overrides.
- [ ] Group/nav/aside landmarks named; skip link + `<main id="main">`.
- [ ] Filter activation keeps focus and announces the result count; no-JS pass on nav, burger and filters.

## Sources

- WCAG 2.2 Recommendation — <https://www.w3.org/TR/WCAG22/> (anchors `#contrast-minimum`, `#non-text-contrast`, `#reflow`,
  `#text-spacing`, `#info-and-relationships`, `#bypass-blocks`, `#focus-visible`, `#focus-not-obscured-minimum`,
  `#target-size-minimum`, `#status-messages`, `#use-of-color`) · Understanding — <https://www.w3.org/WAI/WCAG22/Understanding/>
  (one page per SC slug; the focus-indicator paragraph is under `non-text-contrast.html`)
- Techniques: [G195](https://www.w3.org/WAI/WCAG22/Techniques/general/G195), [G224](https://www.w3.org/WAI/WCAG22/Techniques/general/G224),
  [ARIA11](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA11), [F73](https://www.w3.org/WAI/WCAG22/Techniques/failures/F73)
- [ARIA APG Disclosure](https://www.w3.org/WAI/ARIA/apg/patterns/disclosure/) ·
  [W3C headings tutorial](https://www.w3.org/WAI/tutorials/page-structure/headings/)
- [Chromium keyboard-focusable scrollers](https://developer.chrome.com/blog/keyboard-focusable-scrollers) — default from Chrome
  132; Safari/Firefox aren’t guaranteed, so don’t rely on it for `pre.chroma`
- [axe DevTools](https://www.deque.com/axe/devtools/) · [WAVE](https://wave.webaim.org/extension/)
