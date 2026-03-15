package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	URL         string   `yaml:"url"`
	Tags        []string `yaml:"tags,omitempty"`
}

type Creations struct {
	Projects []*Project `yaml:"projects"`
}

func LoadCreations(path string) (*Creations, error) {
	if path == "" {
		path = "content/creations.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read creations: %w", err)
	}

	var creations Creations
	if err := yaml.Unmarshal(data, &creations); err != nil {
		return nil, fmt.Errorf("failed to parse creations: %w", err)
	}

	return &creations, nil
}
