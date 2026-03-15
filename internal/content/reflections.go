package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Writing struct {
	Title   string `yaml:"title"`
	Date    string `yaml:"date"`
	Excerpt string `yaml:"excerpt"`
	URL     string `yaml:"url"`
}

type Reflections struct {
	Writings []*Writing `yaml:"writings"`
}

func LoadReflections(path string) (*Reflections, error) {
	if path == "" {
		path = "content/reflections.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read reflections: %w", err)
	}

	var reflections Reflections
	if err := yaml.Unmarshal(data, &reflections); err != nil {
		return nil, fmt.Errorf("failed to parse reflections: %w", err)
	}

	return &reflections, nil
}
