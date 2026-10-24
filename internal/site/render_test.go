package site

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

func testRenderer(t *testing.T) *Renderer {
	t.Helper()
	r, err := NewRenderer(os.DirFS("../../templates"), false, nil)
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	return r
}

func TestRenderFullPage(t *testing.T) {
	r := testRenderer(t)

	var buf bytes.Buffer
	data := BlogListPage{
		Page:  Page{Title: "Test"},
		Posts: []content.Post{},
	}
	if err := r.Render(&buf, "blog_list.html", data); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("full page render missing doctype (base layout not applied)")
	}
	if !strings.Contains(out, "<title>Test") {
		t.Error("full page render missing title")
	}
}

func TestRenderPartial(t *testing.T) {
	r := testRenderer(t)

	posts := []content.Post{{
		Title: "A Post",
		Date:  time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC),
		Type:  content.TypeDeepDive,
		Slug:  "a-post",
	}}
	var buf bytes.Buffer
	if err := r.RenderPartial(&buf, "post_list.html", BlogListPage{Posts: posts}); err != nil {
		t.Fatalf("RenderPartial() error = %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("partial render contains doctype; want fragment only")
	}
	if !strings.Contains(out, "A Post") {
		t.Error("partial render missing post title")
	}
	if !strings.Contains(out, `/blog/deepdive/a-post`) {
		t.Error("partial render missing post URL")
	}
}

func TestRenderUnknownTemplate(t *testing.T) {
	r := testRenderer(t)
	var buf bytes.Buffer
	if err := r.Render(&buf, "nope.html", nil); err == nil {
		t.Fatal("Render() error = nil, want error for unknown template")
	}
}

// In dev mode templates are re-parsed per request, so an edit is visible on
// the next refresh without restarting the server. Content is the opposite: the
// index is built once at startup.
func TestDevRendererReparsesPerRequest(t *testing.T) {
	fsys := fstest.MapFS{
		"layouts/base.html":    &fstest.MapFile{Data: []byte(`{{ template "content" . }}`)},
		"pages/home.html":      &fstest.MapFile{Data: []byte(`{{ define "content" }}v1{{ end }}`)},
		"partials/unused.html": &fstest.MapFile{Data: []byte(`{{ define "unused" }}{{ end }}`)},
	}
	r, err := NewRenderer(fsys, true, nil)
	if err != nil {
		t.Fatalf("NewRenderer(dev) error = %v", err)
	}

	render := func() string {
		t.Helper()
		var buf bytes.Buffer
		if err := r.Render(&buf, "home.html", nil); err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return buf.String()
	}

	if got := render(); !strings.Contains(got, "v1") {
		t.Fatalf("first render = %q, want v1", got)
	}
	fsys["pages/home.html"] = &fstest.MapFile{Data: []byte(`{{ define "content" }}v2{{ end }}`)}
	if got := render(); !strings.Contains(got, "v2") {
		t.Errorf("render after template edit = %q, want v2 from a per-request parse", got)
	}
}
