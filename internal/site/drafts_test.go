package site

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

// draftFixtures mixes published posts with one draft of each surface that
// draft preview has to cover: a card, a home column and a series part.
func draftFixtures() map[string]string {
	return map[string]string{
		"deepdives/2026-01-05-http.md":     post("HTTP Deepdive", "2026-01-05", "deepdive", ""),
		"deepdives/2026-04-01-hidden.md":   post("Hidden Deepdive", "2026-04-01", "deepdive", "draft: true\n"),
		"essays/2026-03-01-draft-essay.md": post("Draft Essay", "2026-03-01", "essay", "draft: true\n"),
		"projects/2026-05-01-p1.md":        post("Hidden Part", "2026-05-01", "project", "series: hidden-series\nseriesPart: 1\ndraft: true\n"),
	}
}

// A production-style load must behave as if drafts do not exist.
func TestDraftsExcludedByDefault(t *testing.T) {
	h := testServer(t, draftFixtures(), defaultProjects())

	t.Run("draft post URL is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/hidden", nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /blog/deepdive/hidden = %d, want 404", rec.Code)
		}
	})

	t.Run("draft-only series is 404", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/series/hidden-series", nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /blog/series/hidden-series = %d, want 404", rec.Code)
		}
	})

	t.Run("blog list omits drafts", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /blog = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"Hidden Deepdive", "Draft Essay", "Hidden Part", "badge-draft"} {
			if strings.Contains(body, want) {
				t.Errorf("blog list contains %q with drafts disabled", want)
			}
		}
	})

	t.Run("home omits drafts", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"Hidden Deepdive", "Draft Essay"} {
			if strings.Contains(body, want) {
				t.Errorf("home contains %q with drafts disabled", want)
			}
		}
	})

	t.Run("feed and sitemap omit drafts", func(t *testing.T) {
		assertCrawlerSurfacesOmitDrafts(t, h)
	})
}

// With drafts enabled, drafts reach every reader-facing surface but stay out
// of the crawler surfaces.
func TestDraftsIncludedForPreview(t *testing.T) {
	h := testServerWithLoad(t, draftFixtures(), defaultProjects(), RenderConfig{},
		content.LoadOptions{IncludeDrafts: true})

	t.Run("blog list badges drafts", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /blog = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Hidden Deepdive") {
			t.Error("blog list missing draft post")
		}
		if !strings.Contains(body, `class="badge badge-draft"`) || !strings.Contains(body, ">Draft<") {
			t.Error("draft card missing Draft badge")
		}
	})

	t.Run("home columns include drafts", func(t *testing.T) {
		rec := do(t, h, "GET", "/", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(column(t, body, "home-col-recent"), "Hidden Deepdive") {
			t.Error("home recent column missing the draft deepdive")
		}
		if !strings.Contains(column(t, body, "home-col-essays"), "Draft Essay") {
			t.Error("home essays column missing the draft essay")
		}
	})

	t.Run("series index includes draft parts", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/series/hidden-series", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /blog/series/hidden-series = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Hidden Part") {
			t.Error("series index missing draft part")
		}
	})

	t.Run("draft post serves a banner and noindex", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/hidden", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /blog/deepdive/hidden = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="draft-banner"`) {
			t.Error("draft post missing banner")
		}
		if !strings.Contains(body, `<meta name="robots" content="noindex">`) {
			t.Error("draft post missing noindex meta tag")
		}
	})

	t.Run("published post keeps a banner-free indexable page", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog/deepdive/http", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /blog/deepdive/http = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "draft-banner") {
			t.Error("published post rendered the draft banner")
		}
		if strings.Contains(body, `<meta name="robots" content="noindex">`) {
			t.Error("published post is noindex")
		}
	})

	t.Run("feed and sitemap still omit drafts", func(t *testing.T) {
		assertCrawlerSurfacesOmitDrafts(t, h)
	})
}

// assertCrawlerSurfacesOmitDrafts is shared by the production and preview
// modes: drafts never reach RSS or the sitemap in either.
func assertCrawlerSurfacesOmitDrafts(t *testing.T, h http.Handler) {
	t.Helper()
	for _, target := range []string{"/feed.xml", "/sitemap.xml"} {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		body := rec.Body.String()
		for _, leak := range []string{"Hidden Deepdive", "Draft Essay", "Hidden Part", "hidden", "draft-essay"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s contains draft reference %q", target, leak)
			}
		}
	}
}

// /now is a published surface: a draft NOW never replaces the latest published
// snapshot, though it stays reachable in the blog list and at its direct URL.
func TestDraftNowDoesNotReplaceNowPage(t *testing.T) {
	files := map[string]string{
		"now/2026-01-01-january.md":  post("January Now", "2026-01-01", "now", ""),
		"now/2026-02-01-february.md": post("February Draft Now", "2026-02-01", "now", "draft: true\n"),
	}
	h := testServerWithLoad(t, files, nil, RenderConfig{}, content.LoadOptions{IncludeDrafts: true})

	rec := do(t, h, "GET", "/now", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /now = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "January Now") {
		t.Error("/now missing the newest published NOW post")
	}
	if strings.Contains(body, "February Draft Now") {
		t.Error("/now replaced published content with a draft")
	}

	rec = do(t, h, "GET", "/blog/now/february", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /blog/now/february = %d, want 200", rec.Code)
	}
	body = rec.Body.String()
	if !strings.Contains(body, `class="draft-banner"`) || !strings.Contains(body, `<meta name="robots" content="noindex">`) {
		t.Error("draft NOW direct URL missing banner or noindex")
	}
}
