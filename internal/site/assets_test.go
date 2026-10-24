package site

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHashAssets(t *testing.T) {
	static := fstest.MapFS{
		"css/custom.css":     {Data: []byte("custom")},
		"css/pico.min.css":   {Data: []byte("pico")},
		"js/htmx.min.js":     {Data: []byte("htmx")},
		"images/favicon.svg": {Data: []byte("favicon")},
		"images/snippet.css": {Data: []byte("outside the css dir")},
		"index.html":         {Data: []byte("not an asset")},
	}

	got, err := HashAssets(static)
	if err != nil {
		t.Fatalf("HashAssets() error = %v", err)
	}

	// Fixed expected digests: an oracle independent of the implementation.
	want := map[string]string{
		"css/custom.css":   "6cdfd271",
		"css/pico.min.css": "9ea2483b",
		"js/htmx.min.js":   "dc476210",
	}
	if len(got) != len(want) {
		t.Fatalf("HashAssets() returned %d versions, want %d: %v", len(got), len(want), got)
	}
	for path, wantVersion := range want {
		if got[path] != wantVersion {
			t.Errorf("HashAssets()[%q] = %q, want %q", path, got[path], wantVersion)
		}
		if len(got[path]) != assetVersionLength {
			t.Errorf("HashAssets()[%q] = %q, want %d hex characters", path, got[path], assetVersionLength)
		}
	}
	for _, notHashed := range []string{"images/favicon.svg", "images/snippet.css", "index.html"} {
		if _, ok := got[notHashed]; ok {
			t.Errorf("HashAssets() hashed %q; only CSS and JS under css/ and js/ are versioned", notHashed)
		}
	}
}

func TestHashAssetsChangesWithContent(t *testing.T) {
	before, err := HashAssets(fstest.MapFS{
		"css/custom.css": {Data: []byte("body { color: red }")},
	})
	if err != nil {
		t.Fatalf("HashAssets(before) error = %v", err)
	}
	after, err := HashAssets(fstest.MapFS{
		"css/custom.css": {Data: []byte("body { color: blue }")},
	})
	if err != nil {
		t.Fatalf("HashAssets(after) error = %v", err)
	}
	if before["css/custom.css"] == after["css/custom.css"] {
		t.Error("editing a CSS file did not change its version hash")
	}
	if assetURL("css/custom.css", before) == assetURL("css/custom.css", after) {
		t.Error("editing a CSS file did not change its emitted URL")
	}
}

// Every stylesheet and script in the base layout must carry the startup hash,
// so a content change invalidates the URL without a manual version bump.
func TestVersionedAssetURLs(t *testing.T) {
	versions := map[string]string{
		"css/pico.min.css": "11111111",
		"css/custom.css":   "22222222",
		"js/htmx.min.js":   "33333333",
	}
	h := testServerWithConfig(t, defaultBlogFiles(), defaultProjects(), RenderConfig{Assets: versions})

	rec := do(t, h, "GET", "/", nil)
	if rec.Code != 200 {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<link rel="stylesheet" href="/static/css/pico.min.css?v=11111111">`,
		`<link rel="stylesheet" href="/static/css/custom.css?v=22222222">`,
		`<script src="/static/js/htmx.min.js?v=33333333" defer>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing versioned asset %q", want)
		}
	}
	if strings.Contains(body, `?v=10"`) {
		t.Error("page still carries the manual ?v=10 cache buster")
	}
}

func TestStaticCacheControl(t *testing.T) {
	h := testServerWithConfig(t, defaultBlogFiles(), defaultProjects(), RenderConfig{
		Assets: map[string]string{"css/custom.css": "abc12345"},
	})

	cases := []struct {
		name   string
		target string
		want   string
	}{
		{"matching version is immutable", "/static/css/custom.css?v=abc12345", "public, max-age=31536000, immutable"},
		{"stale version gets a short cache", "/static/css/custom.css?v=deadbeef", "public, max-age=300"},
		{"missing version gets a short cache", "/static/css/custom.css", "public, max-age=300"},
		{"unversioned scripts get a short cache", "/static/js/htmx.min.js", "public, max-age=300"},
		{"images keep a short cache", "/static/images/favicon.svg", "public, max-age=300"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", tc.target, rec.Code)
			}
			if got := rec.Header().Get("Cache-Control"); got != tc.want {
				t.Errorf("GET %s Cache-Control = %q, want %q", tc.target, got, tc.want)
			}
		})
	}
}

func TestStaticUnknownFileKeepsFileServer404(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	rec := do(t, h, "GET", "/static/css/missing.css", nil)
	if rec.Code != 404 {
		t.Fatalf("GET /static/css/missing.css = %d, want 404", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "" {
		t.Errorf("missing static file Cache-Control = %q, want none so the miss is not cached", got)
	}
}

// In dev, /static/ serves os.DirFS, so an edited stylesheet or a new image is
// visible on the next request without restarting the server.
func TestDevStaticServesFileEditsPerRequest(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "css", "custom.css")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("body{color:red}"), 0o644); err != nil {
		t.Fatal(err)
	}

	h := staticHandler(os.DirFS(dir), nil)
	get := func() string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/static/css/custom.css", nil))
		if rec.Code != 200 {
			t.Fatalf("GET /static/css/custom.css = %d, want 200", rec.Code)
		}
		return rec.Body.String()
	}

	if got := get(); got != "body{color:red}" {
		t.Fatalf("first response = %q, want the original file", got)
	}
	if err := os.WriteFile(file, []byte("body{color:blue}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := get(); got != "body{color:blue}" {
		t.Errorf("response after edit = %q, want the edited file read per request", got)
	}
}
