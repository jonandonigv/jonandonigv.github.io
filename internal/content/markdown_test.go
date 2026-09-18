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
}
