package content

import (
	"fmt"
	"io/fs"

	"gopkg.in/yaml.v3"
)

// Project is a portfolio project shown on /projects and the home page.
type Project struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Stack       []string `yaml:"stack"`
	Repo        string   `yaml:"repo"`
	Demo        string   `yaml:"demo"`
	Image       string   `yaml:"image"`
	Featured    bool     `yaml:"featured"`
	Series      string   `yaml:"series"` // optional blog series with the project write-up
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
	if err := yaml.Unmarshal(data, &pf); err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}
	for _, p := range pf.Projects {
		if p.Title == "" {
			return nil, fmt.Errorf("load projects: project without title")
		}
	}
	return pf.Projects, nil
}
