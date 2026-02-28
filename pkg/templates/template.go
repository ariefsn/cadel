package templates

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type templateConfig struct {
	Subject  string `json:"subject"`
	Template string `json:"template"`
}

// Template holds the resolved template data including its file content.
type Template struct {
	Name    string
	Subject string
	Content string
}

// Manager reads templates from a directory on disk.
type Manager struct {
	dir     string
	configs map[string]templateConfig
}

// New creates a Manager by reading config.json from the given directory.
func New(dir string) (*Manager, error) {
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read template config: %w", err)
	}
	var configs map[string]templateConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return nil, fmt.Errorf("failed to parse template config: %w", err)
	}
	return &Manager{dir: dir, configs: configs}, nil
}

// Get returns the template with the given name, reading its content from disk.
func (m *Manager) Get(name string) (*Template, error) {
	cfg, ok := m.configs[name]
	if !ok {
		return nil, fmt.Errorf("template %q not found", name)
	}
	content, err := os.ReadFile(filepath.Join(m.dir, cfg.Template))
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %q: %w", cfg.Template, err)
	}
	return &Template{
		Name:    name,
		Subject: cfg.Subject,
		Content: string(content),
	}, nil
}

// List returns all configured templates with their content.
func (m *Manager) List() ([]*Template, error) {
	result := make([]*Template, 0, len(m.configs))
	for name := range m.configs {
		t, err := m.Get(name)
		if err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, nil
}
