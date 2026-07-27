package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"

	portfolio "github.com/jonandonigv/portfolio-site"
	"github.com/jonandonigv/portfolio-site/internal/content"
	"github.com/jonandonigv/portfolio-site/internal/site"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOr("PORT", "8080")
	dev := os.Getenv("DEV") == "true"

	idx, err := content.Load(envOr("BLOGS_DIR", "blogs"))
	if err != nil {
		log.Fatalf("load content: %v", err)
	}
	projects, err := content.LoadProjects(envOr("PROJECTS", "projects.yaml"))
	if err != nil {
		log.Fatalf("load projects: %v", err)
	}

	var tmplFS, staticFS fs.FS
	if dev {
		// In dev, read templates and static assets from disk so edits don't
		// require a rebuild.
		tmplFS = os.DirFS("templates")
		staticFS = os.DirFS("public")
	} else {
		tmplFS = portfolio.Templates()
		staticFS = portfolio.Public()
	}

	renderer, err := site.NewRenderer(tmplFS, dev)
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	srv := site.New(idx, projects, renderer, staticFS)
	log.Printf("listening on :%s (dev=%v, %d posts, %d projects)", port, dev, len(idx.All()), len(projects))
	log.Fatal(http.ListenAndServe(":"+port, srv.Routes()))
}
