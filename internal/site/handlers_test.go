package site

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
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
	return testServerWithLoad(t, blogFiles, projects, cfg, content.LoadOptions{})
}

// testServerWithLoad builds a server over fixture content with explicit load
// options, so draft preview behaviour can be exercised through real handlers.
func testServerWithLoad(t *testing.T, blogFiles map[string]string, projects []content.Project, cfg RenderConfig, opts content.LoadOptions) http.Handler {
	t.Helper()

	dir := t.TempDir()
	for rel, body := range blogFiles {
		full := filepath.Join(dir, "blogs", rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := content.Load(os.DirFS(dir), opts)
	if err != nil {
		t.Fatalf("content.Load() error = %v", err)
	}
	projects, err = content.LinkProjects(idx, projects)
	if err != nil {
		t.Fatalf("content.LinkProjects() error = %v", err)
	}

	r, err := NewRenderer(os.DirFS("../../templates"), false, cfg.Assets)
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
		"deepdives/2026-01-05-http.md":  post("HTTP Deepdive", "2026-01-05", "deepdive", ""),
		"essays/2026-01-20-argument.md": post("An Essay", "2026-01-20", "essay", ""),
		"projects/2026-01-01-p1.md":     post("Build Part 1", "2026-01-01", "project", "series: build\nseriesPart: 1\n"),
		"projects/2026-01-10-p2.md":     post("Build Part 2", "2026-01-10", "project", "series: build\nseriesPart: 2\n"),
		"now/2026-02-01-february.md":    post("February Now", "2026-02-01", "now", ""),
		"now/2026-03-01-march.md":       post("March Now", "2026-03-01", "now", ""),
	}
}

func defaultProjects() []content.Project {
	return []content.Project{{
		Slug:        "portfolio-site",
		Title:       "Portfolio Site",
		Description: "This very website.",
		Featured:    true,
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

// column returns the rendered markup of one home column, so assertions can
// tell Recent posts apart from Essays when both contain post cards.
func column(t *testing.T, body, class string) string {
	t.Helper()
	start := strings.Index(body, `class="home-col `+class+`"`)
	if start == -1 {
		t.Fatalf("home column %q not found", class)
	}
	end := strings.Index(body[start:], "</section>")
	if end == -1 {
		t.Fatalf("home column %q is not closed", class)
	}
	return body[start : start+end]
}

func TestRoutes(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("home renders featured project, recent posts and essays", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"Portfolio Site", "HTTP Deepdive", "An Essay"} {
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
		if strings.Contains(body, "March Now") || strings.Contains(body, "Build Part 1") || strings.Contains(body, "An Essay") {
			t.Error("filtered list contains posts of other types")
		}
	})

	t.Run("blog list filters essays", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=essay", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog?type=essay = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "An Essay") {
			t.Error("filtered list missing essay")
		}
		if strings.Contains(body, "HTTP Deepdive") || strings.Contains(body, "March Now") || strings.Contains(body, "Build Part 1") {
			t.Error("essay filter contains posts of other types")
		}
		for _, want := range []string{`href="/blog?type=essay"`, ">Essays<"} {
			if !strings.Contains(body, want) {
				t.Errorf("essay filter missing chip hook %q", want)
			}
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

	t.Run("essay post page is served at its type URL", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/essay/argument", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/essay/argument = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "An Essay") || !strings.Contains(body, "<p>body of An Essay</p>") {
			t.Errorf("essay page missing title or body: %s", body)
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
	for _, want := range []string{
		`class="home-col home-col-featured"`,
		`class="home-col home-col-recent"`,
		`class="home-col home-col-essays"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing column %q", want)
		}
	}
	if strings.Contains(body, "home-col-now") {
		t.Error("home must not have a NOW column; NOW belongs on /now")
	}

	featIdx := strings.Index(body, "home-col-featured")
	recentIdx := strings.Index(body, "home-col-recent")
	essayIdx := strings.Index(body, "home-col-essays")
	if featIdx == -1 || recentIdx == -1 || essayIdx == -1 {
		t.Fatal("home columns missing; cannot check order")
	}
	if !(featIdx < recentIdx && recentIdx < essayIdx) {
		t.Error("home columns out of order; want Featured projects, Recent posts, Essays")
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

func TestHomeOmitsAbsentColumn(t *testing.T) {
	// With no essays published, the home grid must render only the two
	// populated columns and leave no empty third track to stretch.
	files := defaultBlogFiles()
	delete(files, "essays/2026-01-20-argument.md")
	h := testServer(t, files, defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "home-col-essays") {
		t.Error("home rendered the Essays column with no essays")
	}
	for _, want := range []string{`class="home-columns"`, "home-col-featured", "home-col-recent"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing %q", want)
		}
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
	recent := column(t, body, "home-col-recent")
	for _, want := range []string{"Build Part 2", "HTTP Deepdive", "Build Part 1"} {
		if !strings.Contains(recent, want) {
			t.Errorf("home recent column missing %q", want)
		}
	}
	if strings.Contains(recent, "badge-now") {
		t.Error("home recent posts contains a NOW post; NOW posts belong on /now")
	}
	if strings.Contains(recent, "An Essay") {
		t.Error("home recent posts contains an essay; essays belong in the Essays column")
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
		`<p class="home-more"><a href="/blog?type=essay">`,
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
		Slug:        "linkless",
		Title:       "Linkless",
		Description: "no repo, demo or write-up",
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
			Slug:        "stacked",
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
			Slug:        "nostack",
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
			ps[i].Slug = "project-" + strconv.Itoa(i)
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

func TestProjectCardsDeriveWriteUpLinks(t *testing.T) {
	files := map[string]string{
		"projects/2026-01-01-series-1.md": post("Series 1", "2026-01-01", "project",
			"series: distribkv-build\nseriesPart: 1\nproject: distribkv\n"),
		"projects/2026-01-02-series-2.md": post("Series 2", "2026-01-02", "project",
			"series: distribkv-build\nseriesPart: 2\nproject: distribkv\n"),
		"projects/2026-02-01-standalone.md": post("Standalone", "2026-02-01", "project",
			"project: redproxy\n"),
	}
	projects := []content.Project{
		{Slug: "distribkv", Title: "DistribKV", Description: "series write-up", Featured: true},
		{Slug: "redproxy", Title: "RedProxy", Description: "standalone write-up"},
		{Slug: "nowrite", Title: "Archive", Description: "nothing published"},
	}
	h := testServer(t, files, projects)

	rec := do(t, h, "GET", "/projects", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /projects = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	seriesCard := projectCard(t, body, "distribkv")
	if !strings.Contains(seriesCard, `href="/blog/series/distribkv-build"`) {
		t.Error("series project card does not link to the series index")
	}
	if !strings.Contains(seriesCard, `aria-label="Write-up — DistribKV"`) {
		t.Error("series project card write-up link lacks project context")
	}

	standaloneCard := projectCard(t, body, "redproxy")
	if !strings.Contains(standaloneCard, `href="/blog/project/standalone"`) {
		t.Error("standalone project card does not link to its post")
	}

	if card := projectCard(t, body, "nowrite"); strings.Contains(card, "Write-up") {
		t.Error("card without a published write-up renders a link")
	}

	homeRec := do(t, h, "GET", "/", nil)
	if homeRec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", homeRec.Code)
	}
	if home := homeRec.Body.String(); !strings.Contains(home, `href="/blog/series/distribkv-build"`) {
		t.Error("featured project card on home does not use the derived write-up link")
	}
}

// projectCard returns the rendered <article> anchored at id.
func projectCard(t *testing.T, body, id string) string {
	t.Helper()
	start := strings.Index(body, `id="`+id+`"`)
	if start == -1 {
		t.Fatalf("project card %q missing", id)
	}
	end := strings.Index(body[start:], "</article>")
	if end == -1 {
		t.Fatalf("project card %q is not closed", id)
	}
	return body[start : start+end]
}

func TestPostProjectBacklink(t *testing.T) {
	files := map[string]string{
		"projects/2026-01-01-standalone.md": post("Standalone", "2026-01-01", "project",
			"project: redproxy\n"),
	}
	projects := []content.Project{{Slug: "redproxy", Title: "RedProxy"}}
	h := testServer(t, files, projects)

	rec := do(t, h, "GET", "/blog/project/standalone", nil)
	if rec.Code != 200 {
		t.Fatalf("GET post = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`href="/projects#redproxy"`, "RedProxy"} {
		if !strings.Contains(body, want) {
			t.Errorf("post page missing project backlink %q", want)
		}
	}

	projectsRec := do(t, h, "GET", "/projects", nil)
	if projectsRec.Code != 200 {
		t.Fatalf("GET /projects = %d, want 200", projectsRec.Code)
	}
	if !strings.Contains(projectsRec.Body.String(), `id="redproxy"`) {
		t.Error("post backlink target is missing from /projects")
	}
}

func TestNavHxBoost(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("nav is not boosted", func(t *testing.T) {
		// hx-boost swaps a page without moving focus or announcing the new
		// document. The nav is plain links; only the blog filter swaps.
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "hx-boost") {
			t.Error("nav must not use hx-boost")
		}
		if !strings.Contains(body, `<nav aria-label="Site">`) {
			t.Error("nav must stay a plain, named navigation")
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

func TestHomeCapsFeaturedAtThreeAndRecentAtFour(t *testing.T) {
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
			Slug:        "featured-" + strconv.Itoa(i),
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

	for _, want := range []string{"Featured 1", "Featured 2", "Featured 3"} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing featured %q", want)
		}
	}
	for _, want := range []string{"Featured 4", "Featured 5", "Featured 6"} {
		if strings.Contains(body, want) {
			t.Errorf("home shows more than 3 featured projects; found %q", want)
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

func TestHomeEssaysAreThreeNewest(t *testing.T) {
	files := map[string]string{
		"essays/2026-01-01-essay-1.md": post("Essay 1", "2026-01-01", "essay", ""),
		"essays/2026-01-02-essay-2.md": post("Essay 2", "2026-01-02", "essay", ""),
		"essays/2026-01-03-essay-3.md": post("Essay 3", "2026-01-03", "essay", ""),
		"essays/2026-01-04-essay-4.md": post("Essay 4", "2026-01-04", "essay", ""),
		"deepdives/2026-01-05-http.md": post("HTTP Deepdive", "2026-01-05", "deepdive", ""),
	}
	h := testServer(t, files, defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	essays := column(t, body, "home-col-essays")

	for _, want := range []string{"Essay 4", "Essay 3", "Essay 2"} {
		if !strings.Contains(essays, want) {
			t.Errorf("home essays column missing %q", want)
		}
	}
	if strings.Contains(essays, "Essay 1") {
		t.Error("home essays column shows more than the three newest essays")
	}
	if !(strings.Index(essays, "Essay 4") < strings.Index(essays, "Essay 3") &&
		strings.Index(essays, "Essay 3") < strings.Index(essays, "Essay 2")) {
		t.Error("home essays column is not ordered newest first")
	}

	recent := column(t, body, "home-col-recent")
	for _, leak := range []string{"Essay 4", "Essay 3", "Essay 2", "Essay 1"} {
		if strings.Contains(recent, leak) {
			t.Errorf("home recent column contains %q; essays must stay in the Essays column", leak)
		}
	}
	if !strings.Contains(recent, "HTTP Deepdive") {
		t.Error("home recent column missing the newest non-essay post")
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

func TestHomeColumnsAreDisjoint(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	recent := column(t, body, "home-col-recent")
	essays := column(t, body, "home-col-essays")

	if strings.Contains(recent, "badge-now") {
		t.Error("home recent column contains a NOW post")
	}
	if strings.Contains(recent, "An Essay") {
		t.Error("home recent column contains an essay")
	}
	if !strings.Contains(essays, "An Essay") {
		t.Error("home essays column missing the newest essay")
	}
	if strings.Contains(essays, "badge-now") || strings.Contains(essays, "HTTP Deepdive") {
		t.Error("home essays column contains a non-essay post")
	}
	for _, want := range []string{"Build Part 2", "HTTP Deepdive", "Build Part 1"} {
		if !strings.Contains(recent, want) {
			t.Errorf("home recent column missing non-NOW, non-essay post %q", want)
		}
	}
	if strings.Contains(body, "summary of March Now") {
		t.Error("home renders the latest NOW post; NOW belongs only on /now")
	}
	if !strings.Contains(body, "All essays &rarr;") {
		t.Error("home essays column missing its more-link")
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
	for _, want := range []string{`id="blog-filters"`, ">All posts<", ">Essays<", ">Deepdives<", ">Projects<", ">Now<"} {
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
		{"all full page", "/blog", `/blog"`, "All posts", []string{`/blog?type=essay"`, `/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, false},
		{"essay full page", "/blog?type=essay", `/blog?type=essay"`, "Essays", []string{`/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, false},
		{"deepdive full page", "/blog?type=deepdive", `/blog?type=deepdive"`, "Deepdives", []string{`/blog?type=essay"`, `/blog?type=project"`, `/blog?type=now"`}, false},
		{"all htmx", "/blog", `/blog"`, "All posts", []string{`/blog?type=essay"`, `/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, true},
		{"essay htmx", "/blog?type=essay", `/blog?type=essay"`, "Essays", []string{`/blog?type=deepdive"`, `/blog?type=project"`, `/blog?type=now"`}, true},
		{"deepdive htmx", "/blog?type=deepdive", `/blog?type=deepdive"`, "Deepdives", []string{`/blog?type=essay"`, `/blog?type=project"`, `/blog?type=now"`}, true},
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
			// One atomic swap for the filters and list, not a targeted swap
			// plus an OOB side-swap for the chips. The status region is the
			// one deliberate out-of-band update (it must stay outside the
			// swapped subtree).
			filters := body[filtersIdx:]
			if end := strings.Index(filters, "</div>"); end != -1 {
				filters = filters[:end]
			}
			if strings.Contains(filters, "hx-swap-oob") {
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
