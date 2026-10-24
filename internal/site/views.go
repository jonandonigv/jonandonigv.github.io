package site

import "github.com/jonandonigv/portfolio-site/internal/content"

// Page is the shared base embedded in every full-page view model. Its fields
// promote, so templates keep using .Title, .Description, .OGType, .Canonical
// and .NoIndex.
type Page struct {
	Title       string
	Description string
	OGType      string
	Canonical   string
	NoIndex     bool
}

// ProjectCard is a catalogue project rendered as a card. Level is the heading
// level the surrounding page requires: h2 directly under a page h1, h3 inside a
// home column under its section h2. Anchor adds the /projects#<slug> target.
type ProjectCard struct {
	content.Project
	Level  int
	Anchor bool
}

// ProjectCards wraps catalogue projects as cards for one page context.
func ProjectCards(projects []content.Project, level int, anchor bool) []ProjectCard {
	cards := make([]ProjectCard, 0, len(projects))
	for _, p := range projects {
		cards = append(cards, ProjectCard{Project: p, Level: level, Anchor: anchor})
	}
	return cards
}

// HomePage is the home composition: featured projects, recent posts and the
// newest essays.
type HomePage struct {
	Page
	Featured []ProjectCard
	Recent   []content.Post
	Essays   []content.Post
}

// BlogListPage drives both the full blog list and its htmx fragment so the two
// render identically.
type BlogListPage struct {
	Page
	Posts      []content.Post
	Filter     string
	FilterName string // visible chip label, also the sr-only list heading
	Status     string // "Showing N posts", announced from the persistent region
	HX         bool   // true only in an htmx fragment response; emits autofocus
}

// PostPage is a single post, with optional series navigation.
type PostPage struct {
	Page
	Post    content.Post
	Nav     *seriesNav
	Project *content.Project // set when the post links to a showcase project
}

// SeriesPage is the ordered index of a series.
type SeriesPage struct {
	Page
	Name  string
	Parts []content.Post
}

// ProjectsPage is the showcase grid, grouped into rows so dividers can be
// rendered between them.
type ProjectsPage struct {
	Page
	Rows [][]ProjectCard
}

// NowPage is the latest NOW post.
type NowPage struct {
	Page
	Post content.Post
}

// ContactPage is the static contact page.
type ContactPage struct {
	Page
}

// NotFoundPage is the styled 404.
type NotFoundPage struct {
	Page
}
