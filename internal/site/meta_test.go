package site

import (
	"strings"
	"testing"
)

// TestBaseMetaTags verifies the <head> in base.html carries the description
// meta tag plus Open Graph / Twitter Card tags on every full page.
func TestBaseMetaTags(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("every full page carries meta and OG tags", func(t *testing.T) {
		targets := []string{"/", "/projects", "/blog", "/blog?type=deepdive",
			"/blog/deepdive/http", "/blog/series/build", "/now", "/contact",
			"/blog/deepdive/missing"}
		for _, target := range targets {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 200 && rec.Code != 404 {
				t.Fatalf("GET %s = %d, want 200 or 404", target, rec.Code)
			}
			body := rec.Body.String()
			for _, want := range []string{
				`<meta name="description" content="`,
				`<meta property="og:site_name" content="Jon Andoni"`,
				`<meta property="og:type" content="`,
				`<meta property="og:title" content="`,
				`<meta property="og:description" content="`,
				`<meta name="twitter:card" content="summary"`,
				`<meta name="twitter:title" content="`,
				`<meta name="twitter:description" content="`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s missing %q", target, want)
				}
			}
			if strings.Contains(body, "<no value>") {
				t.Errorf("GET %s renders <no value>; meta fallback is broken", target)
			}
		}
	})

	t.Run("post page uses article type and post summary", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/http", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog/deepdive/http = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `<meta property="og:type" content="article"`) {
			t.Error("post page og:type is not article")
		}
		for _, want := range []string{
			`<meta name="description" content="summary of HTTP Deepdive"`,
			`<meta property="og:title" content="HTTP Deepdive`,
			`<meta property="og:description" content="summary of HTTP Deepdive"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("post page missing %q", want)
			}
		}
	})

	t.Run("now page uses article type and now summary", func(t *testing.T) {
		rec := do(t, h, "GET", "/now", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /now = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `<meta property="og:type" content="article"`) {
			t.Error("now page og:type is not article")
		}
		if !strings.Contains(body, `<meta name="description" content="summary of March Now"`) {
			t.Error("now page description is not the now post summary")
		}
	})

	t.Run("list pages use website type", func(t *testing.T) {
		for _, target := range []string{"/", "/blog", "/projects"} {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", target, rec.Code)
			}
			if body := rec.Body.String(); !strings.Contains(body, `<meta property="og:type" content="website"`) {
				t.Errorf("GET %s og:type is not website", target)
			}
		}
	})

	t.Run("htmx fragment carries no head meta", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", map[string]string{"HX-Request": "true"})
		if rec.Code != 200 {
			t.Fatalf("hx GET /blog = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); strings.Contains(body, `property="og:title"`) {
			t.Error("htmx fragment must not contain OG tags; want fragment only")
		}
	})

	t.Run("page rendered without description falls back to default", func(t *testing.T) {
		var buf strings.Builder
		r := testRenderer(t)
		if err := r.Render(&buf, "blog_list.html", BlogListPage{Page: Page{Title: "Test"}}); err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		body := buf.String()
		if !strings.Contains(body, `<meta name="description" content="`) {
			t.Error("render without Description missing meta description fallback")
		}
		if strings.Contains(body, "<no value>") {
			t.Error("render without Description leaks <no value>")
		}
		if !strings.Contains(body, `<meta property="og:type" content="website"`) {
			t.Error("render without OGType must default to website")
		}
	})
}
