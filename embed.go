// Package portfolio exposes the site's embedded assets so the compiled
// binary is self-contained.
package portfolio

import (
	"embed"
	"io/fs"
)

//go:embed templates
var templates embed.FS

//go:embed public
var public embed.FS

// Templates returns the embedded templates filesystem (rooted at templates/).
func Templates() fs.FS {
	sub, err := fs.Sub(templates, "templates")
	if err != nil {
		panic(err)
	}
	return sub
}

// Public returns the embedded static assets filesystem (rooted at public/).
func Public() fs.FS {
	sub, err := fs.Sub(public, "public")
	if err != nil {
		panic(err)
	}
	return sub
}
