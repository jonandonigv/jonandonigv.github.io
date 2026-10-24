package content

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestChunkProjects(t *testing.T) {
	mk := func(n int) []Project {
		ps := make([]Project, n)
		for i := range ps {
			ps[i].Title = "P"
		}
		return ps
	}

	cases := []struct {
		name     string
		count    int
		size     int
		wantRows int
		wantLens []int
	}{
		{"empty", 0, 4, 0, nil},
		{"fewer than a row", 3, 4, 1, []int{3}},
		{"exactly one row", 4, 4, 1, []int{4}},
		{"one overflow", 5, 4, 2, []int{4, 1}},
		{"two full rows", 8, 4, 2, []int{4, 4}},
		{"two rows plus remainder", 9, 4, 3, []int{4, 4, 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := ChunkProjects(mk(tc.count), tc.size)
			if len(rows) != tc.wantRows {
				t.Fatalf("len(rows) = %d, want %d", len(rows), tc.wantRows)
			}
			for i, wantLen := range tc.wantLens {
				if len(rows[i]) != wantLen {
					t.Errorf("len(rows[%d]) = %d, want %d", i, len(rows[i]), wantLen)
				}
			}
		})
	}
}

// indexFromPosts loads fixture posts through fs.FS, the same path production
// uses, so LinkProjects tests exercise a real index.
func indexFromPosts(t *testing.T, files map[string]string) *Index {
	t.Helper()
	fsys := fstest.MapFS{}
	for rel, body := range files {
		fsys["blogs/"+rel] = &fstest.MapFile{Data: []byte(body)}
	}
	idx, err := Load(fsys, LoadOptions{})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return idx
}

func projectFixtures(slugs ...string) []Project {
	out := make([]Project, len(slugs))
	for i, slug := range slugs {
		out[i] = Project{Slug: slug, Title: slug}
	}
	return out
}

func TestFindProject(t *testing.T) {
	ps := []Project{{Slug: "distribkv", Title: "DistribKV"}, {Slug: "redproxy", Title: "RedProxy"}}

	got, ok := FindProject(ps, "redproxy")
	if !ok || got.Title != "RedProxy" {
		t.Errorf("FindProject(redproxy) = %+v, %v; want RedProxy, true", got, ok)
	}
	if _, ok := FindProject(ps, "unknown"); ok {
		t.Error("FindProject(unknown) ok = true, want false")
	}
}

func TestLinkProjects(t *testing.T) {
	t.Run("prefers a series index over a newer standalone post", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-part-1.md":     fm("Part 1", "2026-01-01", "project", "series: distribkv-build\nseriesPart: 1\nproject: distribkv\n"),
			"projects/2026-01-15-part-2.md":     fm("Part 2", "2026-01-15", "project", "series: distribkv-build\nseriesPart: 2\nproject: distribkv\n"),
			"projects/2026-03-01-standalone.md": fm("Standalone", "2026-03-01", "project", "project: distribkv\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "/blog/series/distribkv-build" {
			t.Errorf("WriteUpURL = %q, want the series index", got[0].WriteUpURL)
		}
		if got[0].WriteUpKind != WriteUpSeries {
			t.Errorf("WriteUpKind = %q, want %q", got[0].WriteUpKind, WriteUpSeries)
		}
	})

	t.Run("prefers the series with the newest part", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-a.md": fm("A", "2026-01-01", "project", "series: build-a\nseriesPart: 1\nproject: distribkv\n"),
			"projects/2026-02-01-b.md": fm("B", "2026-02-01", "project", "series: build-b\nseriesPart: 1\nproject: distribkv\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "/blog/series/build-b" {
			t.Errorf("WriteUpURL = %q, want /blog/series/build-b", got[0].WriteUpURL)
		}
	})

	t.Run("breaks equal series dates by series name", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-b.md": fm("B", "2026-01-01", "project", "series: build-b\nseriesPart: 1\nproject: distribkv\n"),
			"projects/2026-01-01-a.md": fm("A", "2026-01-01", "project", "series: build-a\nseriesPart: 1\nproject: distribkv\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "/blog/series/build-a" {
			t.Errorf("WriteUpURL = %q, want deterministic /blog/series/build-a", got[0].WriteUpURL)
		}
	})

	t.Run("falls back to the newest standalone project post", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-old.md":   fm("Old", "2026-01-01", "project", "project: distribkv\n"),
			"projects/2026-02-01-new.md":   fm("New", "2026-02-01", "project", "project: distribkv\n"),
			"projects/2026-03-01-other.md": fm("Other", "2026-03-01", "project", "project: redproxy\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv", "redproxy"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "/blog/project/new" {
			t.Errorf("WriteUpURL = %q, want /blog/project/new", got[0].WriteUpURL)
		}
		if got[0].WriteUpKind != WriteUpPost {
			t.Errorf("WriteUpKind = %q, want %q", got[0].WriteUpKind, WriteUpPost)
		}
	})

	t.Run("project without a write-up gets no link", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-archive.md": fm("Archive", "2026-01-01", "project", "series: site-build\nseriesPart: 1\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "" || got[0].WriteUpKind != WriteUpNone {
			t.Errorf("write-up = %q (%q), want none", got[0].WriteUpURL, got[0].WriteUpKind)
		}
	})

	t.Run("draft-only write-up produces no link", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-draft.md": fm("Draft", "2026-01-01", "project", "project: distribkv\ndraft: true\n"),
		})

		got, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].WriteUpURL != "" {
			t.Errorf("WriteUpURL = %q, want no link for a draft-only write-up", got[0].WriteUpURL)
		}
	})

	t.Run("unknown project reference fails naming file and field", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-typo.md": fm("Typo", "2026-01-01", "project", "project: distrib-kv\n"),
		})

		_, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err == nil {
			t.Fatal("LinkProjects() error = nil, want unknown project error")
		}
		for _, want := range []string{
			"blogs/projects/2026-01-01-typo.md",
			`field "project": unknown project "distrib-kv"`,
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want %q", err, want)
			}
		}
	})

	t.Run("unknown project reference on a draft fails too", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-draft.md": fm("Draft", "2026-01-01", "project", "project: distrib-kv\ndraft: true\n"),
		})

		if _, err := LinkProjects(idx, projectFixtures("distribkv")); err == nil {
			t.Fatal("LinkProjects() error = nil, want draft project reference validated")
		}
	})

	t.Run("collects every unknown project reference", func(t *testing.T) {
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-a.md": fm("A", "2026-01-01", "project", "project: nope-a\n"),
			"projects/2026-01-02-b.md": fm("B", "2026-01-02", "project", "project: nope-b\n"),
		})

		_, err := LinkProjects(idx, projectFixtures("distribkv"))
		if err == nil {
			t.Fatal("LinkProjects() error = nil, want errors")
		}
		for _, want := range []string{"blogs/projects/2026-01-01-a.md", "blogs/projects/2026-01-02-b.md"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want %q", err, want)
			}
		}
	})

	t.Run("preserves catalogue fields while linking", func(t *testing.T) {
		in := []Project{{Slug: "distribkv", Title: "DistribKV", Repo: "https://github.com/jonandonigv/distribKV", Featured: true}}
		idx := indexFromPosts(t, map[string]string{
			"projects/2026-01-01-post.md": fm("Post", "2026-01-01", "project", "project: distribkv\n"),
		})

		got, err := LinkProjects(idx, in)
		if err != nil {
			t.Fatalf("LinkProjects() error = %v", err)
		}
		if got[0].Title != "DistribKV" || got[0].Repo == "" || !got[0].Featured {
			t.Errorf("catalogue fields lost: %+v", got[0])
		}
	})
}

func projectsFS(data string) fstest.MapFS {
	return fstest.MapFS{
		"projects.yaml": &fstest.MapFile{Data: []byte(data)},
	}
}

func TestLoadProjects(t *testing.T) {
	t.Run("parses a valid projects file", func(t *testing.T) {
		data := `projects:
  - slug: portfolio-site
    title: "Portfolio Site"
    description: "This very website."
    stack: [go, htmx]
    repo: "https://github.com/jonandonigv/portfolio-site"
    demo: "https://example.com/portfolio"
    featured: true
  - slug: cli-tool
    title: "CLI Tool"
    description: "A small tool."
`
		projects, err := LoadProjects(projectsFS(data))
		if err != nil {
			t.Fatalf("LoadProjects() error = %v", err)
		}
		if len(projects) != 2 {
			t.Fatalf("len(projects) = %d, want 2", len(projects))
		}
		p := projects[0]
		if p.Slug != "portfolio-site" {
			t.Errorf("Slug = %q, want portfolio-site", p.Slug)
		}
		if p.Title != "Portfolio Site" || p.Description != "This very website." {
			t.Errorf("unexpected project: %+v", p)
		}
		if len(p.Stack) != 2 || p.Stack[0] != "go" {
			t.Errorf("Stack = %v", p.Stack)
		}
		if p.Repo == "" || p.Demo == "" {
			t.Errorf("links not parsed: %+v", p)
		}
		if !p.Featured {
			t.Error("Featured = false, want true")
		}
		if projects[1].Featured {
			t.Error("Featured defaults to false")
		}
	})

	t.Run("missing file is an error", func(t *testing.T) {
		if _, err := LoadProjects(fstest.MapFS{}); err == nil {
			t.Fatal("LoadProjects() error = nil, want error")
		}
	})

	invalid := []struct {
		name string
		data string
		want []string
	}{
		{
			name: "project without title",
			data: "projects:\n  - slug: untitled\n    description: no title here\n",
			want: []string{`projects.yaml`, `project 1`, `field "title": required`},
		},
		{
			name: "project without slug",
			data: "projects:\n  - title: \"No Slug\"\n",
			want: []string{`projects.yaml`, `project 1 ("No Slug")`, `field "slug": required`},
		},
		{
			name: "malformed slug",
			data: "projects:\n  - slug: \"Bad Slug\"\n    title: \"Bad Slug\"\n",
			want: []string{`projects.yaml`, `project 1 ("Bad Slug")`, `field "slug": invalid slug "Bad Slug"`},
		},
		{
			name: "duplicate slug",
			data: "projects:\n  - slug: distribkv\n    title: \"DistribKV\"\n  - slug: distribkv\n    title: \"DistribKV Two\"\n",
			want: []string{`projects.yaml`, `project 2 ("DistribKV Two")`, `field "slug": duplicate "distribkv"`},
		},
		{
			name: "series is no longer a project field",
			data: "projects:\n  - slug: distribkv\n    title: \"DistribKV\"\n    series: build\n",
			want: []string{`projects.yaml`, `series`},
		},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadProjects(projectsFS(tt.data))
			if err == nil {
				t.Fatalf("LoadProjects() error = nil, want error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want %q", err, want)
				}
			}
		})
	}

	t.Run("loads from testdata", func(t *testing.T) {
		projects, err := LoadProjects(os.DirFS("testdata/valid"))
		if err != nil {
			t.Fatalf("LoadProjects(testdata) error = %v", err)
		}
		if len(projects) != 1 {
			t.Fatalf("len(projects) = %d, want 1", len(projects))
		}
		if projects[0].Slug == "" {
			t.Error("fixture project has no slug")
		}
	})
}
