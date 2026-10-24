package content

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"path"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Type identifies the kind of blog post.
type Type string

const (
	TypeDeepDive Type = "deepdive"
	TypeEssay    Type = "essay"
	TypeProject  Type = "project"
	TypeNow      Type = "now"
)

// Valid reports whether t is a known post type.
func (t Type) Valid() bool {
	switch t {
	case TypeDeepDive, TypeEssay, TypeProject, TypeNow:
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
	Project    string
	Draft      bool
	Body       template.HTML

	// sourcePath is the content-relative path (e.g. blogs/essays/x.md) used
	// when an index-level rule, such as duplicate detection, has to name the
	// file. It is not rendered.
	sourcePath string
}

// URL returns the canonical path for the post.
func (p Post) URL() string { return "/blog/" + p.Type.String() + "/" + p.Slug }

// SeriesURL returns the path of the series index the post belongs to.
func (p Post) SeriesURL() string { return "/blog/series/" + p.Series }

type frontmatter struct {
	Title      string
	Date       time.Time
	Type       string
	Slug       string
	Summary    string
	Tags       []string
	Series     string
	SeriesPart int
	Project    string
	Draft      bool
}

// rawFrontmatter captures each key as a YAML node so typed values can be
// decoded with an error that names the field, rather than a bare yaml error.
type rawFrontmatter struct {
	Title      yaml.Node `yaml:"title"`
	Date       yaml.Node `yaml:"date"`
	Type       yaml.Node `yaml:"type"`
	Slug       yaml.Node `yaml:"slug"`
	Summary    yaml.Node `yaml:"summary"`
	Tags       yaml.Node `yaml:"tags"`
	Series     yaml.Node `yaml:"series"`
	SeriesPart yaml.Node `yaml:"seriesPart"`
	Project    yaml.Node `yaml:"project"`
	Draft      yaml.Node `yaml:"draft"`
}

func (r rawFrontmatter) decode() (frontmatter, error) {
	var fm frontmatter
	var err error
	if fm.Title, err = stringField(r.Title, "title"); err != nil {
		return fm, err
	}
	date, err := stringField(r.Date, "date")
	if err != nil {
		return fm, err
	}
	if date != "" {
		fm.Date, err = time.Parse(time.DateOnly, date)
		if err != nil {
			return fm, fieldError("date", fmt.Sprintf("invalid date %q (want YYYY-MM-DD)", date))
		}
	}
	if fm.Type, err = stringField(r.Type, "type"); err != nil {
		return fm, err
	}
	if fm.Slug, err = stringField(r.Slug, "slug"); err != nil {
		return fm, err
	}
	if fm.Summary, err = stringField(r.Summary, "summary"); err != nil {
		return fm, err
	}
	if fm.Series, err = stringField(r.Series, "series"); err != nil {
		return fm, err
	}
	if fm.Project, err = stringField(r.Project, "project"); err != nil {
		return fm, err
	}
	if r.Tags.Kind != 0 {
		if err := r.Tags.Decode(&fm.Tags); err != nil {
			return fm, fieldError("tags", fmt.Sprintf("invalid value: %v", err))
		}
	}
	if r.SeriesPart.Kind != 0 {
		if err := r.SeriesPart.Decode(&fm.SeriesPart); err != nil {
			return fm, fieldError("seriesPart", fmt.Sprintf("invalid value: %v", err))
		}
	}
	if r.Draft.Kind != 0 {
		if err := r.Draft.Decode(&fm.Draft); err != nil {
			return fm, fieldError("draft", fmt.Sprintf("invalid value: %v", err))
		}
	}
	return fm, nil
}

func stringField(n yaml.Node, field string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode {
		return "", fieldError(field, "must be a string")
	}
	return n.Value, nil
}

var (
	filenameRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-([a-z0-9-]+)\.md$`)
	slugRE     = regexp.MustCompile(`^[a-z0-9-]+$`)
)

// ParsePost parses a markdown file with YAML frontmatter into a Post.
// sourcePath is the content-relative path (e.g. blogs/essays/x.md); its base
// name provides the default slug and every error names it.
func ParsePost(sourcePath string, data []byte) (Post, error) {
	filename := path.Base(sourcePath)
	m := filenameRE.FindStringSubmatch(filename)
	if m == nil {
		return Post{}, fmt.Errorf("%s: filename %q does not match YYYY-MM-DD-slug.md", sourcePath, filename)
	}
	defaultSlug := m[1]

	meta, body, err := splitFrontmatter(data)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", sourcePath, err)
	}

	var raw rawFrontmatter
	dec := yaml.NewDecoder(bytes.NewReader(meta))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return Post{}, fmt.Errorf("%s: invalid frontmatter: %w", sourcePath, err)
	}
	fm, err := raw.decode()
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", sourcePath, err)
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
		Project:    fm.Project,
		Draft:      fm.Draft,
		sourcePath: sourcePath,
	}
	if p.Slug == "" {
		p.Slug = defaultSlug
	}

	if err := p.validate(); err != nil {
		return Post{}, fmt.Errorf("%s: %w", sourcePath, err)
	}

	html, err := toHTML(body)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", sourcePath, err)
	}
	p.Body = html
	return p, nil
}

func (p Post) validate() error {
	if strings.TrimSpace(p.Title) == "" {
		return fieldError("title", "required")
	}
	if p.Date.IsZero() {
		return fieldError("date", "required")
	}
	if p.Type == "" {
		return fieldError("type", "required")
	}
	if !p.Type.Valid() {
		return fieldError("type", fmt.Sprintf("unknown type %q", p.Type))
	}
	if strings.TrimSpace(p.Summary) == "" {
		return fieldError("summary", "required")
	}
	if !slugRE.MatchString(p.Slug) {
		return fieldError("slug", fmt.Sprintf("invalid slug %q", p.Slug))
	}
	if p.Series != "" && p.Type != TypeProject {
		return fieldError("series", fmt.Sprintf("only allowed on type %q", TypeProject))
	}
	if p.Series != "" && p.SeriesPart <= 0 {
		return fieldError("seriesPart", `required and must be positive with "series"`)
	}
	if p.Series == "" && p.SeriesPart != 0 {
		return fieldError("seriesPart", `only allowed with "series"`)
	}
	if p.Project != "" {
		if p.Type != TypeProject {
			return fieldError("project", fmt.Sprintf("only allowed on type %q", TypeProject))
		}
		if !slugRE.MatchString(p.Project) {
			return fieldError("project", fmt.Sprintf("invalid project slug %q", p.Project))
		}
	}
	return nil
}

func fieldError(field, msg string) error {
	return fmt.Errorf("field %q: %s", field, msg)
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
