package content

import (
	"bytes"
	"fmt"
	"html/template"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var mdConverter = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(
			highlighting.WithStyle("github"),
			highlighting.WithFormatOptions(
				chromahtml.WithClasses(true),
				chromahtml.WithPreWrapper(focusablePreWrapper{}),
			),
		),
	),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

// focusablePreWrapper keeps Chroma's class-based <pre class="chroma"> wrapper
// and adds a tabindex so long code blocks can be scrolled with the keyboard.
type focusablePreWrapper struct{}

func (focusablePreWrapper) Start(code bool, styleAttr string) string {
	if code {
		return fmt.Sprintf(`<pre%s tabindex="0"><code>`, styleAttr)
	}
	return fmt.Sprintf(`<pre%s tabindex="0">`, styleAttr)
}

func (focusablePreWrapper) End(code bool) string {
	if code {
		return `</code></pre>`
	}
	return `</pre>`
}

// toHTML converts markdown source to sanitized-renderable HTML. The output is
// trusted content (authored posts), so callers may render it as template.HTML.
// It also enforces the body heading contract: no h1, start at h2, never skip a
// level.
func toHTML(src []byte) (template.HTML, error) {
	doc := mdConverter.Parser().Parse(text.NewReader(src))
	if err := validateBodyHeadings(doc); err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := mdConverter.Renderer().Render(&buf, src, doc); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

func validateBodyHeadings(doc ast.Node) error {
	first := true
	level := 0
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		if h.Level == 1 {
			return ast.WalkStop, fmt.Errorf("body heading level 1 is not allowed; start at h2")
		}
		if first {
			first = false
			if h.Level != 2 {
				return ast.WalkStop, fmt.Errorf("body heading level %d is not allowed; start at h2", h.Level)
			}
			level = h.Level
			return ast.WalkContinue, nil
		}
		if h.Level > level+1 {
			return ast.WalkStop, fmt.Errorf("body heading level %d skips a level after h%d", h.Level, level)
		}
		level = h.Level
		return ast.WalkContinue, nil
	})
}
