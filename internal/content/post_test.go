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
Body **text** here.
`
		p, err := ParsePost("2026-07-27-go-http-routing.md", []byte(raw))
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

	t.Run("explicit slug in frontmatter wins over filename", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: now\nslug: custom-slug\n---\nbody\n"
		p, err := ParsePost("2026-01-01-whatever.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Slug != "custom-slug" {
			t.Errorf("Slug = %q, want %q", p.Slug, "custom-slug")
		}
	})

	t.Run("series fields parse on project posts", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: project\nseries: building-this-site\nseriesPart: 2\n---\nbody\n"
		p, err := ParsePost("2026-01-01-part-2.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if p.Series != "building-this-site" || p.SeriesPart != 2 {
			t.Errorf("Series = %q, SeriesPart = %d", p.Series, p.SeriesPart)
		}
	})

	t.Run("draft flag is parsed", func(t *testing.T) {
		raw := "---\ntitle: T\ndate: 2026-01-01\ntype: now\ndraft: true\n---\nbody\n"
		p, err := ParsePost("2026-01-01-now.md", []byte(raw))
		if err != nil {
			t.Fatalf("ParsePost() error = %v", err)
		}
		if !p.Draft {
			t.Error("Draft = false, want true")
		}
	})

	tests := []struct {
		name     string
		filename string
		raw      string
	}{
		{
			name:     "missing frontmatter delimiters",
			filename: "2026-01-01-x.md",
			raw:      "title: nope\ndate: 2026-01-01\n",
		},
		{
			name:     "missing title",
			filename: "2026-01-01-x.md",
			raw:      "---\ndate: 2026-01-01\ntype: now\n---\nbody\n",
		},
		{
			name:     "missing date",
			filename: "2026-01-01-x.md",
			raw:      "---\ntitle: T\ntype: now\n---\nbody\n",
		},
		{
			name:     "unknown type",
			filename: "2026-01-01-x.md",
			raw:      "---\ntitle: T\ndate: 2026-01-01\ntype: essay\n---\nbody\n",
		},
		{
			name:     "series without seriesPart",
			filename: "2026-01-01-x.md",
			raw:      "---\ntitle: T\ndate: 2026-01-01\ntype: project\nseries: foo\n---\nbody\n",
		},
		{
			name:     "series on a non-project post",
			filename: "2026-01-01-x.md",
			raw:      "---\ntitle: T\ndate: 2026-01-01\ntype: deepdive\nseries: foo\nseriesPart: 1\n---\nbody\n",
		},
		{
			name:     "filename without date prefix",
			filename: "no-date-here.md",
			raw:      "---\ntitle: T\ndate: 2026-01-01\ntype: now\n---\nbody\n",
		},
	}
	for _, tt := range tests {
		t.Run("invalid: "+tt.name, func(t *testing.T) {
			_, err := ParsePost(tt.filename, []byte(tt.raw))
			if err == nil {
				t.Fatalf("ParsePost() error = nil, want error for %s", tt.name)
			}
		})
	}
}
