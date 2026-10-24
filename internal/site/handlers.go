package site

import (
	"bytes"
	"fmt"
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
	cfg      RenderConfig
}

// New creates a Server. static is the filesystem served under /static/, and
// cfg is the deployment configuration injected by the entrypoint.
func New(idx *content.Index, projects []content.Project, r *Renderer, static fs.FS, cfg RenderConfig) *Server {
	return &Server{index: idx, projects: projects, r: r, static: static, cfg: cfg}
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
	mux.Handle("GET /static/", staticHandler(s.static, s.cfg.Assets))
	// Catch-all styled 404: the "/" pattern is the least specific, so every
	// request that matches no route above lands here instead of Go's
	// plain-text 404. Missing /static/ assets never reach this — the
	// FileServer above is more specific and serves its own 404.
	mux.HandleFunc("/", s.notFound)

	var h http.Handler = withSecurityHeaders(mux)
	if s.cfg.Preview {
		h = withPreviewNoIndex(h)
	}
	return h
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
// Description/OGType explicitly; the template falls back to these when a field
// is empty so renders never leak "<no value>".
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

// newPage builds the shared part of a full-page view model. Canonical URLs
// come from injected render configuration, never from process environment
// state.
func (s *Server) newPage(r *http.Request, title, description, ogType string) Page {
	return Page{
		Title:       title,
		Description: descOrDefault(description),
		OGType:      ogType,
		Canonical:   s.canonicalURL(r),
	}
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	p := s.newPage(r, "Not found", "The page you're looking for doesn't exist.", ogTypeWebsite)
	p.NoIndex = true
	s.render(w, http.StatusNotFound, "notfound.html", NotFoundPage{Page: p})
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	var featured []content.Project
	for _, p := range s.projects {
		if p.Featured {
			featured = append(featured, p)
		}
	}
	if len(featured) > 3 {
		featured = featured[:3]
	}

	essays := s.index.ByType(content.TypeEssay)
	if len(essays) > 3 {
		essays = essays[:3]
	}

	featuredCards := ProjectCards(featured, 3, false)

	s.render(w, http.StatusOK, "home.html", HomePage{
		Page:     s.newPage(r, "Home", "Software engineer. I build things and write about how I build them.", ogTypeWebsite),
		Featured: featuredCards,
		Recent:   s.index.RecentExcluding(4, content.TypeNow, content.TypeEssay),
		Essays:   essays,
	})
}

// projectsPerRow is the number of project cards per grid row on the
// projects page; a divider is rendered between rows.
const projectsPerRow = 4

func (s *Server) projectsPage(w http.ResponseWriter, r *http.Request) {
	rows := content.ChunkProjects(s.projects, projectsPerRow)
	cardRows := make([][]ProjectCard, 0, len(rows))
	for _, row := range rows {
		cardRows = append(cardRows, ProjectCards(row, 2, true))
	}
	s.render(w, http.StatusOK, "projects.html", ProjectsPage{
		Page: s.newPage(r, "Projects", "Projects by Jon Andoni — side projects and experiments, with write-ups.", ogTypeWebsite),
		Rows: cardRows,
	})
}

// postTypeLabel is the visible chip label for a post type, reused as the blog
// list's accessible heading so card headings (h3) never skip a level.
func postTypeLabel(t content.Type) string {
	switch t {
	case content.TypeEssay:
		return "Essays"
	case content.TypeDeepDive:
		return "Deepdives"
	case content.TypeProject:
		return "Projects"
	case content.TypeNow:
		return "Now"
	}
	return "All posts"
}

// postCountStatus is the announcement text for the persistent live region. It
// singularises correctly: a status region that says "1 posts" sounds broken.
func postCountStatus(n int) string {
	if n == 1 {
		return "Showing 1 post"
	}
	return fmt.Sprintf("Showing %d posts", n)
}

func (s *Server) blogList(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("type")
	posts := s.index.All()
	label := postTypeLabel("")
	description := "Blog — deep-dives, project write-ups and now updates by Jon Andoni."
	if filter != "" {
		t := content.Type(filter)
		if !t.Valid() {
			http.Error(w, "unknown post type", http.StatusBadRequest)
			return
		}
		posts = s.index.ByType(t)
		label = postTypeLabel(t)
		description = "Blog — " + filter + " posts by Jon Andoni."
	}
	data := BlogListPage{
		Page:       s.newPage(r, "Blog", description, ogTypeWebsite),
		Posts:      posts,
		Filter:     filter,
		FilterName: label,
		Status:     postCountStatus(len(posts)),
	}
	// Only an htmx filter swap gets the focus hint; a boosted request (now
	// unreachable, since the nav is no longer boosted) is a full page load.
	fragment := isHX(r) && !isBoosted(r)
	if fragment {
		data.HX = true
		s.renderPartial(w, http.StatusOK, "blog_list_fragment.html", data)
		return
	}
	s.render(w, http.StatusOK, "blog_list.html", data)
}

// seriesPosition names one of the two places a series block renders.
type seriesPosition string

const (
	seriesBefore seriesPosition = "before"
	seriesAfter  seriesPosition = "after"
)

// seriesLabels holds both accessible names for each placement, so the two
// labels can never drift apart.
var seriesLabels = map[seriesPosition]struct {
	aside string
	nav   string
}{
	seriesBefore: {aside: "Series navigation before post", nav: "Series parts before this post"},
	seriesAfter:  {aside: "Series navigation after post", nav: "Series parts after this post"},
}

// seriesNav feeds the prev/next navigation box on series posts. It renders
// twice per post, so position names the two asides and their navs distinctly.
type seriesNav struct {
	series   string
	parts    []content.Post
	current  int // 0-based index of the current post in parts
	position seriesPosition
}

func (n seriesNav) Series() string { return n.series }
func (n seriesNav) Part() int      { return n.current + 1 }
func (n seriesNav) Total() int     { return len(n.parts) }

// Before and After return copies tagged with their position around the body.
func (n seriesNav) Before() seriesNav { n.position = seriesBefore; return n }
func (n seriesNav) After() seriesNav  { n.position = seriesAfter; return n }

func (n seriesNav) AsideLabel() string { return seriesLabels[n.position].aside }
func (n seriesNav) NavLabel() string   { return seriesLabels[n.position].nav }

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
					nav = &seriesNav{series: p.Series, parts: parts, current: i, position: seriesBefore}
					break
				}
			}
		}
	}

	var project *content.Project
	if p.Project != "" {
		if found, ok := content.FindProject(s.projects, p.Project); ok {
			project = &found
		}
	}

	page := s.newPage(r, p.Title, p.Summary, ogTypeArticle)
	page.NoIndex = p.Draft
	s.render(w, http.StatusOK, "blog_post.html", PostPage{
		Page:    page,
		Post:    p,
		Nav:     nav,
		Project: project,
	})
}

func (s *Server) seriesPage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("series")
	parts, ok := s.index.Series(name)
	if !ok {
		s.notFound(w, r)
		return
	}
	s.render(w, http.StatusOK, "series.html", SeriesPage{
		Page:  s.newPage(r, "Series: "+name, "Series: "+name+" — a multi-part project write-up by Jon Andoni.", ogTypeWebsite),
		Name:  name,
		Parts: parts,
	})
}

func (s *Server) contactPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "contact.html", ContactPage{
		Page: s.newPage(r, "Contact", "Get in touch with Jon Andoni — email, GitHub, X and LinkedIn.", ogTypeWebsite),
	})
}

func (s *Server) nowPage(w http.ResponseWriter, r *http.Request) {
	now, ok := s.index.LatestNow()
	if !ok {
		s.notFound(w, r)
		return
	}
	s.render(w, http.StatusOK, "now.html", NowPage{
		Page: s.newPage(r, "Now", now.Summary, ogTypeArticle),
		Post: now,
	})
}
