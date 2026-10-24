package site

import (
	"encoding/xml"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

// SEO and crawler surface: robots.txt, sitemap.xml, RSS feed and favicon.
//
// Absolute URLs use the injected site base when configured; otherwise they are
// derived from the request (scheme + host, honoring X-Forwarded-Proto) so
// preview deployments stay self-canonical.

// requestBaseURL returns the absolute scheme://host for the request.
func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	} else if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = strings.ToLower(strings.TrimSpace(strings.Split(proto, ",")[0]))
	}
	host := r.Host
	if host == "" {
		host = "localhost"
	}
	return scheme + "://" + host
}

// siteBase returns the canonical absolute base: the injected site URL when
// configured, the request-derived base otherwise.
func (s *Server) siteBase(r *http.Request) string {
	if s.cfg.SiteURL != "" {
		return s.cfg.SiteURL
	}
	return requestBaseURL(r)
}

// canonicalURL is the absolute URL of the current request, path + query.
func (s *Server) canonicalURL(r *http.Request) string {
	uri := r.URL.RequestURI()
	if uri == "" {
		uri = "/"
	}
	return s.siteBase(r) + uri
}

func (s *Server) robotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("User-agent: *\nAllow: /\nSitemap: " + s.siteBase(r) + "/sitemap.xml\n"))
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type sitemapDoc struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func (s *Server) sitemapXml(w http.ResponseWriter, r *http.Request) {
	base := s.siteBase(r)
	doc := sitemapDoc{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range []string{"/", "/projects", "/blog", "/now", "/contact"} {
		doc.URLs = append(doc.URLs, sitemapURL{Loc: base + p})
	}
	for _, p := range s.index.Published() {
		doc.URLs = append(doc.URLs, sitemapURL{Loc: base + p.URL(), LastMod: p.Date.Format(time.DateOnly)})
	}
	for _, name := range s.index.SeriesNames() {
		parts, _ := s.index.Series(name)
		// A series can be draft-only in preview mode; it must not leak a URL
		// into the crawler surface.
		var latest time.Time
		for _, p := range parts {
			if p.Draft {
				continue
			}
			if latest.IsZero() || p.Date.After(latest) {
				latest = p.Date
			}
		}
		if latest.IsZero() {
			continue
		}
		doc.URLs = append(doc.URLs, sitemapURL{Loc: base + "/blog/series/" + name, LastMod: latest.Format(time.DateOnly)})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Write([]byte(xml.Header))
	xml.NewEncoder(w).Encode(doc)
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

func (s *Server) feedXml(w http.ResponseWriter, r *http.Request) {
	base := s.siteBase(r)
	ch := rssChannel{
		Title:       "Jon Andoni",
		Link:        base + "/",
		Description: defaultDescription,
	}
	for _, p := range s.index.Published() {
		ch.Items = append(ch.Items, rssItem{
			Title:       p.Title,
			Link:        base + p.URL(),
			GUID:        base + p.URL(),
			PubDate:     p.Date.Format(time.RFC1123Z),
			Description: p.Summary,
		})
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Write([]byte(xml.Header))
	xml.NewEncoder(w).Encode(rssFeed{Version: "2.0", Channel: ch})
}

// favicon serves the SVG mark at the conventional root path; browsers
// request /favicon.ico unprompted, and the <link rel="icon"> tag points at
// the /static/ copy.
func (s *Server) favicon(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.static, "images/favicon.svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(data)
}
