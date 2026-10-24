package site

import (
	"os"
	"strings"
	"testing"
)

// cssRule is one declaration block from custom.css, tagged with the media query
// that wraps it (empty at the top level). The responsive contract is largely CSS
// behaviour a Go test cannot execute, so this pins the rules that carry it.
type cssRule struct {
	media    string
	selector string
	body     string
}

func (r cssRule) has(decl string) bool { return strings.Contains(r.body, decl) }

// parseCSSRules flattens custom.css into rules. Comments are stripped first so
// prose cannot satisfy a declaration assertion. @media blocks are descended
// into; other at-rules are kept as rules with their prelude as the selector.
func parseCSSRules(t *testing.T, css string) []cssRule {
	t.Helper()
	var rules []cssRule
	var walk func(src, media string)
	walk = func(src, media string) {
		for {
			src = strings.TrimSpace(src)
			if src == "" {
				return
			}
			open := strings.IndexByte(src, '{')
			if open == -1 {
				t.Fatalf("unbalanced CSS after %q", firstLine(src))
			}
			prelude := strings.TrimSpace(src[:open])
			closeAt := matchingBrace(t, src, open)
			inner := src[open+1 : closeAt]
			if strings.HasPrefix(prelude, "@media") {
				walk(inner, prelude)
			} else {
				rules = append(rules, cssRule{media: media, selector: prelude, body: inner})
			}
			src = src[closeAt+1:]
		}
	}
	walk(stripCSSComments(t, css), "")
	return rules
}

func stripCSSComments(t *testing.T, css string) string {
	t.Helper()
	var b strings.Builder
	for {
		start := strings.Index(css, "/*")
		if start == -1 {
			b.WriteString(css)
			return b.String()
		}
		b.WriteString(css[:start])
		end := strings.Index(css[start:], "*/")
		if end == -1 {
			t.Fatal("unterminated CSS comment")
		}
		css = css[start+end+2:]
	}
}

func matchingBrace(t *testing.T, src string, open int) int {
	t.Helper()
	depth := 0
	for i := open; i < len(src); i++ {
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	t.Fatalf("unbalanced CSS block starting at %q", firstLine(src[open:]))
	return -1
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i != -1 {
		return s[:i]
	}
	return s
}

// findRule returns the rule for selector inside media ("" for top level).
func findRule(t *testing.T, rules []cssRule, media, selector string) cssRule {
	t.Helper()
	for _, r := range rules {
		if r.media == media && r.selector == selector {
			return r
		}
	}
	t.Fatalf("custom.css has no rule %q inside %q", selector, media)
	return cssRule{}
}

// Custom breakpoints match Pico's: 576 for the series nav stack, 768 and 1024
// for the layout grid. Anything else risks surprising Pico's own queries.
var (
	mediaUp768   = "@media (min-width: 768px)"
	mediaUp1024  = "@media (min-width: 1024px)"
	mediaDown576 = "@media (max-width: 575.98px)"
)

func TestResponsiveStylesheetContract(t *testing.T) {
	data, err := os.ReadFile("../../public/css/custom.css")
	if err != nil {
		t.Fatalf("read custom.css: %v", err)
	}
	rules := parseCSSRules(t, string(data))

	t.Run("filters wrap instead of overflowing at 320px", func(t *testing.T) {
		filters := findRule(t, rules, "", ".filters")
		for _, want := range []string{"flex-wrap: wrap;", "row-gap: .5rem;"} {
			if !filters.has(want) {
				t.Errorf(".filters missing %q; chips must wrap to a second row at 320px", want)
			}
		}
	})

	t.Run("header neutralises Pico's negative list margin", func(t *testing.T) {
		// The selector must outweigh Pico's `nav ul:last-of-type`, or the
		// declaration loses however correct it is.
		links := findRule(t, rules, "", "nav ul.site-links")
		if !links.has("margin-right: 0;") {
			t.Error("nav ul.site-links must set margin-right: 0 to cancel Pico's nav ul negative margin")
		}
	})

	t.Run("home reflows without an empty track", func(t *testing.T) {
		cols := findRule(t, rules, mediaUp768, ".home-columns")
		if !cols.has("repeat(auto-fit, minmax(0, 1fr))") {
			t.Error("home columns at 768px must use repeat(auto-fit, minmax(0, 1fr)) so an absent section leaves no empty track")
		}
		for _, r := range rules {
			if r.selector == ".home-columns" && strings.Contains(r.body, "repeat(3") {
				t.Errorf("%s: home columns use a fixed three-track grid: %s", r.media, r.body)
			}
		}
	})

	t.Run("home labels scale and may wrap", func(t *testing.T) {
		mid := findRule(t, rules, mediaUp768, ".home-col .section-label")
		if !mid.has("font-size: 1rem;") {
			t.Error("home column labels must be 1rem between 768 and 1023px")
		}
		wide := findRule(t, rules, mediaUp1024, ".home-col .section-label")
		if !wide.has("font-size: 1.25rem;") {
			t.Error("home column labels must be 1.25rem at 1024px and up")
		}
		for _, r := range rules {
			if r.selector == ".home-col .section-label" && strings.Contains(r.body, "nowrap") {
				t.Errorf("%s: home column labels must wrap; found white-space: nowrap", r.media)
			}
		}
	})

	t.Run("projects grid collapses one two four", func(t *testing.T) {
		if got := findRule(t, rules, "", ".projects-grid"); !got.has("grid-template-columns: 1fr;") {
			t.Error("projects grid must be one column below 768px")
		}
		if got := findRule(t, rules, mediaUp768, ".projects-grid"); !got.has("repeat(2, minmax(0, 1fr))") {
			t.Error("projects grid must be two columns from 768px")
		}
		if got := findRule(t, rules, mediaUp1024, ".projects-grid"); !got.has("repeat(4, minmax(0, 1fr))") {
			t.Error("projects grid must be four columns from 1024px")
		}
	})

	t.Run("series navigation stacks below 576px", func(t *testing.T) {
		if got := findRule(t, rules, "", ".series-nav nav"); !got.has("display: flex;") {
			t.Error("series navigation must be a row by default")
		}
		stacked := findRule(t, rules, mediaDown576, ".series-nav nav")
		if !stacked.has("flex-direction: column;") {
			t.Error("series prev/next must stack below 576px")
		}
	})

	t.Run("highlighted code scrolls inside its own box", func(t *testing.T) {
		for _, r := range rules {
			if strings.Contains(r.selector, "pre.chroma") && r.has("overflow-x: auto;") {
				return
			}
		}
		t.Error("pre.chroma must scroll a long code line internally instead of widening the page")
	})

	t.Run("only code blocks and wrapped tables scroll internally", func(t *testing.T) {
		if got := findRule(t, rules, "", ".table-scroll"); !got.has("overflow-x: auto;") {
			t.Error(".table-scroll must scroll wide tables internally")
		}
		for _, r := range rules {
			if r.has("overflow-x: auto;") && !strings.Contains(r.selector, "pre.chroma") && r.selector != ".table-scroll" {
				t.Errorf("%s: %q scrolls internally; only code and wrapped tables may", r.media, r.selector)
			}
		}
	})

	t.Run("container width and Pico breakpoints are unchanged", func(t *testing.T) {
		if got := findRule(t, rules, "", ".container"); !got.has("max-width: 68rem;") {
			t.Error(".container max-width must stay 68rem")
		}
		for _, r := range rules {
			if strings.Contains(r.media, "1280") || strings.Contains(r.media, "1536") {
				t.Errorf("%s: layout must not change at Pico's 1280/1536 breakpoints", r.media)
			}
		}
	})
}
