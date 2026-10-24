package portfolio

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
	"github.com/jonandonigv/portfolio-site/internal/site"
)

// TestEmbeddedContentServesWithoutDiskContent is the production content gate:
// the same filesystems the compiled binary uses (Content, Templates, Public)
// must load the corpus, parse every template and serve every route without
// reading the repository's working tree.
func TestEmbeddedContentServesWithoutDiskContent(t *testing.T) {
	idx, err := content.Load(Content(), content.LoadOptions{})
	if err != nil {
		t.Fatalf("content.Load(embedded) error = %v", err)
	}
	if len(idx.All()) == 0 {
		t.Fatal("embedded content contains no posts")
	}

	projects, err := content.LoadProjects(Content())
	if err != nil {
		t.Fatalf("content.LoadProjects(embedded) error = %v", err)
	}
	if len(projects) == 0 {
		t.Fatal("embedded projects.yaml contains no projects")
	}

	versions, err := site.HashAssets(Public())
	if err != nil {
		t.Fatalf("site.HashAssets(embedded static) error = %v", err)
	}
	renderer, err := site.NewRenderer(Templates(), false, versions)
	if err != nil {
		t.Fatalf("site.NewRenderer(embedded templates) error = %v", err)
	}

	handler := site.New(idx, projects, renderer, Public(), site.RenderConfig{Assets: versions}).Routes()
	targets := []string{
		"/",
		"/projects",
		"/blog",
		"/blog?type=essay",
		"/now",
		"/contact",
		"/feed.xml",
		"/sitemap.xml",
		"/robots.txt",
		"/healthz",
	}
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
			if rec.Code != 200 {
				t.Errorf("GET %s = %d, want 200", target, rec.Code)
			}
		})
	}

	for _, p := range idx.All() {
		t.Run(p.URL(), func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", p.URL(), nil))
			if rec.Code != 200 {
				t.Errorf("GET %s = %d, want 200", p.URL(), rec.Code)
			}
		})
	}

	t.Run("assets are versioned from the embedded filesystem", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		body := rec.Body.String()
		want := "/static/css/custom.css?v=" + versions["css/custom.css"]
		if !strings.Contains(body, want) {
			t.Errorf("home page missing versioned stylesheet %q", want)
		}
	})
}
