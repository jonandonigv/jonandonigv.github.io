package content

import (
	"strings"
	"testing"
)

func TestToHTML(t *testing.T) {
	t.Run("headings get anchor IDs", func(t *testing.T) {
		html, err := toHTML([]byte("## Hello World\n"))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		if !strings.Contains(string(html), `id="hello-world"`) {
			t.Errorf("heading missing anchor id: %q", html)
		}
	})

	t.Run("GFM tables render", func(t *testing.T) {
		src := "| a | b |\n|---|---|\n| 1 | 2 |\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		if !strings.Contains(string(html), "<table>") {
			t.Errorf("expected a table: %q", html)
		}
		if !strings.Contains(string(html), "<th>") {
			t.Errorf("expected table header cells: %q", html)
		}
	})

	t.Run("wide tables get a focusable named scroll wrapper", func(t *testing.T) {
		src := "| a | b |\n|---|---|\n| 1 | 2 |\n\n| c | d |\n|---|---|\n| 3 | 4 |\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		s := string(html)
		for _, want := range []string{
			`<div class="table-scroll" role="region" aria-label="Table 1" tabindex="0"><table>`,
			`<div class="table-scroll" role="region" aria-label="Table 2" tabindex="0"><table>`,
			`</table></div>`,
		} {
			if !strings.Contains(s, want) {
				t.Errorf("rendered body missing %q: %q", want, s)
			}
		}
		if got := strings.Count(s, "table-scroll"); got != 2 {
			t.Errorf("table wrapper count = %d, want 2", got)
		}
	})

	t.Run("table markup inside a code block is not wrapped", func(t *testing.T) {
		src := "```\n<table><tr><td>x</td></tr></table>\n```\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		s := string(html)
		if strings.Contains(s, "table-scroll") {
			t.Errorf("code block content was wrapped as a table: %q", s)
		}
		if !strings.Contains(s, "&lt;table&gt;") {
			t.Errorf("code block table markup was not escaped: %q", s)
		}
	})

	t.Run("fenced code blocks use classes not inline styles", func(t *testing.T) {
		src := "```yaml\ntitle: \"hi\"\n```\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		s := string(html)
		if !strings.Contains(s, `class="chroma"`) {
			t.Errorf("expected class-based chroma output: %q", s)
		}
		if strings.Contains(s, `style="background-color`) || strings.Contains(s, `style="color:`) {
			t.Errorf("expected no inline chroma styles (themed via CSS): %q", s)
		}
	})

	t.Run("every code block is keyboard focusable", func(t *testing.T) {
		src := "```go\nfmt.Println(\"hi\")\n```\n\n```go\nfmt.Println(\"again\")\n```\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		if got := strings.Count(string(html), `<pre class="chroma" tabindex="0">`); got != 2 {
			t.Errorf("focusable pre.chroma count = %d, want 2: %q", got, html)
		}
	})

	t.Run("rendered body never contains an h1", func(t *testing.T) {
		html, err := toHTML([]byte("## Allowed\n\n### Also allowed\n"))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		if strings.Contains(strings.ToLower(string(html)), "<h1") {
			t.Errorf("rendered body contains an h1: %q", html)
		}
	})

	tests := []struct {
		name string
		src  string
		want string
	}{
		{"first heading is h1", "# Top\n", "start at h2"},
		{"later heading is h1", "## A\n# B\n", "start at h2"},
		{"first heading is below h2", "### Deep\n", "start at h2"},
		{"skips a heading level", "## A\n#### D\n", "skips a level"},
	}
	for _, tt := range tests {
		t.Run("rejects "+tt.name, func(t *testing.T) {
			_, err := toHTML([]byte(tt.src))
			if err == nil {
				t.Fatalf("toHTML() error = nil, want heading error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
		})
	}

	t.Run("accepts headings that start at h2 and descend one level", func(t *testing.T) {
		if _, err := toHTML([]byte("## A\n### B\n## C\n### D\n")); err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
	})

	t.Run("drops raw HTML headings instead of rendering an h1", func(t *testing.T) {
		html, err := toHTML([]byte("## Allowed\n\n<h1>Raw</h1>\n"))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		if strings.Contains(strings.ToLower(string(html)), "<h1") {
			t.Errorf("rendered body contains an h1: %q", html)
		}
	})
}
