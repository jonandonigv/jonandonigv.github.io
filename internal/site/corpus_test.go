package site

import (
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

// TestRealCorpusLoadsAndRenders is the local corpus gate: the repository's
// actual blogs/ and projects.yaml must load, every template set must parse,
// and every real route must render. It runs against disk, mirroring DEV=true.
func TestRealCorpusLoadsAndRenders(t *testing.T) {
	root := os.DirFS("../..")
	idx, err := content.Load(root, content.LoadOptions{})
	if err != nil {
		t.Fatalf("content.Load(real corpus) error = %v", err)
	}
	projects, err := content.LoadProjects(root)
	if err != nil {
		t.Fatalf("content.LoadProjects(real corpus) error = %v", err)
	}
	projects, err = content.LinkProjects(idx, projects)
	if err != nil {
		t.Fatalf("content.LinkProjects(real corpus) error = %v", err)
	}

	renderer, err := NewRenderer(os.DirFS("../../templates"), false, nil)
	if err != nil {
		t.Fatalf("NewRenderer(real templates) error = %v", err)
	}

	handler := New(idx, projects, renderer, os.DirFS("../../public"), RenderConfig{}).Routes()
	targets := []string{"/", "/projects", "/blog", "/blog?type=essay", "/now", "/contact", "/feed.xml", "/sitemap.xml", "/robots.txt", "/healthz"}
	for _, target := range targets {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != 200 {
			t.Errorf("GET %s = %d, want 200", target, rec.Code)
		}
	}
	for _, p := range idx.All() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", p.URL(), nil))
		if rec.Code != 200 {
			t.Errorf("GET %s = %d, want 200", p.URL(), rec.Code)
		}
	}
}
