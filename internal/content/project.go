package content

import (
	"fmt"
	"os"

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

// LoadProjects reads and validates a projects.yaml file.
func LoadProjects(path string) ([]Project, error) {
	data, err := os.ReadFile(path)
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
