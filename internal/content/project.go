package content

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// WriteUpKind describes how a project's write-up link was resolved.
type WriteUpKind string

const (
	WriteUpNone   WriteUpKind = ""
	WriteUpSeries WriteUpKind = "series"
	WriteUpPost   WriteUpKind = "post"
)

// Project is a portfolio project shown on /projects and the home page.
type Project struct {
	Slug        string   `yaml:"slug"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Stack       []string `yaml:"stack"`
	Repo        string   `yaml:"repo"`
	Demo        string   `yaml:"demo"`
	Image       string   `yaml:"image"`
	Featured    bool     `yaml:"featured"`

	// Write-up link derived from posts by LinkProjects. Project cards link to
	// WriteUpURL when it is set; nothing in the catalogue stores it.
	WriteUpURL  string      `yaml:"-"`
	WriteUpKind WriteUpKind `yaml:"-"`
}

type projectsFile struct {
	Projects []Project `yaml:"projects"`
}

// ChunkProjects groups projects into rows of at most n for the projects
// page grid, so a divider can be rendered between rows.
func ChunkProjects(ps []Project, n int) [][]Project {
	if n <= 0 {
		n = 1
	}
	var rows [][]Project
	for len(ps) > 0 {
		if len(ps) < n {
			n = len(ps)
		}
		rows = append(rows, ps[:n])
		ps = ps[n:]
	}
	return rows
}

// LoadProjects reads and validates projects.yaml from the content root.
func LoadProjects(root fs.FS) ([]Project, error) {
	data, err := fs.ReadFile(root, "projects.yaml")
	if err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}
	var pf projectsFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&pf); err != nil {
		return nil, fmt.Errorf("projects.yaml: %w", err)
	}

	seen := make(map[string]int)
	var errs []error
	for i, p := range pf.Projects {
		label := fmt.Sprintf("project %d", i+1)
		if p.Title != "" {
			label += fmt.Sprintf(" (%q)", p.Title)
		}
		if strings.TrimSpace(p.Title) == "" {
			errs = append(errs, fmt.Errorf("projects.yaml: %s: %s", label, fieldError("title", "required")))
		}
		switch {
		case p.Slug == "":
			errs = append(errs, fmt.Errorf("projects.yaml: %s: %s", label, fieldError("slug", "required")))
		case !slugRE.MatchString(p.Slug):
			errs = append(errs, fmt.Errorf("projects.yaml: %s: %s", label, fieldError("slug", fmt.Sprintf("invalid slug %q", p.Slug))))
		default:
			if prev, dup := seen[p.Slug]; dup {
				errs = append(errs, fmt.Errorf("projects.yaml: %s: %s", label,
					fieldError("slug", fmt.Sprintf("duplicate %q (also used by project %d)", p.Slug, prev))))
				continue
			}
			seen[p.Slug] = i + 1
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return pf.Projects, nil
}

// FindProject returns the catalogue entry with the given slug.
func FindProject(ps []Project, slug string) (Project, bool) {
	for _, p := range ps {
		if p.Slug == slug {
			return p, true
		}
	}
	return Project{}, false
}

// LinkProjects validates every post's project reference against the catalogue
// and fills each project's derived write-up link. It is the second load phase:
// Load knows only posts, LinkProjects joins them to projects.yaml.
func LinkProjects(idx *Index, ps []Project) ([]Project, error) {
	known := make(map[string]bool, len(ps))
	for _, p := range ps {
		known[p.Slug] = true
	}

	if idx != nil {
		var errs []error
		for _, p := range idx.corpus {
			if p.Project == "" || known[p.Project] {
				continue
			}
			errs = append(errs, fmt.Errorf("%s: %s", p.sourcePath,
				fieldError("project", fmt.Sprintf("unknown project %q", p.Project))))
		}
		if len(errs) > 0 {
			return nil, errors.Join(errs...)
		}
	}

	for i := range ps {
		ps[i].WriteUpURL, ps[i].WriteUpKind = resolveWriteUp(idx, ps[i].Slug)
	}
	return ps, nil
}

// resolveWriteUp applies the canonical rule: the series index of the newest
// series containing the project, else the newest standalone post, else no link.
func resolveWriteUp(idx *Index, slug string) (string, WriteUpKind) {
	if idx == nil || slug == "" {
		return "", WriteUpNone
	}

	bestSeries := ""
	var bestDate time.Time
	for _, name := range idx.SeriesNames() {
		parts, ok := idx.Series(name)
		// Load rejects a series whose parts disagree, so the first part
		// speaks for all of them.
		if !ok || parts[0].Project != slug {
			continue
		}
		newest := parts[0].Date
		for _, p := range parts[1:] {
			if p.Date.After(newest) {
				newest = p.Date
			}
		}
		if bestSeries == "" || newest.After(bestDate) || (newest.Equal(bestDate) && name < bestSeries) {
			bestSeries = name
			bestDate = newest
		}
	}
	if bestSeries != "" {
		return "/blog/series/" + bestSeries, WriteUpSeries
	}

	for _, p := range idx.posts {
		if p.Project == slug && p.Series == "" {
			return p.URL(), WriteUpPost
		}
	}
	return "", WriteUpNone
}
