package content

import (
	"strings"
	"testing"
	"time"
)

func TestParsePost(t *testing.T) {
	t.Run("parses a complete valid post", func(t *testing.T) {
		raw := `---
title: "How Go's ServeMux Routing Works"
date: 2026-07-27
type: deepdive
summary: "A tour of the new routing patterns."
tags: [go, http]
draft: false
---
## Routing

Body **text** here.
`
		p, err := ParsePost("blogs/deepdives/2026-07-27-go-http-routing.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v, want nil", err)
		}
		if p.Title != "How Go's ServeMux Routing Works" {
			t.Errorf("Title = %q", p.Title)
		}
		wantDate := time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC)
		if !p.Date.Equal(wantDate) {
			t.Errorf("Date = %v, want %v", p.Date, wantDate)
		}
		if p.Type != TypeDeepDive {
			t.Errorf("Type = %q, want %q", p.Type, TypeDeepDive)
		}
		if p.Slug != "go-http-routing" {
			t.Errorf("Slug = %q, want slug derived from filename", p.Slug)
		}
		if p.Summary != "A tour of the new routing patterns." {
			t.Errorf("Summary = %q", p.Summary)
		}
		if len(p.Tags) != 2 || p.Tags[0] != "go" || p.Tags[1] != "http" {
			t.Errorf("Tags = %v", p.Tags)
		}
		if p.Draft {
			t.Error("Draft = true, want false")
		}
		if !strings.Contains(string(p.Body), "<strong>text</strong>") {
			t.Errorf("Body does not contain converted markdown: %q", p.Body)
		}
	})

	t.Run("parses an essay and maps it to the essay URL", func(t *testing.T) {
		raw := `---
title: "Why Small Tools Win"
date: 2026-10-01
type: essay
summary: "An argument for narrow tools."
---
## The argument

Small tools compose.
`
		p, err := ParsePost("blogs/essays/2026-10-01-small-tools.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Type != TypeEssay {
			t.Errorf("Type = %q, want %q", p.Type, TypeEssay)
		}
		if got, want := p.URL(), "/blog/essay/small-tools"; got != want {
			t.Errorf("URL() = %q, want %q", got, want)
		}
	})

	t.Run("explicit slug in frontmatter wins over filename", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: now\nslug: custom-slug\nsummary: s\n---\n## Body\n"
		p, err := ParsePost("blogs/now/2026-01-01-whatever.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Slug != "custom-slug" {
			t.Errorf("Slug = %q, want %q", p.Slug, "custom-slug")
		}
	})

	t.Run("series fields parse on project posts", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: project\nsummary: s\nseries: building-this-site\nseriesPart: 2\n---\n## Body\n"
		p, err := ParsePost("blogs/projects/2026-01-01-part-2.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Series != "building-this-site" || p.SeriesPart != 2 {
			t.Errorf("Series = %q, SeriesPart = %d", p.Series, p.SeriesPart)
		}
	})

	t.Run("project reference parses on project posts", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: project\nsummary: s\nproject: distribkv\n---\n## Body\n"
		p, err := ParsePost("blogs/projects/2026-01-01-distribkv.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Project != "distribkv" {
			t.Errorf("Project = %q, want distribkv", p.Project)
		}
	})

	t.Run("project posts without a project reference are legal", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: project\nsummary: s\n---\n## Body\n"
		p, err := ParsePost("blogs/projects/2026-01-01-archive.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Project != "" {
			t.Errorf("Project = %q, want empty", p.Project)
		}
	})

	t.Run("draft flag is parsed", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: now\nsummary: s\ndraft: true\n---\n## Body\n"
		p, err := ParsePost("blogs/now/2026-01-01-now.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if !p.Draft {
			t.Error("Draft = false, want true")
		}
	})
}

func TestParsePostRejectsInvalidFrontmatter(t *testing.T) {
	base := func(typ, extra string) string {
		return "---\ntitle: T\ndate: 2026-01-01\ntype: " + typ + "\nsummary: s\n" + extra + "---\n## Body\n"
	}

	tests := []struct {
		name string
		path string
		raw  string
		want []string
	}{
		{
			name: "missing title",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ndate: 2026-01-01\ntype: now\nsummary: s\n---\n## Body\n",
			want: []string{`field "title": required`},
		},
		{
			name: "blank title",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: \"  \"\ndate: 2026-01-01\ntype: now\nsummary: s\n---\n## Body\n",
			want: []string{`field "title": required`},
		},
		{
			name: "missing date",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: T\ntype: now\nsummary: s\n---\n## Body\n",
			want: []string{`field "date": required`},
		},
		{
			name: "unknown type",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: T\ndate: 2026-01-01\ntype: bogus\nsummary: s\n---\n## Body\n",
			want: []string{`field "type": unknown type "bogus"`},
		},
		{
			name: "invalid slug",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: T\ndate: 2026-01-01\ntype: now\nslug: Bad Slug\nsummary: s\n---\n## Body\n",
			want: []string{`field "slug": invalid slug "Bad Slug"`},
		},
		{
			name: "invalid date",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: T\ndate: 2026-13-01\ntype: now\nsummary: s\n---\n## Body\n",
			want: []string{`field "date": invalid date "2026-13-01"`},
		},
		{
			name: "invalid draft value",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "---\ntitle: T\ndate: 2026-01-01\ntype: now\nsummary: s\ndraft: maybe\n---\n## Body\n",
			want: []string{`field "draft": invalid value`},
		},
		{
			name: "invalid seriesPart value",
			path: "blogs/projects/2026-01-01-x.md",
			raw:  base("project", "seriesPart: many\n"),
			want: []string{`field "seriesPart": invalid value`},
		},
		{
			name: "unknown frontmatter key",
			path: "blogs/essays/2026-01-01-x.md",
			raw:  "---\ntitle: T\ndate: 2026-01-01\ntype: essay\nsummary: s\nnot_a_field: nope\n---\n## Body\n",
			want: []string{`not_a_field`},
		},
		{
			name: "series without seriesPart",
			path: "blogs/projects/2026-01-01-x.md",
			raw:  base("project", "series: foo\n"),
			want: []string{`field "seriesPart"`},
		},
		{
			name: "series with non-positive seriesPart",
			path: "blogs/projects/2026-01-01-x.md",
			raw:  base("project", "series: foo\nseriesPart: 0\n"),
			want: []string{`field "seriesPart"`},
		},
		{
			name: "seriesPart without series",
			path: "blogs/projects/2026-01-01-x.md",
			raw:  base("project", "seriesPart: 1\n"),
			want: []string{`field "seriesPart"`},
		},
		{
			name: "series on a deepdive",
			path: "blogs/deepdives/2026-01-01-x.md",
			raw:  base("deepdive", "series: foo\nseriesPart: 1\n"),
			want: []string{`field "series": only allowed on type "project"`},
		},
		{
			name: "series on an essay",
			path: "blogs/essays/2026-01-01-x.md",
			raw:  base("essay", "series: foo\nseriesPart: 1\n"),
			want: []string{`field "series": only allowed on type "project"`},
		},
		{
			name: "series on a now post",
			path: "blogs/now/2026-01-01-x.md",
			raw:  base("now", "series: foo\nseriesPart: 1\n"),
			want: []string{`field "series": only allowed on type "project"`},
		},
		{
			name: "project reference on a deepdive",
			path: "blogs/deepdives/2026-01-01-x.md",
			raw:  base("deepdive", "project: distribkv\n"),
			want: []string{`field "project": only allowed on type "project"`},
		},
		{
			name: "project reference on an essay",
			path: "blogs/essays/2026-01-01-x.md",
			raw:  base("essay", "project: distribkv\n"),
			want: []string{`field "project": only allowed on type "project"`},
		},
		{
			name: "project reference on a now post",
			path: "blogs/now/2026-01-01-x.md",
			raw:  base("now", "project: distribkv\n"),
			want: []string{`field "project": only allowed on type "project"`},
		},
		{
			name: "malformed project slug",
			path: "blogs/projects/2026-01-01-x.md",
			raw:  base("project", "project: Distrib KV\n"),
			want: []string{`field "project": invalid project slug "Distrib KV"`},
		},
		{
			name: "filename without a date prefix",
			path: "blogs/now/no-date-here.md",
			raw:  "---\ntitle: T\ndate: 2026-01-01\ntype: now\nsummary: s\n---\n## Body\n",
			want: []string{"YYYY-MM-DD-slug.md"},
		},
		{
			name: "missing frontmatter delimiters",
			path: "blogs/now/2026-01-01-x.md",
			raw:  "title: nope\ndate: 2026-01-01\n",
			want: []string{"frontmatter delimiter"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParsePost(tt.path, []byte(tt.raw))
			if err == nil {
				t.Fatalf("ParsePost() error = nil, want error")
			}
			got := err.Error()
			if !strings.Contains(got, tt.path) {
				t.Errorf("error %q does not name the path %q", got, tt.path)
			}
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("error %q does not contain %q", got, want)
				}
			}
		})
	}
}

func TestParsePostRequiresSummaryForEveryType(t *testing.T) {
	for _, typ := range []string{"deepdive", "essay", "project", "now"} {
		t.Run("missing summary on "+typ, func(t *testing.T) {
			raw := "---\ntitle: T\ndate: 2026-01-01\ntype: " + typ + "\n---\n## Body\n"
			_, err := ParsePost("blogs/"+typeFolder(typ)+"/2026-01-01-x.md", []byte(raw))
			if err == nil {
				t.Fatalf("ParsePost() error = nil, want summary error")
			}
			if !strings.Contains(err.Error(), `field "summary": required`) {
				t.Errorf("error = %q, want field summary required", err)
			}
		})

		t.Run("blank summary on "+typ, func(t *testing.T) {
			raw := "---\ntitle: T\ndate: 2026-01-01\ntype: " + typ + "\nsummary: \"  \"\n---\n## Body\n"
			_, err := ParsePost("blogs/"+typeFolder(typ)+"/2026-01-01-x.md", []byte(raw))
			if err == nil {
				t.Fatalf("ParsePost() error = nil, want summary error")
			}
			if !strings.Contains(err.Error(), `field "summary": required`) {
				t.Errorf("error = %q, want field summary required", err)
			}
		})
	}
}

func TestParsePostValidatesBodyHeadings(t *testing.T) {
	fm := "---\ntitle: T\ndate: 2026-01-01\ntype: essay\nsummary: s\n---\n"
	tests := []struct {
		name string
		body string
		want string
	}{
		{"starts at h1", "# Too high\n", "start at h2"},
		{"later h1", "## A\n# B\n", "start at h2"},
		{"starts below h2", "### Too deep\n", "start at h2"},
		{"skips a level", "## A\n#### D\n", "skips a level"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const path = "blogs/essays/2026-01-01-x.md"
			_, err := ParsePost(path, []byte(fm+tt.body))
			if err == nil {
				t.Fatalf("ParsePost() error = nil, want heading error")
			}
			if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want path %q and %q", err, path, tt.want)
			}
		})
	}

	t.Run("accepts contiguous headings starting at h2", func(t *testing.T) {
		raw := fm + "## A\n### B\n## C\n"
		if _, err := ParsePost("blogs/essays/2026-01-01-x.md", []byte(raw)); err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
	})
}

func typeFolder(typ string) string {
	switch typ {
	case "deepdive":
		return "deepdives"
	case "project":
		return "projects"
	case "now":
		return "now"
	default:
		return typ + "s"
	}
}
