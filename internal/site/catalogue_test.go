package site

import (
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

// realCorpus loads the repository's actual content and catalogue. Every gate
// below runs against what ships, not a fixture.
func realCorpus(t *testing.T, opts content.LoadOptions) (*content.Index, []content.Project) {
	t.Helper()
	root := os.DirFS("../..")
	idx, err := content.Load(root, opts)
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
	return idx, projects
}

func realHandler(t *testing.T, idx *content.Index, projects []content.Project) http.Handler {
	t.Helper()
	renderer, err := NewRenderer(os.DirFS("../../templates"), false, nil)
	if err != nil {
		t.Fatalf("NewRenderer(real templates) error = %v", err)
	}
	return New(idx, projects, renderer, os.DirFS("../../public"), RenderConfig{}).Routes()
}

func TestRealCatalogueHasNoMockContent(t *testing.T) {
	idx, projects := realCorpus(t, content.LoadOptions{})

	if _, ok := idx.Find(content.TypeDeepDive, "mock-fourth-post"); ok {
		t.Error("the mock deepdive is still in the corpus")
	}
	for _, p := range idx.All() {
		if strings.Contains(strings.ToLower(p.Title), "mock") {
			t.Errorf("post %s still has a mock title: %q", p.URL(), p.Title)
		}
		if strings.Contains(string(p.Body), "example.com") {
			t.Errorf("post %s still contains an example.com link", p.URL())
		}
	}

	bySlug := make(map[string]content.Project, len(projects))
	featured := 0
	for _, p := range projects {
		bySlug[p.Slug] = p
		if p.Featured {
			featured++
		}
		if strings.Contains(p.Repo+p.Demo+p.Image+p.Description, "example.com") {
			t.Errorf("project %q still contains an example.com link", p.Title)
		}
	}
	for _, slug := range []string{"portfolio-site", "mockpulse", "mockforge"} {
		if _, ok := bySlug[slug]; ok {
			t.Errorf("mock project %q is still in projects.yaml", slug)
		}
	}

	for _, slug := range []string{"distribkv", "redproxy"} {
		p, ok := bySlug[slug]
		if !ok {
			t.Errorf("real project %q is missing from projects.yaml", slug)
			continue
		}
		if p.Title == "" || p.Description == "" || len(p.Stack) == 0 {
			t.Errorf("project %q is missing title, description or stack", slug)
		}
		if !strings.HasPrefix(p.Repo, "https://github.com/jonandonigv/") {
			t.Errorf("project %q has no public repository link: %q", slug, p.Repo)
		}
	}
	if featured < 2 {
		t.Errorf("featured real projects = %d, want at least 2 for the home column", featured)
	}

	// The site-build series is archive content: no project reference and no
	// catalogue entry, but its parts and URLs stay intact.
	parts, ok := idx.Series("building-this-site")
	if !ok {
		t.Fatal("the building-this-site series is missing")
	}
	for _, p := range parts {
		if p.Project != "" {
			t.Errorf("archived series part %s declares project %q", p.URL(), p.Project)
		}
	}
	if _, ok := content.FindProject(projects, "building-this-site"); ok {
		t.Error("the archived series has a catalogue entry")
	}
}

func TestRealCatalogueRendersOnlyRealProjects(t *testing.T) {
	idx, projects := realCorpus(t, content.LoadOptions{})
	h := realHandler(t, idx, projects)

	for _, target := range []string{"/", "/projects"} {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != 200 {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{"DistribKV", "RedProxy"} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing real project %q", target, want)
			}
		}
		for _, banned := range []string{"MockPulse", "MockForge", "Portfolio Site"} {
			if strings.Contains(body, banned) {
				t.Errorf("GET %s still renders mock project %q", target, banned)
			}
		}
	}

	rec := do(t, h, "GET", "/", nil)
	if got := strings.Count(rec.Body.String(), `class="project-card"`); got < 2 {
		t.Errorf("home featured card count = %d, want at least 2", got)
	}
}

// assetRefRE matches the local static references a post body can carry: links
// and images. Query strings and fragments are not part of the file path.
var assetRefRE = regexp.MustCompile(`(?:href|src)="(/static/[^"?#]+)`)

func TestRealCorpusAssetReferencesExist(t *testing.T) {
	idx, _ := realCorpus(t, content.LoadOptions{IncludeDrafts: true})
	static := os.DirFS("../../public")

	for _, p := range idx.All() {
		for _, match := range assetRefRE.FindAllStringSubmatch(string(p.Body), -1) {
			rel := strings.TrimPrefix(match[1], "/static/")
			if _, err := fs.Stat(static, rel); err != nil {
				t.Errorf("%s references missing asset %s: %v", p.URL(), match[1], err)
			}
		}
	}
}

var hrefRE = regexp.MustCompile(`href="([^"]*)"`)

// TestRealCorpusInternalLinksResolve renders every content-bearing route and
// checks each same-site href against the index, the series map and the known
// static routes. External links stay out of scope.
func TestRealCorpusInternalLinksResolve(t *testing.T) {
	idx, projects := realCorpus(t, content.LoadOptions{})
	h := realHandler(t, idx, projects)

	targets := []string{"/", "/projects", "/blog", "/blog?type=essay", "/now", "/contact", "/definitely-not-a-page"}
	for _, p := range idx.All() {
		targets = append(targets, p.URL())
	}
	for _, name := range idx.SeriesNames() {
		targets = append(targets, "/blog/series/"+name)
	}

	for _, target := range targets {
		rec := do(t, h, "GET", target, nil)
		if rec.Code != 200 && rec.Code != 404 {
			t.Fatalf("GET %s = %d, want 200 or 404", target, rec.Code)
		}
		for _, match := range hrefRE.FindAllStringSubmatch(rec.Body.String(), -1) {
			href := match[1]
			if strings.HasPrefix(href, "#") {
				continue
			}
			u, err := url.Parse(href)
			if err != nil {
				t.Errorf("%s has an unparsable href %q: %v", target, href, err)
				continue
			}
			if u.IsAbs() || u.Host != "" {
				continue
			}
			if !isKnownInternalPath(idx, projects, u) {
				t.Errorf("%s contains unresolved internal link %q", target, href)
			}
		}
	}
}

func isKnownInternalPath(idx *content.Index, projects []content.Project, u *url.URL) bool {
	switch u.Path {
	case "", "/", "/blog", "/projects", "/now", "/contact", "/healthz",
		"/feed.xml", "/sitemap.xml", "/robots.txt", "/favicon.ico":
		if u.Path == "/projects" && u.Fragment != "" {
			_, ok := content.FindProject(projects, u.Fragment)
			return ok
		}
		return true
	}
	if strings.HasPrefix(u.Path, "/static/") {
		return true
	}
	if strings.HasPrefix(u.Path, "/blog/series/") {
		_, ok := idx.Series(strings.TrimPrefix(u.Path, "/blog/series/"))
		return ok
	}
	if strings.HasPrefix(u.Path, "/blog/") {
		rest := strings.TrimPrefix(u.Path, "/blog/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) != 2 {
			return false
		}
		_, ok := idx.Find(content.Type(parts[0]), parts[1])
		return ok
	}
	return false
}
