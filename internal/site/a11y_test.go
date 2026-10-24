package site

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

var (
	firstFocusableRE = regexp.MustCompile(`(?is)<(?:a|button|summary|input|select|textarea)\b[^>]*>`)
	headingRE        = regexp.MustCompile(`(?i)<h([1-6])\b`)
	titleRE          = regexp.MustCompile(`(?s)<title>(.*?)</title>`)
	navLabelRE       = regexp.MustCompile(`<nav[^>]*aria-label="Site"`)
)

type pageTarget struct {
	name   string
	target string
}

// pageTargets is one rendered route per page template, used by the structural
// shell assertions.
func pageTargets() []pageTarget {
	return []pageTarget{
		{"home", "/"},
		{"projects", "/projects"},
		{"blog list", "/blog"},
		{"post", "/blog/deepdive/http"},
		{"series", "/blog/series/build"},
		{"now", "/now"},
		{"contact", "/contact"},
		{"404", "/definitely-not-a-page"},
	}
}

func renderTargets(t *testing.T) map[string]string {
	t.Helper()
	h := testServer(t, defaultBlogFiles(), defaultProjects())
	pages := make(map[string]string)
	for _, tc := range pageTargets() {
		rec := do(t, h, "GET", tc.target, nil)
		if rec.Code != 200 && rec.Code != 404 {
			t.Fatalf("GET %s = %d, want 200 or 404", tc.target, rec.Code)
		}
		pages[tc.name] = rec.Body.String()
	}
	return pages
}

func eachPage(t *testing.T, check func(t *testing.T, body string)) {
	t.Helper()
	for name, body := range renderTargets(t) {
		body := body
		t.Run(name, func(t *testing.T) { check(t, body) })
	}
}

func TestSkipLinkIsFirstFocusable(t *testing.T) {
	eachPage(t, func(t *testing.T, body string) {
		bodyStart := strings.Index(body, "<body>")
		if bodyStart == -1 {
			t.Fatal("page has no <body>")
		}
		first := firstFocusableRE.FindString(body[bodyStart:])
		if !strings.HasPrefix(first, `<a class="skip-link" href="#main">`) {
			t.Errorf("first focusable element = %q, want the skip link", first)
		}
		if !strings.Contains(body, `>Skip to content</a>`) {
			t.Error("skip link is missing its visible label")
		}
	})
}

func TestMainIsProgrammaticallyFocusable(t *testing.T) {
	eachPage(t, func(t *testing.T, body string) {
		mainRE := regexp.MustCompile(`<main\b[^>]*>`)
		main := mainRE.FindString(body)
		if main == "" {
			t.Fatal("page has no <main>")
		}
		for _, want := range []string{`id="main"`, `tabindex="-1"`} {
			if !strings.Contains(main, want) {
				t.Errorf("<main> missing %s: %s", want, main)
			}
		}
	})
}

func TestSiteNavIsNamed(t *testing.T) {
	eachPage(t, func(t *testing.T, body string) {
		if got := len(navLabelRE.FindAllString(body, -1)); got != 1 {
			t.Errorf("nav[aria-label=Site] count = %d, want exactly 1", got)
		}
	})
}

func TestHeadingStructure(t *testing.T) {
	eachPage(t, func(t *testing.T, body string) {
		matches := headingRE.FindAllStringSubmatch(body, -1)
		if len(matches) == 0 {
			t.Fatal("page has no headings")
		}
		if got := strings.Count(body, "<h1"); got != 1 {
			t.Fatalf("h1 count = %d, want exactly 1", got)
		}

		previous := 0
		for _, m := range matches {
			level := int(m[1][0] - '0')
			if previous == 0 {
				if level != 1 {
					t.Fatalf("first heading is h%d, want h1", level)
				}
			} else if level > previous+1 {
				t.Fatalf("heading h%d follows h%d and skips a level", level, previous)
			}
			previous = level
		}
	})
}

func TestSingleContentinfo(t *testing.T) {
	eachPage(t, func(t *testing.T, body string) {
		if got := strings.Count(body, `<footer class="container site-footer">`); got != 1 {
			t.Errorf("site footer count = %d, want exactly 1", got)
		}
		if strings.Contains(body, `role="contentinfo"`) {
			t.Error("role=contentinfo must come from the single site footer, not a duplicate role")
		}
	})
}

func TestUniqueTitlesAndDescriptions(t *testing.T) {
	titles := make(map[string]string)
	for name, body := range renderTargets(t) {
		m := titleRE.FindStringSubmatch(body)
		if m == nil || strings.TrimSpace(m[1]) == "" {
			t.Errorf("%s: missing <title>", name)
			continue
		}
		title := strings.TrimSpace(m[1])
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s share the title %q", name, other, title)
		}
		titles[title] = name

		if !strings.Contains(body, `<meta name="description" content="`) {
			t.Errorf("%s: missing meta description", name)
		}
	}
}

func TestBlogFilterLandmarks(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, tc := range []struct {
		name      string
		target    string
		hxRequest bool
	}{
		{"full page", "/blog?type=essay", false},
		{"htmx fragment", "/blog?type=essay", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var headers map[string]string
			if tc.hxRequest {
				headers = map[string]string{"HX-Request": "true"}
			}
			rec := do(t, h, "GET", tc.target, headers)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", tc.target, rec.Code)
			}
			body := rec.Body.String()
			for _, want := range []string{
				`role="group" aria-label="Filter posts by type"`,
				`<h2 class="sr-only">Essays</h2>`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s missing %q", tc.target, want)
				}
			}
		})
	}
}

func TestProjectCardLinksCarryProjectContext(t *testing.T) {
	projects := []content.Project{{
		Slug:        "distribkv",
		Title:       "DistribKV",
		Description: "A distributed key-value store.",
		Repo:        "https://github.com/jonandonigv/distribKV",
		Demo:        "https://distribkv.dev",
		Featured:    true,
	}}
	files := defaultBlogFiles()
	files["projects/2026-06-01-distribkv.md"] = post("DistribKV Write-up", "2026-06-01", "project", "project: distribkv\n")
	h := testServer(t, files, projects)

	for _, target := range []string{"/", "/projects"} {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != 200 {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`aria-label="Code — DistribKV"`,
			`aria-label="Live — DistribKV"`,
			`aria-label="Write-up — DistribKV"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing project-context link name %q", target, want)
			}
		}
	}
}

func cssVar(t *testing.T, css, name string) string {
	t.Helper()
	re := regexp.MustCompile(regexp.QuoteMeta(name) + `:\s*(#[0-9a-fA-F]{6})`)
	m := re.FindStringSubmatch(css)
	if m == nil {
		t.Fatalf("custom.css missing colour token %s", name)
	}
	return m[1]
}

func luminance(hex string) float64 {
	hex = strings.TrimPrefix(hex, "#")
	channel := func(i int) float64 {
		v, _ := strconv.ParseInt(hex[i:i+2], 16, 64)
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(0) + 0.7152*channel(2) + 0.0722*channel(4)
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestStylesheetAccessibilityContract pins the palette contrast pairs, focus,
// selection, motion and wrapping rules from SPEC.md §5.1–5.2 so a stylesheet
// edit cannot quietly bring back the light theme or Pico's ring.
func TestStylesheetAccessibilityContract(t *testing.T) {
	data, err := os.ReadFile("../../public/css/custom.css")
	if err != nil {
		t.Fatalf("read custom.css: %v", err)
	}
	css := string(data)

	tokens := map[string]string{}
	for _, name := range []string{"--paper", "--ink", "--muted", "--line", "--line-strong", "--accent", "--code-bg"} {
		tokens[name] = cssVar(t, css, name)
	}

	for _, tc := range []struct {
		name  string
		fore  string
		back  string
		floor float64
	}{
		{"body text", "--ink", "--paper", 15.8},
		{"muted text", "--muted", "--paper", 6.7},
		{"muted code comment", "--muted", "--code-bg", 6.0},
		{"focus and dot", "--accent", "--paper", 7.8},
		{"selected text", "--paper", "--accent", 7.8},
		{"inactive control boundary", "--line-strong", "--paper", 3.4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := contrast(tokens[tc.fore], tokens[tc.back]); got < tc.floor {
				t.Errorf("contrast(%s, %s) = %.2f:1, want >= %.2f:1", tc.fore, tc.back, got, tc.floor)
			}
		})
	}

	t.Run("decorative rules stay decorative", func(t *testing.T) {
		if got := contrast(tokens["--line"], tokens["--paper"]); got >= 3.0 {
			t.Errorf("--line/--paper = %.2f:1; decorative rules must stay below control contrast", got)
		}
	})

	for _, tc := range []struct {
		name string
		want string
	}{
		{"dark color scheme", "color-scheme: dark;"},
		{"accent focus outline", "outline: 2px solid var(--accent) !important;"},
		{"Pico ring override", "box-shadow: none !important;"},
		{"inactive chip boundary", "border: 1px solid var(--line-strong);"},
		{"reduced motion query", "@media (prefers-reduced-motion: reduce)"},
		{"reduced motion transitions", "transition-duration: .01ms !important;"},
		{"long word wrapping", "overflow-wrap: break-word;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(css, tc.want) {
				t.Errorf("custom.css missing %q", tc.want)
			}
		})
	}

	for _, banned := range []string{
		"prefers-color-scheme",
		"color-scheme: light",
		"--paper: #faf8f3",
		"data-theme=\"light\"",
	} {
		if strings.Contains(css, banned) {
			t.Errorf("custom.css still contains light-theme marker %q", banned)
		}
	}

	selectionRE := regexp.MustCompile(`(?s)::selection\s*\{[^}]*background:\s*var\(--accent\)[^}]*color:\s*var\(--paper\)`)
	if !selectionRE.MatchString(css) {
		t.Error("::selection must render paper text on the accent background")
	}
}
