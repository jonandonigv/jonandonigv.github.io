package content

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fm builds a valid post with a summary. Individual tests override fields in
// extra to exercise one broken rule at a time.
func fm(title, date, typ, extra string) string {
	return "---\ntitle: " + title + "\ndate: " + date + "\ntype: " + typ +
		"\nsummary: summary of " + title + "\n" + extra + "---\n## Body\n"
}

func TestLoad(t *testing.T) {
	t.Run("loads posts sorted by date descending then slug ascending", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-b.md", fm("B", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-a.md", fm("A", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-03-01-new.md", fm("New", "2026-03-01", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-02-01-now.md", fm("Now Feb", "2026-02-01", "now", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		all := idx.All()
		if len(all) != 4 {
			t.Fatalf("len(All()) = %d, want 4", len(all))
		}
		wantOrder := []string{"New", "Now Feb", "A", "B"}
		for i, want := range wantOrder {
			if all[i].Title != want {
				t.Errorf("All()[%d].Title = %q, want %q", i, all[i].Title, want)
			}
		}
	})

	t.Run("loads essays", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-01-01-argument.md", fm("Argument", "2026-01-01", "essay", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		essays := idx.ByType(TypeEssay)
		if len(essays) != 1 || essays[0].Title != "Argument" {
			t.Fatalf("ByType(essay) = %v", essays)
		}
	})

	t.Run("skips drafts and non-markdown files", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-02-01-now.md", fm("Now", "2026-02-01", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-03-01-draft.md", fm("Draft", "2026-03-01", "now", "draft: true\n"))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "notes.txt", "not a post")

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if len(idx.All()) != 1 {
			t.Errorf("len(All()) = %d, want 1", len(idx.All()))
		}
	})

	t.Run("IncludeDrafts makes drafts visible to every query", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-http.md", fm("HTTP", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-02-01-hidden.md", fm("Hidden", "2026-02-01", "deepdive", "draft: true\n"))
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-03-01-thought.md", fm("Thought", "2026-03-01", "essay", "draft: true\n"))
		writeFile(t, filepath.Join(dir, "blogs", "projects"), "2026-04-01-part.md", fm("Part", "2026-04-01", "project", "series: hidden\nseriesPart: 1\ndraft: true\n"))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-04-15-april.md", fm("April Now", "2026-04-15", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-05-01-may.md", fm("May Draft", "2026-05-01", "now", "draft: true\n"))

		idx, err := Load(os.DirFS(dir), LoadOptions{IncludeDrafts: true})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if got := len(idx.All()); got != 6 {
			t.Errorf("len(All()) = %d, want 6 including drafts", got)
		}
		if p, ok := idx.Find(TypeDeepDive, "hidden"); !ok || !p.Draft {
			t.Errorf("Find(deepdive, hidden) = %+v, %v; want a draft", p, ok)
		}
		if essays := idx.ByType(TypeEssay); len(essays) != 1 || essays[0].Title != "Thought" {
			t.Errorf("ByType(essay) = %v, want the draft essay", essays)
		}
		if parts, ok := idx.Series("hidden"); !ok || len(parts) != 1 || !parts[0].Draft {
			t.Errorf("Series(hidden) = %v, %v; want the draft part", parts, ok)
		}
		if now, ok := idx.LatestNow(); !ok || now.Title != "April Now" {
			t.Errorf("LatestNow() = %q, %v; want April Now (the draft must not replace /now)", now.Title, ok)
		}
	})

	t.Run("Published excludes drafts even when they were loaded", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-http.md", fm("HTTP", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-02-01-hidden.md", fm("Hidden", "2026-02-01", "deepdive", "draft: true\n"))

		idx, err := Load(os.DirFS(dir), LoadOptions{IncludeDrafts: true})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		published := idx.Published()
		if len(published) != 1 || published[0].Title != "HTTP" {
			t.Errorf("Published() = %v, want only the published post", published)
		}
	})

	t.Run("drafts are validated even when excluded", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-03-01-draft.md",
			"---\ntitle: Draft\ndate: 2026-03-01\ntype: essay\ndraft: true\n---\n## Body\n")

		_, err := Load(os.DirFS(dir), LoadOptions{})
		if err == nil {
			t.Fatal("Load() error = nil, want invalid draft error")
		}
		if !strings.Contains(err.Error(), `field "summary": required`) {
			t.Errorf("error = %q, want summary error", err)
		}
	})

	t.Run("empty content yields an empty index", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs"), ".keep", "")
		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if len(idx.All()) != 0 {
			t.Errorf("len(All()) = %d, want 0", len(idx.All()))
		}
	})

	t.Run("ByType filters posts", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-a.md", fm("A", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-02-01-now.md", fm("Now", "2026-02-01", "now", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		deep := idx.ByType(TypeDeepDive)
		if len(deep) != 1 || deep[0].Title != "A" {
			t.Errorf("ByType(deepdive) = %v", deep)
		}
	})

	t.Run("Find looks up by type and slug", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-a.md", fm("A", "2026-01-05", "deepdive", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if _, ok := idx.Find(TypeDeepDive, "a"); !ok {
			t.Error("Find(deepdive, a) not found")
		}
		if _, ok := idx.Find(TypeNow, "a"); ok {
			t.Error("Find(now, a) found, want not found")
		}
	})

	t.Run("same slug under different types is legal", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-05-same.md", fm("Deep", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-01-05-same.md", fm("Essay", "2026-01-05", "essay", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if _, ok := idx.Find(TypeDeepDive, "same"); !ok {
			t.Error("Find(deepdive, same) not found")
		}
		if _, ok := idx.Find(TypeEssay, "same"); !ok {
			t.Error("Find(essay, same) not found")
		}
	})

	t.Run("series groups parts ordered by seriesPart", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "projects"), "2026-01-10-p2.md", fm("Part 2", "2026-01-10", "project", "series: build\nseriesPart: 2\n"))
		writeFile(t, filepath.Join(dir, "blogs", "projects"), "2026-01-01-p1.md", fm("Part 1", "2026-01-01", "project", "series: build\nseriesPart: 1\n"))
		writeFile(t, filepath.Join(dir, "blogs", "projects"), "2026-02-01-solo.md", fm("Solo", "2026-02-01", "project", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		parts, ok := idx.Series("build")
		if !ok {
			t.Fatal("Series(build) not found")
		}
		if len(parts) != 2 || parts[0].Title != "Part 1" || parts[1].Title != "Part 2" {
			t.Errorf("Series(build) = %v", parts)
		}
		if _, ok := idx.Series("nope"); ok {
			t.Error("Series(nope) found, want not found")
		}
		if got := idx.SeriesNames(); len(got) != 1 || got[0] != "build" {
			t.Errorf("SeriesNames() = %v, want [build]", got)
		}
	})

	t.Run("LatestNow returns the newest now post", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-01-01-jan.md", fm("Jan", "2026-01-01", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-03-01-mar.md", fm("Mar", "2026-03-01", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-04-01-d.md", fm("D", "2026-04-01", "deepdive", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		now, ok := idx.LatestNow()
		if !ok || now.Title != "Mar" {
			t.Errorf("LatestNow() = %q, %v; want Mar, true", now.Title, ok)
		}
	})

	t.Run("LatestNow with no now posts", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-04-01-d.md", fm("D", "2026-04-01", "deepdive", ""))
		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if _, ok := idx.LatestNow(); ok {
			t.Error("LatestNow() ok = true, want false")
		}
	})

	t.Run("Recent limits the number of posts", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-01-01-a.md", fm("A", "2026-01-01", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-02-01-b.md", fm("B", "2026-02-01", "now", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-03-01-c.md", fm("C", "2026-03-01", "now", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		recent := idx.Recent(2)
		if len(recent) != 2 || recent[0].Title != "C" || recent[1].Title != "B" {
			t.Errorf("Recent(2) = %v", recent)
		}
	})

	t.Run("RecentExcluding drops the requested types", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-01-d.md", fm("Deep", "2026-01-01", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-02-01-e.md", fm("Essay", "2026-02-01", "essay", ""))
		writeFile(t, filepath.Join(dir, "blogs", "now"), "2026-03-01-n.md", fm("Now", "2026-03-01", "now", ""))

		idx, err := Load(os.DirFS(dir), LoadOptions{})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		got := idx.RecentExcluding(4, TypeNow, TypeEssay)
		if len(got) != 1 || got[0].Title != "Deep" {
			t.Errorf("RecentExcluding(4, now, essay) = %v, want [Deep]", got)
		}
	})

	invalid := []struct {
		name  string
		files map[string]string // relative path -> content
		want  []string
	}{
		{
			name: "type does not match folder",
			files: map[string]string{
				"essays/2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
			},
			want: []string{"blogs/essays/2026-01-05-a.md", `type "deepdive" does not match folder "essays"`},
		},
		{
			name: "duplicate slug within the same type",
			files: map[string]string{
				"deepdives/2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
				"deepdives/2026-02-05-a.md": fm("A2", "2026-02-05", "deepdive", ""),
			},
			want: []string{
				"blogs/deepdives/2026-01-05-a.md",
				"blogs/deepdives/2026-02-05-a.md",
				`field "slug": duplicate "a"`,
			},
		},
		{
			name: "duplicate seriesPart within a series",
			files: map[string]string{
				"projects/2026-01-01-p1.md": fm("P1", "2026-01-01", "project", "series: s\nseriesPart: 1\n"),
				"projects/2026-02-01-p2.md": fm("P2", "2026-02-01", "project", "series: s\nseriesPart: 1\n"),
			},
			want: []string{
				"blogs/projects/2026-01-01-p1.md",
				"blogs/projects/2026-02-01-p2.md",
				`field "seriesPart"`,
			},
		},
		{
			name: "duplicate slug between a draft and a published post",
			files: map[string]string{
				"essays/2026-01-05-x.md": fm("Published", "2026-01-05", "essay", ""),
				"essays/2026-02-05-x.md": fm("Draft", "2026-02-05", "essay", "draft: true\n"),
			},
			want: []string{
				"blogs/essays/2026-01-05-x.md",
				"blogs/essays/2026-02-05-x.md",
				`field "slug": duplicate "x"`,
			},
		},
		{
			name: "duplicate seriesPart between a draft and a published post",
			files: map[string]string{
				"projects/2026-01-01-p1.md": fm("P1", "2026-01-01", "project", "series: s\nseriesPart: 1\n"),
				"projects/2026-02-01-p2.md": fm("P2", "2026-02-01", "project", "series: s\nseriesPart: 1\ndraft: true\n"),
			},
			want: []string{
				"blogs/projects/2026-01-01-p1.md",
				"blogs/projects/2026-02-01-p2.md",
				`field "seriesPart"`,
			},
		},
		{
			name: "series parts disagree on project",
			files: map[string]string{
				"projects/2026-01-01-p1.md": fm("P1", "2026-01-01", "project", "series: s\nseriesPart: 1\nproject: distribkv\n"),
				"projects/2026-02-01-p2.md": fm("P2", "2026-02-01", "project", "series: s\nseriesPart: 2\nproject: redproxy\n"),
			},
			want: []string{
				"blogs/projects/2026-01-01-p1.md",
				"blogs/projects/2026-02-01-p2.md",
				`field "series"`,
				`series "s"`,
				`"distribkv"`,
				`"redproxy"`,
			},
		},
		{
			name: "series mixing a project reference and none",
			files: map[string]string{
				"projects/2026-01-01-p1.md": fm("P1", "2026-01-01", "project", "series: s\nseriesPart: 1\nproject: distribkv\n"),
				"projects/2026-02-01-p2.md": fm("P2", "2026-02-01", "project", "series: s\nseriesPart: 2\n"),
			},
			want: []string{
				"blogs/projects/2026-01-01-p1.md",
				"blogs/projects/2026-02-01-p2.md",
				`field "series"`,
			},
		},
		{
			name: "unknown subdirectory",
			files: map[string]string{
				"notes/2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
			},
			want: []string{"blogs/notes", "unknown content directory"},
		},
		{
			name: "markdown file outside a type folder",
			files: map[string]string{
				"2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
			},
			want: []string{"blogs/2026-01-05-a.md", "not inside a known content directory"},
		},
	}
	for _, tt := range invalid {
		t.Run("invalid: "+tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for rel, content := range tt.files {
				writeFile(t, filepath.Join(dir, "blogs", filepath.Dir(rel)), filepath.Base(rel), content)
			}
			_, err := Load(os.DirFS(dir), LoadOptions{})
			if err == nil {
				t.Fatalf("Load() error = nil, want error for %s", tt.name)
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want %q", err, want)
				}
			}
		})
	}

	t.Run("collects every broken file in one error", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "blogs", "essays"), "2026-01-05-no-summary.md",
			"---\ntitle: No summary\ndate: 2026-01-05\ntype: essay\n---\n## Body\n")
		writeFile(t, filepath.Join(dir, "blogs", "deepdives"), "2026-01-06-wrong-type.md",
			fm("Wrong type", "2026-01-06", "now", ""))

		_, err := Load(os.DirFS(dir), LoadOptions{})
		if err == nil {
			t.Fatal("Load() error = nil, want collected errors")
		}
		for _, want := range []string{
			"blogs/essays/2026-01-05-no-summary.md",
			`field "summary": required`,
			"blogs/deepdives/2026-01-06-wrong-type.md",
			`type "now" does not match folder "deepdives"`,
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error does not contain %q:\n%s", want, err)
			}
		}
	})

	t.Run("loads from fstest.MapFS", func(t *testing.T) {
		fsys := fstest.MapFS{
			"blogs/essays/2026-01-01-x.md": &fstest.MapFile{
				Data: []byte(fm("X", "2026-01-01", "essay", "")),
			},
			"projects.yaml": &fstest.MapFile{Data: []byte("projects:\n  - title: P\n")},
		}
		idx, err := Load(fsys, LoadOptions{})
		if err != nil {
			t.Fatalf("Load(MapFS) error = %v", err)
		}
		if len(idx.All()) != 1 || idx.All()[0].Title != "X" {
			t.Errorf("All() = %v", idx.All())
		}
	})

	t.Run("loads from testdata", func(t *testing.T) {
		idx, err := Load(os.DirFS("testdata/valid"), LoadOptions{})
		if err != nil {
			t.Fatalf("Load(testdata) error = %v", err)
		}
		if len(idx.All()) != 2 {
			t.Errorf("len(All()) = %d, want 2", len(idx.All()))
		}
	})
}
