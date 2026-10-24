package site

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

func testServer(t *testing.T, blogFiles map[string]string, projects []content.Project) http.Handler {
	t.Helper()
	return testServerWithConfig(t, blogFiles, projects, RenderConfig{})
}

func testServerWithConfig(t *testing.T, blogFiles map[string]string, projects []content.Project, cfg RenderConfig) http.Handler {
	t.Helper()

	dir := t.TempDir()
	for rel, body := range blogFiles {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := content.Load(dir)
	if err != nil {
		t.Fatalf("content.Load() error = %v", err)
	}

	r, err := NewRenderer(os.DirFS("../../templates"), false)
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	s := New(idx, projects, r, os.DirFS("../../public"), cfg)
	return s.Routes()
}

func post(title, date, typ, extra string) string {
	return "---\ntitle: " + title + "\ndate: " + date + "\ntype: " + typ + "\n" + extra +
		"summary: summary of " + title + "\n---\nbody of " + title + "\n"
}

func defaultBlogFiles() map[string]string {
	return map[string]string{
		"deepdives/2026-01-05-http.md": post("HTTP Deepdive", "2026-01-05", "deepdive", ""),
		"projects/2026-01-01-p1.md":    post("Build Part 1", "2026-01-01", "project", "series: build\nseriesPart: 1\n"),
		"projects/2026-01-10-p2.md":    post("Build Part 2", "2026-01-10", "project", "series: build\nseriesPart: 2\n"),
		"now/2026-02-01-february.md":   post("February Now", "2026-02-01", "now", ""),
		"now/2026-03-01-march.md":      post("March Now", "2026-03-01", "now", ""),
	}
}

func defaultProjects() []content.Project {
	return []content.Project{{
		Title:       "Portfolio Site",
		Description: "This very website.",
		Featured:    true,
		Series:      "build",
	}}
}

func do(t *testing.T, h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRoutes(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("home renders featured project, recent posts and now", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"Portfolio Site", "March Now", "HTTP Deepdive"} {
			if !strings.Contains(body, want) {
				t.Errorf("home missing %q", want)
			}
		}
	})

	t.Run("home includes mobile burger nav with all sections", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		start := strings.Index(body, `<details class="dropdown mobile-nav">`)
		if start < 0 {
			t.Fatal("home missing mobile burger nav")
		}
		end := strings.Index(body[start:], "</details>")
		if end < 0 {
			t.Fatal("mobile burger nav is not closed")
		}
		menu := body[start : start+end]
		if !strings.Contains(menu, `aria-label="Menu"`) {
			t.Error("burger toggle missing accessible label")
		}
		for _, href := range []string{`href="/projects"`, `href="/blog"`, `href="/now"`, `href="/contact"`} {
			if !strings.Contains(menu, href) {
				t.Errorf("mobile nav missing %s", href)
			}
		}
	})

	t.Run("blog list shows all posts newest first", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"March Now", "February Now", "Build Part 2", "HTTP Deepdive", "Build Part 1"} {
			if !strings.Contains(body, want) {
				t.Errorf("blog list missing %q", want)
			}
		}
		if strings.Index(body, "March Now") > strings.Index(body, "Build Part 1") {
			t.Error("blog list not ordered newest first")
		}
	})

	t.Run("blog list filters by type", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=deepdive", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog?type=deepdive = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "HTTP Deepdive") {
			t.Error("filtered list missing deepdive post")
		}
		if strings.Contains(body, "March Now") || strings.Contains(body, "Build Part 1") {
			t.Error("filtered list contains posts of other types")
		}
	})

	t.Run("blog list with invalid type is 400", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=bogus", nil)
		if rec.Code != 400 {
			t.Fatalf("GET /blog?type=bogus = %d, want 400", rec.Code)
		}
	})

	t.Run("blog list returns a fragment for htmx requests", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", map[string]string{"HX-Request": "true"})
		if rec.Code != 200 {
			t.Fatalf("hx GET /blog = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "<!DOCTYPE html>") {
			t.Error("htmx response contains full page; want fragment")
		}
		if !strings.Contains(body, "March Now") || strings.Contains(body, "HTTP Deepdive") {
			t.Error("htmx fragment has wrong posts")
		}
	})

	t.Run("post page renders title and converted body", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/http", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/deepdive/http = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "HTTP Deepdive") {
			t.Error("post page missing title")
		}
		if !strings.Contains(body, "<p>body of HTTP Deepdive</p>") {
			t.Error("post page missing converted markdown body")
		}
	})

	t.Run("post page shows series navigation", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/project/p1", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/project/p1 = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Part 1 of 2") {
			t.Error("post page missing series position")
		}
		if !strings.Contains(body, `/blog/project/p2`) {
			t.Error("post page missing next-part link")
		}
	})

	t.Run("unknown post is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/missing", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /blog/deepdive/missing = %d, want 404", rec.Code)
		}
	})

	t.Run("invalid type in post URL is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/bogus/http", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /blog/bogus/http = %d, want 404", rec.Code)
		}
	})

	t.Run("series page lists parts in order", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/series/build", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/series/build = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Build Part 1") || !strings.Contains(body, "Build Part 2") {
			t.Error("series page missing parts")
		}
		if strings.Index(body, "Build Part 1") > strings.Index(body, "Build Part 2") {
			t.Error("series parts not in order")
		}
	})

	t.Run("unknown series is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/series/missing", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /blog/series/missing = %d, want 404", rec.Code)
		}
	})

	t.Run("now page renders the latest now post", func(t *testing.T) {
		rec := do(t, h, "GET", "/now", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /now = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "<p>body of March Now</p>") {
			t.Error("now page missing latest now body")
		}
		if strings.Contains(body, "body of February Now") {
			t.Error("now page contains an old now post")
		}
	})

	t.Run("projects page lists projects", func(t *testing.T) {
		rec := do(t, h, "GET", "/projects", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /projects = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Portfolio Site") {
			t.Error("projects page missing project")
		}
	})

	t.Run("static files are served", func(t *testing.T) {
		rec := do(t, h, "GET", "/static/css/custom.css", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /static/css/custom.css = %d, want 200", rec.Code)
		}
	})

	t.Run("unknown path is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/definitely-not-a-page", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /definitely-not-a-page = %d, want 404", rec.Code)
		}
	})
}

func TestEditorialStyling(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("nav brand exposes styling hook", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `class="brand"`) {
			t.Error("nav brand missing class=\"brand\" styling hook")
		}
	})

	t.Run("home intro is an editorial hero", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="page-hero"`) {
			t.Error("home intro missing page-hero block")
		}
		if !strings.Contains(body, `<h1 class="display">Jon Andoni</h1>`) {
			t.Error("home intro missing display heading")
		}
	})

	t.Run("now page has hero with eyebrow, display title and lede", func(t *testing.T) {
		rec := do(t, h, "GET", "/now", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /now = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`class="page-hero"`,
			`class="eyebrow"`,
			"Last updated",
			"March 2026",
			`<h1 class="display">March Now</h1>`,
			`class="lede"`,
			"summary of March Now",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("now page missing %q", want)
			}
		}
	})

	t.Run("blog list heading uses display style", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `<h1 class="display">Blog</h1>`) {
			t.Error("blog list missing display heading")
		}
	})

	t.Run("post page header has eyebrow and display title", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/http", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/deepdive/http = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="eyebrow"`) {
			t.Error("post page missing eyebrow")
		}
		if !strings.Contains(body, `<h1 class="display">HTTP Deepdive</h1>`) {
			t.Error("post page missing display title")
		}
	})
}

func TestHomeThreeColumns(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	if !strings.Contains(body, `class="home-columns"`) {
		t.Error("home missing home-columns 3-column wrapper")
	}
	for _, want := range []string{`class="home-col home-col-now"`, `class="home-col home-col-featured"`, `class="home-col home-col-recent"`} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing column %q", want)
		}
	}

	nowIdx := strings.Index(body, "home-col-now")
	featIdx := strings.Index(body, "home-col-featured")
	recentIdx := strings.Index(body, "home-col-recent")
	if nowIdx == -1 || featIdx == -1 || recentIdx == -1 {
		t.Fatal("home columns missing; cannot check order")
	}
	if !(nowIdx < featIdx && featIdx < recentIdx) {
		t.Error("home columns out of order; want NOW, Featured projects, Recent posts")
	}
}

func TestNowWithoutNowPosts(t *testing.T) {
	files := map[string]string{
		"deepdives/2026-01-05-http.md": post("HTTP Deepdive", "2026-01-05", "deepdive", ""),
	}
	h := testServer(t, files, nil)
	rec := do(t, h, "GET", "/now", nil)
	if rec.Code != 404 {
		t.Fatalf("GET /now with no now posts = %d, want 404", rec.Code)
	}
}

func TestHomeRecentPostsNoFilters(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, `id="blog-filters"`) {
		t.Error("home recent posts shows blog filters; want no filters on /")
	}
	for _, want := range []string{"Build Part 2", "HTTP Deepdive", "Build Part 1"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing recent post %q", want)
		}
	}
	if strings.Contains(body, "badge-now") {
		t.Error("home recent posts contains a NOW post; NOW posts belong in the NOW column only")
	}
}

func TestHomeMoreLinksShareSpacing(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<p class="home-more"><a href="/projects">`,
		`<p class="home-more"><a href="/blog">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing shared spacing hook %q", want)
		}
	}
}

func TestHomeFeaturedProjectDescriptionStyle(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<p class="project-card-desc">This very website.</p>`) {
		t.Error("featured project description missing shared muted description style (want class=\"project-card-desc\")")
	}
}

func TestContactPage(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/contact", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /contact = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Contact",
		"Get in touch",
		`href="https://x.com/BitsAndLogic"`,
		`href="https://www.linkedin.com/in/jonandonigaldos"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("contact page missing %q", want)
		}
	}
}

func TestNavHasContactLink(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `<li><a href="/contact">Contact</a></li>`) {
		t.Error("nav missing Contact link to /contact")
	}
}

func TestForcedDarkTheme(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("html forces dark theme", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `<html lang="en" data-theme="dark">`) {
			t.Error("html element must force data-theme=\"dark\"")
		}
	})

	t.Run("no theme toggle or theme scripts", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"theme-toggle", "theme.js", "localStorage"} {
			if strings.Contains(body, want) {
				t.Errorf("page must not contain %q (dark-only, no toggle)", want)
			}
		}
	})
}

func TestProjectsEqualHeightGrid(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/projects", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /projects = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "projects-grid") {
		t.Error("projects page missing projects-grid hook for the equal-height card grid")
	}
	if !strings.Contains(body, `class="project-card"`) {
		t.Error("projects page missing project cards")
	}
}

func TestProjectCardFooterAlwaysRendered(t *testing.T) {
	// Even a project with no Code/Live/Write-up links must render the
	// footer element, so CSS can pin it to the card bottom and every
	// card keeps the same structure.
	projects := []content.Project{{
		Title:       "Linkless",
		Description: "no repo, demo or series",
	}}
	h := testServer(t, defaultBlogFiles(), projects)

	rec := do(t, h, "GET", "/projects", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /projects = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	cardIdx := strings.Index(body, `class="project-card"`)
	if cardIdx == -1 {
		t.Fatal("projects page missing project card")
	}
	rest := body[cardIdx:]
	footerIdx := strings.Index(rest, "<footer>")
	endIdx := strings.Index(rest, "</article>")
	if footerIdx == -1 || endIdx == -1 || footerIdx > endIdx {
		t.Error("project card missing footer element before </article>; footer must always render for bottom-pinning")
	}
}

func TestProjectCardTagsAlignedHook(t *testing.T) {
	t.Run("tags row has a styling hook", func(t *testing.T) {
		projects := []content.Project{{
			Title:       "Stacked",
			Description: "has stack tags",
			Stack:       []string{"go", "htmx"},
			Repo:        "https://example.com/stacked",
		}}
		h := testServer(t, defaultBlogFiles(), projects)

		rec := do(t, h, "GET", "/projects", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /projects = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `class="project-card-tags"`) {
			t.Error("project card tags row missing project-card-tags hook for bottom alignment")
		}
	})

	t.Run("card without stack keeps footer structure", func(t *testing.T) {
		projects := []content.Project{{
			Title:       "Nostack",
			Description: "no stack tags",
			Repo:        "https://example.com/nostack",
		}}
		h := testServer(t, defaultBlogFiles(), projects)

		rec := do(t, h, "GET", "/projects", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /projects = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		cardIdx := strings.Index(body, `class="project-card"`)
		if cardIdx == -1 {
			t.Fatal("projects page missing project card")
		}
		rest := body[cardIdx:]
		endIdx := strings.Index(rest, "</article>")
		if endIdx == -1 {
			t.Fatal("project card missing </article>")
		}
		card := rest[:endIdx]
		if strings.Contains(card, "project-card-tags") {
			t.Error("stackless card must not render a tags row")
		}
		if !strings.Contains(card, "<footer>") {
			t.Error("stackless card missing footer element for bottom-pinning")
		}
	})
}

func TestProjectsRowDividers(t *testing.T) {
	mkProjects := func(n int) []content.Project {
		ps := make([]content.Project, n)
		for i := range ps {
			ps[i].Title = "Project"
			ps[i].Description = "desc"
		}
		return ps
	}

	cases := []struct {
		name         string
		count        int
		wantDividers int
	}{
		{"one row has no divider", 4, 0},
		{"two rows have one divider", 5, 1},
		{"three rows have two dividers", 9, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := testServer(t, defaultBlogFiles(), mkProjects(tc.count))

			rec := do(t, h, "GET", "/projects", nil)
			if rec.Code != 200 {
				t.Fatalf("GET /projects = %d, want 200", rec.Code)
			}
			body := rec.Body.String()
			if got := strings.Count(body, "projects-divider"); got != tc.wantDividers {
				t.Errorf("projects-divider count = %d, want %d (%d projects)", got, tc.wantDividers, tc.count)
			}
			if got := strings.Count(body, `class="project-card"`); got != tc.count {
				t.Errorf("project-card count = %d, want %d", got, tc.count)
			}
		})
	}
}

func TestNavHxBoost(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("nav is boosted for instant navigation", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `<nav hx-boost="true">`) {
			t.Error("nav missing hx-boost=\"true\" for htmx-boosted navigation")
		}
	})

	t.Run("boosted blog request returns full page not fragment", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", map[string]string{
			"HX-Request": "true",
			"HX-Boosted": "true",
		})
		if rec.Code != 200 {
			t.Fatalf("boosted GET /blog = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, "<!DOCTYPE html>") {
			t.Error("boosted blog response missing full page; got fragment, want full page")
		}
	})

	t.Run("non-boosted htmx blog request still returns fragment", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", map[string]string{"HX-Request": "true"})
		if rec.Code != 200 {
			t.Fatalf("hx GET /blog = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); strings.Contains(body, "<!DOCTYPE html>") {
			t.Error("htmx fragment response contains full page; want fragment")
		}
	})
}

func TestHomeCapsFeaturedAndRecentAtFour(t *testing.T) {
	files := map[string]string{
		"deepdives/2026-01-01-post-1.md": post("Post 1", "2026-01-01", "deepdive", ""),
		"deepdives/2026-01-02-post-2.md": post("Post 2", "2026-01-02", "deepdive", ""),
		"deepdives/2026-01-03-post-3.md": post("Post 3", "2026-01-03", "deepdive", ""),
		"deepdives/2026-01-04-post-4.md": post("Post 4", "2026-01-04", "deepdive", ""),
		"deepdives/2026-01-05-post-5.md": post("Post 5", "2026-01-05", "deepdive", ""),
		"deepdives/2026-01-06-post-6.md": post("Post 6", "2026-01-06", "deepdive", ""),
	}
	var projects []content.Project
	for i := 1; i <= 6; i++ {
		projects = append(projects, content.Project{
			Title:       "Featured " + string(rune('0'+i)),
			Description: "desc",
			Featured:    true,
		})
	}
	h := testServer(t, files, projects)

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{"Featured 1", "Featured 2", "Featured 3", "Featured 4"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing featured %q", want)
		}
	}
	for _, want := range []string{"Featured 5", "Featured 6"} {
		if strings.Contains(body, want) {
			t.Errorf("home shows more than 4 featured projects; found %q", want)
		}
	}
	for _, want := range []string{"Post 6", "Post 5", "Post 4", "Post 3"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing recent post %q", want)
		}
	}
	for _, want := range []string{"Post 2", "Post 1"} {
		if strings.Contains(body, want) {
			t.Errorf("home shows more than 4 recent posts; found %q", want)
		}
	}
}

func TestBlogPageIndependentFromHome(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, target := range []string{"/blog", "/blog?type=deepdive"} {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != 200 {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{`class="post-card"`, `id="post-list"`} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing %q", target, want)
			}
		}
		for _, leak := range []string{"home-col", "home-more", "home-stack", "home-recent"} {
			if strings.Contains(body, leak) {
				t.Errorf("GET %s contains home hook %q; blog must stay independent from home", target, leak)
			}
		}
	}

	rec := do(t, h, "GET", "/blog?type=now", map[string]string{"HX-Request": "true"})
	if rec.Code != 200 {
		t.Fatalf("hx GET /blog = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `id="post-list"`) {
		t.Error("htmx blog fragment missing post list")
	}
	if strings.Contains(body, "home-col") || strings.Contains(body, "home-more") {
		t.Error("htmx blog fragment contains home hook; blog must stay independent from home")
	}
}

func TestHomeRecentExcludesNow(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "badge-now") {
		t.Error("home recent posts contains a NOW post; NOW posts belong in the NOW column only")
	}
	for _, want := range []string{"Build Part 2", "HTTP Deepdive", "Build Part 1"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing recent non-NOW post %q", want)
		}
	}
	if !strings.Contains(body, "summary of March Now") {
		t.Error("home NOW column missing latest NOW post")
	}
}

func TestBlogListHasNoLimit(t *testing.T) {
	files := map[string]string{
		"deepdives/2026-01-01-post-1.md": post("Post 1", "2026-01-01", "deepdive", ""),
		"deepdives/2026-01-02-post-2.md": post("Post 2", "2026-01-02", "deepdive", ""),
		"deepdives/2026-01-03-post-3.md": post("Post 3", "2026-01-03", "deepdive", ""),
		"deepdives/2026-01-04-post-4.md": post("Post 4", "2026-01-04", "deepdive", ""),
		"deepdives/2026-01-05-post-5.md": post("Post 5", "2026-01-05", "deepdive", ""),
		"deepdives/2026-01-06-post-6.md": post("Post 6", "2026-01-06", "deepdive", ""),
	}
	h := testServer(t, files, nil)

	rec := do(t, h, "GET", "/blog", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /blog = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Post 1", "Post 2", "Post 3", "Post 4", "Post 5", "Post 6"} {
		if !strings.Contains(body, want) {
			t.Errorf("blog list missing %q; blog must show all posts with no limit", want)
		}
	}
	for _, want := range []string{`id="blog-filters"`, ">All<", ">Deepdives<", ">Projects<", ">Now<"} {
		if !strings.Contains(body, want) {
			t.Errorf("blog list missing filter hook %q", want)
		}
	}
}

func TestBlogFilterHighlight(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	cases := []struct {
		name      string
		target    string
		wantHref  string
		wantLabel string
		notHrefs  []string
		hxRequest bool
	}{
		{"all full page", "/blog", `/blog"`, "All", []string{`/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, false},
		{"deepdive full page", "/blog?type=deepdive", `/blog?type=deepdive"`, "Deepdives", []string{`/blog?type=project"`, `/blog?type=now"`}, false},
		{"all htmx", "/blog", `/blog"`, "All", []string{`/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, true},
		{"deepdive htmx", "/blog?type=deepdive", `/blog?type=deepdive"`, "Deepdives", []string{`/blog?type=project"`, `/blog?type=now"`}, true},
		{"project htmx", "/blog?type=project", `/blog?type=project"`, "Projects", nil, true},
		{"now htmx", "/blog?type=now", `/blog?type=now"`, "Now", nil, true},
	}

	for _, tc := range cases {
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
			if got := strings.Count(body, `aria-current="true"`); got != 1 {
				t.Fatalf("want exactly 1 highlighted filter, got %d in %q", got, tc.target)
			}
			idx := strings.Index(body, `aria-current="true"`)
			hrefIdx := strings.LastIndex(body[:idx], "<a ")
			if hrefIdx == -1 || !strings.Contains(body[hrefIdx:idx], "href=\""+tc.wantHref) {
				t.Errorf("highlighted filter is not %q (%s); got %q", tc.wantLabel, tc.wantHref, body[hrefIdx:idx])
			}
		})
	}
}

func TestBlogFiltersSwapTogetherWithPosts(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, tc := range []struct {
		name      string
		target    string
		hxRequest bool
	}{
		{"full page", "/blog?type=deepdive", false},
		{"htmx fragment", "/blog?type=deepdive", true},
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

			// Filters and posts must live inside one swap wrapper so a
			// single htmx swap updates both at the same time.
			wrapIdx := strings.Index(body, `id="blog-content"`)
			filtersIdx := strings.Index(body, `id="blog-filters"`)
			listIdx := strings.Index(body, `id="post-list"`)
			if wrapIdx == -1 {
				t.Fatal("missing id=\"blog-content\" swap wrapper")
			}
			if filtersIdx == -1 || listIdx == -1 {
				t.Fatal("swap wrapper must contain both filters and post list")
			}
			if !(wrapIdx < filtersIdx && wrapIdx < listIdx) {
				t.Error("filters and post list must be inside the blog-content wrapper")
			}
			// One atomic swap, not a targeted swap plus an OOB side-swap.
			if strings.Contains(body, "hx-swap-oob") {
				t.Error("filters must not use hx-swap-oob; they swap together with the posts")
			}
			if !strings.Contains(body, `hx-target="#blog-content"`) {
				t.Error("filter links must target the shared blog-content wrapper")
			}
			if strings.Contains(body, `hx-target="#post-list"`) {
				t.Error("filter links must not target only the post list")
			}
		})
	}
}
