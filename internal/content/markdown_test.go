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
	})

	t.Run("fenced code blocks are highlighted", func(t *testing.T) {
		src := "```go\nfmt.Println(\"hi\")\n```\n"
		html, err := toHTML([]byte(src))
		if err != nil {
			t.Fatalf("toHTML() error = %v", err)
		}
		s := string(html)
		if !strings.Contains(s, "chroma") && !strings.Contains(s, "<span") {
			t.Errorf("code block not highlighted: %q", s)
		}
	})
}
