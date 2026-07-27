package content

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"
)

// Type identifies the kind of blog post.
type Type string

const (
	TypeDeepDive Type = "deepdive"
	TypeProject  Type = "project"
	TypeNow      Type = "now"
)

// Valid reports whether t is a known post type.
func (t Type) Valid() bool {
	switch t {
	case TypeDeepDive, TypeProject, TypeNow:
		return true
	}
	return false
}

func (t Type) String() string { return string(t) }

// Post is a single parsed blog post.
type Post struct {
	Title      string
	Date       time.Time
	Type       Type
	Slug       string
	Summary    string
	Tags       []string
	Series     string
	SeriesPart int
	Draft      bool
	Body       template.HTML
}

// URL returns the canonical path for the post.
func (p Post) URL() string { return "/blog/" + p.Type.String() + "/" + p.Slug }

// SeriesURL returns the path of the series index the post belongs to.
func (p Post) SeriesURL() string { return "/blog/series/" + p.Series }

type frontmatter struct {
	Title      string    `yaml:"title"`
	Date       time.Time `yaml:"date"`
	Type       string    `yaml:"type"`
	Slug       string    `yaml:"slug"`
	Summary    string    `yaml:"summary"`
	Tags       []string  `yaml:"tags"`
	Series     string    `yaml:"series"`
	SeriesPart int       `yaml:"seriesPart"`
	Draft      bool      `yaml:"draft"`
}

var filenameRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-([a-z0-9-]+)\.md$`)

// ParsePost parses a markdown file with YAML frontmatter into a Post.
// filename is the base name of the file, used to derive the default slug.
func ParsePost(filename string, data []byte) (Post, error) {
	m := filenameRE.FindStringSubmatch(filename)
	if m == nil {
		return Post{}, fmt.Errorf("filename %q does not match YYYY-MM-DD-slug.md", filename)
	}
	defaultSlug := m[1]

	meta, body, err := splitFrontmatter(data)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", filename, err)
	}

	var fm frontmatter
	if err := yaml.Unmarshal(meta, &fm); err != nil {
		return Post{}, fmt.Errorf("%s: invalid frontmatter: %w", filename, err)
	}

	p := Post{
		Title:      fm.Title,
		Date:       fm.Date,
		Type:       Type(fm.Type),
		Slug:       fm.Slug,
		Summary:    fm.Summary,
		Tags:       fm.Tags,
		Series:     fm.Series,
		SeriesPart: fm.SeriesPart,
		Draft:      fm.Draft,
	}
	if p.Slug == "" {
		p.Slug = defaultSlug
	}

	if err := p.validate(); err != nil {
		return Post{}, fmt.Errorf("%s: %w", filename, err)
	}

	html, err := toHTML(body)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", filename, err)
	}
	p.Body = html
	return p, nil
}

func (p Post) validate() error {
	if p.Title == "" {
		return errors.New("missing title")
	}
	if p.Date.IsZero() {
		return errors.New("missing date")
	}
	if !p.Type.Valid() {
		return fmt.Errorf("unknown type %q", p.Type)
	}
	if p.Series != "" && p.SeriesPart <= 0 {
		return errors.New("series requires a positive seriesPart")
	}
	if p.Series != "" && p.Type != TypeProject {
		return errors.New("series is only allowed on project posts")
	}
	return nil
}

// splitFrontmatter splits a file into its YAML frontmatter and markdown body.
// The file must start with a "---" line, followed by YAML, followed by a
// closing "---" line.
func splitFrontmatter(data []byte) (meta, body []byte, err error) {
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, nil, errors.New("missing opening frontmatter delimiter")
	}
	rest := data[len("---\n"):]
	end := bytes.Index(rest, []byte("\n---\n"))
	if end < 0 {
		return nil, nil, errors.New("missing closing frontmatter delimiter")
	}
	return rest[:end], rest[end+len("\n---\n"):], nil
}
