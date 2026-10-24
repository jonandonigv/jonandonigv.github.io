package site

import (
	"strings"
	"testing"
)

// SEO and crawler surface: robots.txt, sitemap.xml, RSS feed, favicon and
// canonical/og:url head tags. Absolute URLs are derived from the request
// (scheme + host, honoring X-Forwarded-Proto) so Vercel previews work with
// no extra env vars.

func TestRobotsTxt(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/robots.txt", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /robots.txt = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("robots.txt Content-Type = %q, want text/plain", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{"User-agent:", "Allow: /", "Sitemap: http://example.com/sitemap.xml"} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
}

func TestSitemapXml(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/sitemap.xml", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /sitemap.xml = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "xml") {
		t.Errorf("sitemap Content-Type = %q, want xml", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<loc>http://example.com/</loc>`,
		`<loc>http://example.com/projects</loc>`,
		`<loc>http://example.com/blog</loc>`,
		`<loc>http://example.com/now</loc>`,
		`<loc>http://example.com/contact</loc>`,
		`<loc>http://example.com/blog/deepdive/http</loc>`,
		`<loc>http://example.com/blog/essay/argument</loc>`,
		`<loc>http://example.com/blog/series/build</loc>`,
		`2026-01-05`, // lastmod of the deepdive post
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sitemap missing %q", want)
		}
	}
}

func TestFeedXml(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/feed.xml", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /feed.xml = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "rss") && !strings.Contains(ct, "xml") {
		t.Errorf("feed Content-Type = %q, want rss/xml", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<rss version="2.0"`,
		`<link>http://example.com/blog/deepdive/http</link>`,
		`<link>http://example.com/blog/essay/argument</link>`,
		`HTTP Deepdive`,
		`summary of HTTP Deepdive`,
		`An Essay`,
		`summary of An Essay`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("feed missing %q", want)
		}
	}

	rec = do(t, h, "GET", "/", nil)
	if body := rec.Body.String(); !strings.Contains(body, `<link rel="alternate" type="application/rss+xml"`) {
		t.Error("home head missing RSS autodiscovery link")
	}
}

func TestFavicon(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/favicon.ico", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /favicon.ico = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "icon") && !strings.Contains(ct, "svg") {
		t.Errorf("favicon Content-Type = %q, want icon/svg", ct)
	}

	rec = do(t, h, "GET", "/", nil)
	if body := rec.Body.String(); !strings.Contains(body, `rel="icon"`) {
		t.Error("home page head missing favicon link (rel=\"icon\")")
	}
}

func TestCanonicalAndOGURL(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("full pages carry absolute canonical and og:url", func(t *testing.T) {
		for target, wantURL := range map[string]string{
			"/":                      "http://example.com/",
			"/blog/deepdive/http":    "http://example.com/blog/deepdive/http",
			"/blog?type=deepdive":    "http://example.com/blog?type=deepdive",
			"/blog/series/build":     "http://example.com/blog/series/build",
			"/now":                   "http://example.com/now",
			"/blog/deepdive/missing": "http://example.com/blog/deepdive/missing",
		} {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 200 && rec.Code != 404 {
				t.Fatalf("GET %s = %d, want 200 or 404", target, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, `<link rel="canonical" href="`+wantURL+`"`) {
				t.Errorf("GET %s missing canonical %q", target, wantURL)
			}
			if !strings.Contains(body, `<meta property="og:url" content="`+wantURL+`"`) {
				t.Errorf("GET %s missing og:url %q", target, wantURL)
			}
		}
	})

	t.Run("https is honored via X-Forwarded-Proto", func(t *testing.T) {
		rec := do(t, h, "GET", "/", map[string]string{"X-Forwarded-Proto": "https"})
		if rec.Code != 200 {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `<link rel="canonical" href="https://example.com/"`) {
			t.Error("canonical does not honor X-Forwarded-Proto: https")
		}
	})

	t.Run("htmx fragment carries no canonical", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", map[string]string{"HX-Request": "true"})
		if rec.Code != 200 {
			t.Fatalf("hx GET /blog = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); strings.Contains(body, "canonical") {
			t.Error("htmx fragment must not contain canonical; want fragment only")
		}
	})
}
