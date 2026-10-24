package site

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path/filepath"
)

// Renderer renders pages composed of the base layout, shared partials and one
// page template each. In dev mode templates are re-parsed on every render so
// edits don't require a restart; otherwise they are parsed once at startup.
type Renderer struct {
	fsys   fs.FS
	dev    bool
	assets map[string]string
	pages  map[string]*template.Template
}

// NewRenderer builds a Renderer over fsys, which must contain layouts/,
// pages/ and partials/ template directories. assets maps static paths to their
// startup content hashes and backs the asset template function. Templates are
// parsed eagerly (unless dev is true) so errors surface at startup.
func NewRenderer(fsys fs.FS, dev bool, assets map[string]string) (*Renderer, error) {
	r := &Renderer{fsys: fsys, dev: dev, assets: assets}
	if !dev {
		pages, err := r.parse()
		if err != nil {
			return nil, err
		}
		r.pages = pages
	}
	return r, nil
}

// funcs are the template functions available to every page set.
func (r *Renderer) funcs() template.FuncMap {
	return template.FuncMap{
		"asset": func(name string) string { return assetURL(name, r.assets) },
	}
}

func (r *Renderer) parse() (map[string]*template.Template, error) {
	pages, err := fs.Glob(r.fsys, "pages/*.html")
	if err != nil {
		return nil, fmt.Errorf("glob pages: %w", err)
	}
	tmpls := make(map[string]*template.Template, len(pages))
	for _, page := range pages {
		name := filepath.Base(page)
		t, err := template.New(name).Funcs(r.funcs()).ParseFS(r.fsys, "layouts/*.html", "partials/*.html", page)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		tmpls[name] = t
	}
	return tmpls, nil
}

func (r *Renderer) templates() (map[string]*template.Template, error) {
	if r.dev {
		return r.parse()
	}
	return r.pages, nil
}

// Render executes a full page (base layout + page template).
func (r *Renderer) Render(w io.Writer, page string, data any) error {
	tmpls, err := r.templates()
	if err != nil {
		return err
	}
	t, ok := tmpls[page]
	if !ok {
		return fmt.Errorf("unknown template %q", page)
	}
	return t.ExecuteTemplate(w, "base.html", data)
}

// RenderPartial executes only a partial template (for htmx fragment swaps).
func (r *Renderer) RenderPartial(w io.Writer, partial string, data any) error {
	tmpls, err := r.templates()
	if err != nil {
		return err
	}
	// Any page set contains all partials; use one of them.
	for _, t := range tmpls {
		if t.Lookup(partial) == nil {
			return fmt.Errorf("unknown partial %q", partial)
		}
		return t.ExecuteTemplate(w, partial, data)
	}
	return fmt.Errorf("no templates parsed")
}
