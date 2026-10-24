package site

import (
	"strings"
	"testing"
)

// A configured SITE_URL is validated at startup: an empty value means "unset",
// and anything else must be a bare absolute base.
func TestValidateSiteURL(t *testing.T) {
	for _, valid := range []string{
		"",
		"https://example.com",
		"https://portfolio.dev",
		"http://localhost:8080",
		"https://sub.example.com:8443",
	} {
		t.Run("valid "+valid, func(t *testing.T) {
			if err := ValidateSiteURL(valid); err != nil {
				t.Errorf("ValidateSiteURL(%q) error = %v, want nil", valid, err)
			}
		})
	}

	cases := []struct {
		name string
		url  string
		want string
	}{
		{"relative", "example.com", "absolute"},
		{"no host", "https://", "host"},
		{"trailing slash", "https://example.com/", "trailing slash"},
		{"path", "https://example.com/blog", "path"},
		{"query", "https://example.com?ref=x", "query"},
		{"bare query", "https://example.com?", "query"},
		{"fragment", "https://example.com#top", "fragment"},
		{"bare fragment", "https://example.com#", "fragment"},
		{"unsupported scheme", "ftp://example.com", "scheme"},
		{"credentials", "https://user:pass@example.com", "credentials"},
	}
	for _, tc := range cases {
		t.Run("invalid "+tc.name, func(t *testing.T) {
			err := ValidateSiteURL(tc.url)
			if err == nil {
				t.Fatalf("ValidateSiteURL(%q) error = nil, want error", tc.url)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ValidateSiteURL(%q) error = %q, want it to mention %q", tc.url, err, tc.want)
			}
			if !strings.Contains(err.Error(), "SITE_URL") {
				t.Errorf("ValidateSiteURL(%q) error = %q, want it to name SITE_URL", tc.url, err)
			}
		})
	}
}

// The canonical base is deployment configuration, not request state: a
// configured site URL must drive every absolute URL the site emits, and no
// environment variable may be involved.
func TestCanonicalBaseFromInjectedConfig(t *testing.T) {
	const siteURL = "https://portfolio.example"
	h := testServerWithConfig(t, defaultBlogFiles(), defaultProjects(), RenderConfig{
		SiteURL: siteURL,
	})

	t.Run("page canonical and og:url use the injected base", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=deepdive", nil)
		if rec.Code != 200 {
			t.Fatalf("GET /blog?type=deepdive = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`<link rel="canonical" href="https://portfolio.example/blog?type=deepdive"`,
			`<meta property="og:url" content="https://portfolio.example/blog?type=deepdive"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("page missing %q", want)
			}
		}
	})

	t.Run("sitemap, feed and robots use the injected base", func(t *testing.T) {
		for target, want := range map[string]string{
			"/sitemap.xml": "https://portfolio.example/blog/deepdive/http",
			"/feed.xml":    "https://portfolio.example/blog/deepdive/http",
			"/robots.txt":  "Sitemap: https://portfolio.example/sitemap.xml",
		} {
			rec := do(t, h, "GET", target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", target, rec.Code)
			}
			if body := rec.Body.String(); !strings.Contains(body, want) {
				t.Errorf("GET %s missing %q", target, want)
			}
		}
	})
}

// Without a configured base every absolute URL derives from the request, so a
// preview deployment is self-canonical.
func TestCanonicalBaseFallsBackToRequest(t *testing.T) {
	h := testServerWithConfig(t, defaultBlogFiles(), defaultProjects(), RenderConfig{})

	rec := do(t, h, "GET", "/blog?type=deepdive", map[string]string{
		"X-Forwarded-Proto": "https",
	})
	if rec.Code != 200 {
		t.Fatalf("GET /blog?type=deepdive = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog?type=deepdive"`,
		`<meta property="og:url" content="https://example.com/blog?type=deepdive"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing request-derived %q", want)
		}
	}
}

// Preview deployments must stay out of search indexes on every response,
// including static assets, feeds and the styled 404.
func TestPreviewNoIndexHeader(t *testing.T) {
	preview := testServerWithConfig(t, defaultBlogFiles(), defaultProjects(), RenderConfig{Preview: true})
	for _, target := range []string{
		"/", "/blog", "/static/css/custom.css", "/feed.xml", "/sitemap.xml",
		"/robots.txt", "/healthz", "/definitely-not-a-page",
	} {
		t.Run("preview "+target, func(t *testing.T) {
			rec := do(t, preview, "GET", target, nil)
			if got := rec.Header().Get("X-Robots-Tag"); got != "noindex" {
				t.Errorf("GET %s X-Robots-Tag = %q, want %q", target, got, "noindex")
			}
		})
	}

	t.Run("production has no preview header", func(t *testing.T) {
		prod := testServer(t, defaultBlogFiles(), defaultProjects())
		for _, target := range []string{"/", "/static/css/custom.css", "/feed.xml", "/definitely-not-a-page"} {
			rec := do(t, prod, "GET", target, nil)
			if got := rec.Header().Get("X-Robots-Tag"); got != "" {
				t.Errorf("GET %s X-Robots-Tag = %q, want none", target, got)
			}
		}
	})
}
