package site

import (
	"bytes"
	"io/fs"
	"net/http"

	"github.com/jonandonigv/portfolio-site/internal/content"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	index    *content.Index
	projects []content.Project
	r        *Renderer
	static   fs.FS
}

// New creates a Server. static is the filesystem served under /static/.
func New(idx *content.Index, projects []content.Project, r *Renderer, static fs.FS) *Server {
	return &Server{index: idx, projects: projects, r: r, static: static}
}

// Routes returns the site's HTTP handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /projects", s.projectsPage)
	mux.HandleFunc("GET /blog", s.blogList)
	mux.HandleFunc("GET /blog/{type}/{slug}", s.blogPost)
	mux.HandleFunc("GET /blog/series/{series}", s.seriesPage)
	mux.HandleFunc("GET /now", s.nowPage)
	mux.HandleFunc("GET /contact", s.contactPage)
	// Health endpoint used as a deploy smoke check; "ok" is plain text so the
	// orchestrator/deploy gate can verify liveness without parsing HTML.
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /robots.txt", s.robotsTxt)
	mux.HandleFunc("GET /sitemap.xml", s.sitemapXml)
	mux.HandleFunc("GET /feed.xml", s.feedXml)
	mux.HandleFunc("GET /favicon.ico", s.favicon)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(s.static)))
	// Catch-all styled 404: the "/" pattern is the least specific, so every
	// request that matches no route above lands here instead of Go's
	// plain-text 404. Missing /static/ assets never reach this — the
	// FileServer above is more specific and serves its own 404.
	mux.HandleFunc("/", s.notFound)
	return withSecurityHeaders(mux)
}

func isHX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

func isBoosted(r *http.Request) bool { return r.Header.Get("HX-Boosted") == "true" }

// render executes a page template into a buffer first, so a template error
// results in a clean 500 instead of a half-written response.
func (s *Server) render(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.r.Render(&buf, page, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// renderPartial is render for htmx fragment swaps.
func (s *Server) renderPartial(w http.ResponseWriter, status int, partial string, data any) {
	var buf bytes.Buffer
	if err := s.r.RenderPartial(&buf, partial, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// Defaults for the <head> meta + Open Graph tags in base.html. Pages pass
// Description/OGType explicitly; the template falls back to these when a key
// is missing so renders never leak "<no value>".
const (
	defaultDescription = "Jon Andoni — software engineer. Projects, blog deep-dives and monthly now updates."
	ogTypeWebsite      = "website"
	ogTypeArticle      = "article"
)

// descOrDefault returns s, or the site default when s is empty.
func descOrDefault(s string) string {
	if s != "" {
		return s
	}
	return defaultDescription
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusNotFound, "notfound.html", map[string]any{
		"Title":       "Not found",
		"Description": "The page you're looking for doesn't exist.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
		"NoIndex":     true,
	})
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	var featured []content.Project
	for _, p := range s.projects {
		if p.Featured {
			featured = append(featured, p)
		}
	}
	if len(featured) > 4 {
		featured = featured[:4]
	}
	now, hasNow := s.index.LatestNow()
	s.render(w, http.StatusOK, "home.html", map[string]any{
		"Title":       "Home",
		"Description": "Software engineer. I build things and write about how I build them.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
		"Featured":    featured,
		"Posts":       s.index.RecentNonNow(4),
		"Now":         now,
		"HasNow":      hasNow,
	})
}

// projectsPerRow is the number of project cards per grid row on the
// projects page; a divider is rendered between rows.
const projectsPerRow = 4

func (s *Server) projectsPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "projects.html", map[string]any{
		"Title":       "Projects",
		"Description": "Projects by Jon Andoni — side projects and experiments, with write-ups.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
		"Projects":    s.projects,
		"Rows":        content.ChunkProjects(s.projects, projectsPerRow),
	})
}

func (s *Server) blogList(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("type")
	posts := s.index.All()
	if filter != "" {
		t := content.Type(filter)
		if !t.Valid() {
			http.Error(w, "unknown post type", http.StatusBadRequest)
			return
		}
		posts = s.index.ByType(t)
	}
	data := map[string]any{
		"Title":       "Blog",
		"Description": "Blog — deep-dives, project write-ups and now updates by Jon Andoni.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
		"Posts":       posts,
		"Filter":      filter,
	}
	if filter != "" {
		data["Description"] = "Blog — " + filter + " posts by Jon Andoni."
	}
	if isHX(r) && !isBoosted(r) {
		s.renderPartial(w, http.StatusOK, "blog_list_fragment.html", data)
		return
	}
	s.render(w, http.StatusOK, "blog_list.html", data)
}

// seriesNav feeds the prev/next navigation box on series posts.
type seriesNav struct {
	series  string
	parts   []content.Post
	current int // 0-based index of the current post in parts
}

func (n seriesNav) Series() string { return n.series }
func (n seriesNav) Part() int      { return n.current + 1 }
func (n seriesNav) Total() int     { return len(n.parts) }

func (n seriesNav) HasPrev() bool { return n.current > 0 }
func (n seriesNav) HasNext() bool { return n.current < len(n.parts)-1 }
func (n seriesNav) Prev() content.Post {
	return n.parts[n.current-1]
}
func (n seriesNav) Next() content.Post {
	return n.parts[n.current+1]
}

func (s *Server) blogPost(w http.ResponseWriter, r *http.Request) {
	t := content.Type(r.PathValue("type"))
	if !t.Valid() {
		s.notFound(w, r)
		return
	}
	p, ok := s.index.Find(t, r.PathValue("slug"))
	if !ok {
		s.notFound(w, r)
		return
	}

	var nav *seriesNav
	if p.Series != "" {
		if parts, ok := s.index.Series(p.Series); ok {
			for i, part := range parts {
				if part.Slug == p.Slug {
					nav = &seriesNav{series: p.Series, parts: parts, current: i}
					break
				}
			}
		}
	}

	s.render(w, http.StatusOK, "blog_post.html", map[string]any{
		"Title":       p.Title,
		"Description": descOrDefault(p.Summary),
		"OGType":      ogTypeArticle,
		"Canonical":   canonicalURL(r),
		"Post":        p,
		"Nav":         nav,
	})
}

func (s *Server) seriesPage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("series")
	parts, ok := s.index.Series(name)
	if !ok {
		s.notFound(w, r)
		return
	}
	s.render(w, http.StatusOK, "series.html", map[string]any{
		"Title":       "Series: " + name,
		"Description": "Series: " + name + " — a multi-part project write-up by Jon Andoni.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
		"Name":        name,
		"Parts":       parts,
	})
}

func (s *Server) contactPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "contact.html", map[string]any{
		"Title":       "Contact",
		"Description": "Get in touch with Jon Andoni — email, GitHub, X and LinkedIn.",
		"OGType":      ogTypeWebsite,
		"Canonical":   canonicalURL(r),
	})
}

func (s *Server) nowPage(w http.ResponseWriter, r *http.Request) {
	now, ok := s.index.LatestNow()
	if !ok {
		s.notFound(w, r)
		return
	}
	s.render(w, http.StatusOK, "now.html", map[string]any{
		"Title":       "Now",
		"Description": descOrDefault(now.Summary),
		"OGType":      ogTypeArticle,
		"Canonical":   canonicalURL(r),
		"Post":        now,
	})
}
