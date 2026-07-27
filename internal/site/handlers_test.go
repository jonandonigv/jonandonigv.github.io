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

	s := New(idx, projects, r, os.DirFS("../../public"))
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
