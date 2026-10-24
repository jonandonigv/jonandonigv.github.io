package content

import (
	"os"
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

func projectsFS(data string) fstest.MapFS {
	return fstest.MapFS{
		"projects.yaml": &fstest.MapFile{Data: []byte(data)},
	}
}

func TestLoadProjects(t *testing.T) {
	t.Run("parses a valid projects file", func(t *testing.T) {
		data := `projects:
  - title: "Portfolio Site"
    description: "This very website."
    stack: [go, htmx]
    repo: "https://github.com/jonandonigv/portfolio-site"
    demo: "https://example.com"
    featured: true
    series: building-this-site
  - title: "CLI Tool"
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
		if p.Title != "Portfolio Site" || p.Description != "This very website." {
			t.Errorf("unexpected project: %+v", p)
		}
		if len(p.Stack) != 2 || p.Stack[0] != "go" {
			t.Errorf("Stack = %v", p.Stack)
		}
		if p.Repo == "" || p.Demo == "" || p.Series != "building-this-site" {
			t.Errorf("links/series not parsed: %+v", p)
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

	t.Run("project without title is an error", func(t *testing.T) {
		data := "projects:\n  - description: no title here\n"
		if _, err := LoadProjects(projectsFS(data)); err == nil {
			t.Fatal("LoadProjects() error = nil, want error")
		}
	})

	t.Run("loads from testdata", func(t *testing.T) {
		projects, err := LoadProjects(os.DirFS("testdata/valid"))
		if err != nil {
			t.Fatalf("LoadProjects(testdata) error = %v", err)
		}
		if len(projects) != 1 {
			t.Fatalf("len(projects) = %d, want 1", len(projects))
		}
	})
}
