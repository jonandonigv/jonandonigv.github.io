package site

import (
	"html"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// richPost has prose, two highlighted code blocks and a table, so the reading
// surface tests can assert the body wrapper and its internals at once.
func richPost() string {
	return "---\n" +
		"title: Reading Surface\n" +
		"date: 2026-05-01\n" +
		"type: deepdive\n" +
		"summary: A post with code and a table.\n" +
		"---\n" +
		"## First section\n\n" +
		"Some prose with `inline code` in it.\n\n" +
		"```go\n" +
		"fmt.Println(\"hello\")\n" +
		"```\n\n" +
		"## Table section\n\n" +
		"| left | right |\n|---|---|\n| 1 | 2 |\n\n" +
		"```sh\n" +
		"echo again\n" +
		"```\n"
}

func richBlogFiles() map[string]string {
	files := defaultBlogFiles()
	files["deepdives/2026-05-01-reading-surface.md"] = richPost()
	files["now/2026-05-02-rich-now.md"] = "---\n" +
		"title: Rich Now\n" +
		"date: 2026-05-02\n" +
		"type: now\n" +
		"summary: A now update with code.\n" +
		"---\n" +
		"## Working on\n\n" +
		"```go\n" +
		"fmt.Println(\"now\")\n" +
		"```\n"
	return files
}

var projectCardRE = regexp.MustCompile(`(?s)<article class="project-card[^"]*"[^>]*>(.*?)</article>`)
var headingInCardRE = regexp.MustCompile(`(?s)<h([1-6])[^>]*>`)
var htmlTagRE = regexp.MustCompile(`(?s)<[^>]*>`)

// visibleText strips markup so an assertion can prove the whole string reached
// the reader even when highlighting splits it across spans.
func visibleText(body string) string {
	return html.UnescapeString(htmlTagRE.ReplaceAllString(body, ""))
}

func headingLevels(t *testing.T, body string) []string {
	t.Helper()
	var levels []string
	for _, card := range projectCardRE.FindAllStringSubmatch(body, -1) {
		m := headingInCardRE.FindStringSubmatch(card[1])
		if m == nil {
			t.Fatalf("project card has no heading: %s", card[1])
		}
		levels = append(levels, m[1])
	}
	return levels
}

func TestPostBodyHasProseWrapper(t *testing.T) {
	h := testServer(t, richBlogFiles(), defaultProjects())
	rec := do(t, h, "GET", "/blog/deepdive/reading-surface", nil)
	if rec.Code != 200 {
		t.Fatalf("GET rich post = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	start := strings.Index(body, `<div class="post-body">`)
	if start == -1 {
		t.Fatal("post body is not wrapped in .post-body, so prose and code styles do not apply")
	}
	wrapper := body[start:]
	if end := strings.Index(wrapper, "</div>"); end != -1 {
		wrapper = wrapper[:end]
	}
	for _, want := range []string{`<h2 id="first-section">`, `<pre class="chroma" tabindex="0">`, "Some prose with"} {
		if !strings.Contains(wrapper, want) {
			t.Errorf("post body wrapper missing %q", want)
		}
	}
}

func TestEveryCodeBlockIsKeyboardFocusable(t *testing.T) {
	h := testServer(t, richBlogFiles(), defaultProjects())
	for _, target := range []string{"/blog/deepdive/reading-surface", "/now"} {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != 200 {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		body := rec.Body.String()
		blocks := strings.Count(body, `<pre class="chroma`)
		focusable := strings.Count(body, `<pre class="chroma" tabindex="0">`)
		if blocks == 0 {
			t.Errorf("%s has no rendered code blocks to check", target)
		}
		if blocks != focusable {
			t.Errorf("%s: %d/%d pre.chroma blocks are in the tab order", target, focusable, blocks)
		}
	}
}

func TestSeriesNavigationHasDistinctAsides(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, tc := range []struct {
		name     string
		target   string
		wantLink string
	}{
		{"first part links forward", "/blog/project/p1", "/blog/project/p2"},
		{"last part links back", "/blog/project/p2", "/blog/project/p1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", tc.target, rec.Code)
			}
			body := rec.Body.String()

			before := strings.Index(body, `<aside class="series-nav" aria-label="Series navigation before post">`)
			after := strings.Index(body, `<aside class="series-nav" aria-label="Series navigation after post">`)
			bodyStart := strings.Index(body, `<div class="post-body">`)
			if before == -1 || after == -1 || bodyStart == -1 {
				t.Fatalf("series asides or body missing: before=%d after=%d body=%d", before, after, bodyStart)
			}
			if !(before < bodyStart && bodyStart < after) {
				t.Error("series navigation must render once before and once after the body")
			}
			for _, want := range []string{
				`<nav aria-label="Series parts before this post">`,
				`<nav aria-label="Series parts after this post">`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("post missing named series navigation %q", want)
				}
			}
			if got := strings.Count(body, tc.wantLink); got != 2 {
				t.Errorf("part link %s appears %d times, want once before and once after the body", tc.wantLink, got)
			}
			if got := len(regexp.MustCompile(`aria-label="Series navigation (before|after) post"`).FindAllString(body, -1)); got != 2 {
				t.Errorf("series aside label count = %d, want 2", got)
			}
		})
	}
}

func TestProjectCardHeadingLevelsAreContextual(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	cases := []struct {
		name   string
		target string
		want   string
	}{
		{"home column", "/", "3"},
		{"projects page", "/projects", "2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", tc.target, rec.Code)
			}
			levels := headingLevels(t, rec.Body.String())
			if len(levels) == 0 {
				t.Fatal("page has no project cards to check")
			}
			for _, got := range levels {
				if got != tc.want {
					t.Errorf("project card heading level = h%s, want h%s", got, tc.want)
				}
			}
		})
	}
}

func TestContactAnd404CardHeadingsStaySecondLevel(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())
	for _, tc := range []struct {
		name   string
		target string
	}{
		{"contact page", "/contact"},
		{"404 page", "/definitely-not-a-page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.target, nil)
			if rec.Code != 200 && rec.Code != 404 {
				t.Fatalf("GET %s = %d, want 200 or 404", tc.target, rec.Code)
			}
			for _, level := range headingLevels(t, rec.Body.String()) {
				if level != "2" {
					t.Errorf("card heading level = h%s, want h2", level)
				}
			}
		})
	}
}

func TestWideTablesScrollInsideANamedWrapper(t *testing.T) {
	h := testServer(t, richBlogFiles(), defaultProjects())
	rec := do(t, h, "GET", "/blog/deepdive/reading-surface", nil)
	if rec.Code != 200 {
		t.Fatalf("GET rich post = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	wrapper := `<div class="table-scroll" role="region" aria-label="Table 1" tabindex="0"><table>`
	if !strings.Contains(body, wrapper) {
		t.Error("rendered table is not inside a focusable, named scroll wrapper")
	}
	if !strings.Contains(body, `</table></div>`) {
		t.Error("table scroll wrapper is not closed")
	}
}

// stressBlogFiles loads the non-shipping stress fixtures from the content
// package's testdata so the reading surface is exercised with long titles,
// many tags, unbroken strings and long series names.
func stressBlogFiles(t *testing.T) map[string]string {
	t.Helper()
	root := os.DirFS("../content/testdata/stress")
	files := make(map[string]string)
	err := fs.WalkDir(root, "blogs", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		files[strings.TrimPrefix(p, "blogs/")] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("read stress fixtures: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no stress fixtures found under internal/content/testdata/stress/blogs")
	}
	return files
}

func TestStressFixturesRenderCompletely(t *testing.T) {
	h := testServer(t, stressBlogFiles(t), nil)

	longTitle := "A very long post title that must wrap cleanly at three hundred and twenty pixels without losing a single word of its meaning or forcing the page to scroll sideways"
	longCode := `fmt.Println("this-is-one-unbroken-code-line-that-must-scroll-inside-its-own-pre-and-never-widen-the-page-beyond-the-viewport")`
	longSeries := "a-long-series-name-that-should-wrap-in-navigation-and-in-the-series-index-without-ever-forcing-horizontal-scroll"
	tags := []string{"go", "http", "routing", "accessibility", "performance", "testing", "markdown", "templates", "css", "htmx", "postgres", "raft"}

	rec := do(t, h, "GET", "/blog/deepdive/stress-long-title", nil)
	if rec.Code != 200 {
		t.Fatalf("GET stress post = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	visible := visibleText(body)
	if !strings.Contains(visible, longTitle) {
		t.Error("long title was truncated or escaped")
	}
	for _, tag := range tags {
		if !strings.Contains(body, "#"+tag) {
			t.Errorf("tag %q missing from the rendered post", tag)
		}
	}
	if !strings.Contains(visible, longCode) {
		t.Error("long code line was truncated")
	}
	if !strings.Contains(body, `class="table-scroll"`) {
		t.Error("stress table is not wrapped for internal scrolling")
	}

	seriesRec := do(t, h, "GET", "/blog/series/"+longSeries, nil)
	if seriesRec.Code != 200 {
		t.Fatalf("GET long series = %d, want 200", seriesRec.Code)
	}
	if !strings.Contains(seriesRec.Body.String(), longSeries) {
		t.Error("long series name was truncated on the series index")
	}

	partRec := do(t, h, "GET", "/blog/project/stress-long-series-part-one", nil)
	if partRec.Code != 200 {
		t.Fatalf("GET long series part = %d, want 200", partRec.Code)
	}
	part := partRec.Body.String()
	for _, want := range []string{
		longSeries,
		`aria-label="Series navigation before post"`,
		`aria-label="Series navigation after post"`,
	} {
		if !strings.Contains(part, want) {
			t.Errorf("long-series post missing %q", want)
		}
	}
}
