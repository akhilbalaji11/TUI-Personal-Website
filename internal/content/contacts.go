package content

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ContactLink struct {
	Label string `yaml:"label"`
	Value string `yaml:"value"`
	URL   string `yaml:"url"`
}

type Contacts struct {
	Links []*ContactLink `yaml:"links"`
}

func LoadContacts(path string) (*Contacts, error) {
	if path == "" {
		path = "content/contacts.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read contacts: %w", err)
	}

	var contacts Contacts
	if err := yaml.Unmarshal(data, &contacts); err != nil {
		return nil, fmt.Errorf("failed to parse contacts: %w", err)
	}

	return &contacts, nil
}
