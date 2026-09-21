package content

import (
	"os"
	"path/filepath"
	"testing"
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

func fm(title, date, typ, extra string) string {
	return "---\ntitle: " + title + "\ndate: " + date + "\ntype: " + typ + "\n" + extra + "---\nbody\n"
}

func TestLoad(t *testing.T) {
	t.Run("loads posts sorted by date descending", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-01-05-old.md", fm("Old", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-03-01-new.md", fm("New", "2026-03-01", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-02-01-now.md", fm("Now Feb", "2026-02-01", "now", ""))

		idx, err := Load(dir)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		all := idx.All()
		if len(all) != 3 {
			t.Fatalf("len(All()) = %d, want 3", len(all))
		}
		wantOrder := []string{"New", "Now Feb", "Old"}
		for i, want := range wantOrder {
			if all[i].Title != want {
				t.Errorf("All()[%d].Title = %q, want %q", i, all[i].Title, want)
			}
		}
	})

	t.Run("skips drafts and non-markdown files", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "now"), "2026-02-01-now.md", fm("Now", "2026-02-01", "now", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-03-01-draft.md", fm("Draft", "2026-03-01", "now", "draft: true\n"))
		writeFile(t, filepath.Join(dir, "now"), "notes.txt", "not a post")

		idx, err := Load(dir)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if len(idx.All()) != 1 {
			t.Errorf("len(All()) = %d, want 1", len(idx.All()))
		}
	})

	t.Run("empty directory yields an empty index", func(t *testing.T) {
		idx, err := Load(t.TempDir())
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if len(idx.All()) != 0 {
			t.Errorf("len(All()) = %d, want 0", len(idx.All()))
		}
	})

	t.Run("ByType filters posts", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-01-05-a.md", fm("A", "2026-01-05", "deepdive", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-02-01-now.md", fm("Now", "2026-02-01", "now", ""))

		idx, err := Load(dir)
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
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-01-05-a.md", fm("A", "2026-01-05", "deepdive", ""))

		idx, err := Load(dir)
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

	t.Run("series groups parts ordered by seriesPart", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "projects"), "2026-01-10-p2.md", fm("Part 2", "2026-01-10", "project", "series: build\nseriesPart: 2\n"))
		writeFile(t, filepath.Join(dir, "projects"), "2026-01-01-p1.md", fm("Part 1", "2026-01-01", "project", "series: build\nseriesPart: 1\n"))
		writeFile(t, filepath.Join(dir, "projects"), "2026-02-01-solo.md", fm("Solo", "2026-02-01", "project", ""))

		idx, err := Load(dir)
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
		writeFile(t, filepath.Join(dir, "now"), "2026-01-01-jan.md", fm("Jan", "2026-01-01", "now", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-03-01-mar.md", fm("Mar", "2026-03-01", "now", ""))
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-04-01-d.md", fm("D", "2026-04-01", "deepdive", ""))

		idx, err := Load(dir)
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
		writeFile(t, filepath.Join(dir, "deepdives"), "2026-04-01-d.md", fm("D", "2026-04-01", "deepdive", ""))
		idx, err := Load(dir)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if _, ok := idx.LatestNow(); ok {
			t.Error("LatestNow() ok = true, want false")
		}
	})

	t.Run("Recent limits the number of posts", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "now"), "2026-01-01-a.md", fm("A", "2026-01-01", "now", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-02-01-b.md", fm("B", "2026-02-01", "now", ""))
		writeFile(t, filepath.Join(dir, "now"), "2026-03-01-c.md", fm("C", "2026-03-01", "now", ""))

		idx, err := Load(dir)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		recent := idx.Recent(2)
		if len(recent) != 2 || recent[0].Title != "C" || recent[1].Title != "B" {
			t.Errorf("Recent(2) = %v", recent)
		}
	})

	invalid := []struct {
		name  string
		files map[string]string // relative path -> content
	}{
		{
			name: "type does not match folder",
			files: map[string]string{
				"deepdives/2026-01-05-a.md": fm("A", "2026-01-05", "now", ""),
			},
		},
		{
			name: "duplicate slug within the same type",
			files: map[string]string{
				"deepdives/2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
				"deepdives/2026-02-05-a.md": fm("A2", "2026-02-05", "deepdive", ""),
			},
		},
		{
			name: "duplicate seriesPart within a series",
			files: map[string]string{
				"projects/2026-01-01-p1.md": fm("P1", "2026-01-01", "project", "series: s\nseriesPart: 1\n"),
				"projects/2026-02-01-p2.md": fm("P2", "2026-02-01", "project", "series: s\nseriesPart: 1\n"),
			},
		},
		{
			name: "unknown subdirectory",
			files: map[string]string{
				"essays/2026-01-05-a.md": fm("A", "2026-01-05", "deepdive", ""),
			},
		},
	}
	for _, tt := range invalid {
		t.Run("invalid: "+tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for rel, content := range tt.files {
				writeFile(t, filepath.Join(dir, filepath.Dir(rel)), filepath.Base(rel), content)
			}
			if _, err := Load(dir); err == nil {
				t.Fatalf("Load() error = nil, want error for %s", tt.name)
			}
		})
	}
}
