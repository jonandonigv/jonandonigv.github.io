package site

import (
	"strings"
	"testing"
)

// Custom 404: every unknown path must render the styled notfound page
// (full layout + editorial hero + link grid), not Go's plain-text 404.
func TestCustomNotFoundPage(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("unknown path renders styled 404 page", func(t *testing.T) {
		rec := do(t, h, "GET", "/definitely-not-a-page", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /definitely-not-a-page = %d, want 404", rec.Code)
		}
		body := rec.Body.String()
		if body == "404 page not found\n" {
			t.Fatal("unknown path returned plain Go 404; want styled notfound template")
		}
		for _, want := range []string{
			"<!DOCTYPE html>",
			`class="brand"`,
			"Not found",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("custom 404 missing %q", want)
			}
		}
	})

	t.Run("404 has editorial hero with eyebrow, display title and lede", func(t *testing.T) {
		rec := do(t, h, "GET", "/no-such-page", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /no-such-page = %d, want 404", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`class="page-hero"`,
			`class="eyebrow"`,
			`<h1 class="display">`,
			`class="lede"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("404 page missing editorial hook %q", want)
			}
		}
	})

	t.Run("404 offers links to home, blog, projects, now and contact", func(t *testing.T) {
		rec := do(t, h, "GET", "/no-such-page", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /no-such-page = %d, want 404", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`href="/"`,
			`href="/blog"`,
			`href="/projects"`,
			`href="/now"`,
			`href="/contact"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("404 page missing link %q", want)
			}
		}
	})

	t.Run("404 carries robots noindex", func(t *testing.T) {
		rec := do(t, h, "GET", "/no-such-page", nil)
		if rec.Code != 404 {
			t.Fatalf("GET /no-such-page = %d, want 404", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `<meta name="robots" content="noindex"`) {
			t.Error("404 page missing robots noindex meta")
		}
	})

	t.Run("normal pages are indexable", func(t *testing.T) {
		for _, target := range []string{"/", "/blog", "/projects"} {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", target, rec.Code)
			}
			if body := rec.Body.String(); strings.Contains(body, "noindex") {
				t.Errorf("GET %s must not contain noindex", target)
			}
		}
	})

	t.Run("unknown slug 404s also carry noindex and hero", func(t *testing.T) {
		for _, target := range []string{"/blog/deepdive/missing", "/blog/series/missing"} {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 404 {
				t.Fatalf("GET %s = %d, want 404", target, rec.Code)
			}
			body := rec.Body.String()
			for _, want := range []string{`class="page-hero"`, `<meta name="robots" content="noindex"`} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s missing %q", target, want)
				}
			}
		}
	})
}
