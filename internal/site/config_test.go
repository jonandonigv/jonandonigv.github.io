package site

import (
	"strings"
	"testing"
)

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
