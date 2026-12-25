package storeyaml

import (
	"fmt"

	"anysub/app"
)

const buildsName = "builds.yaml"

type buildEntry struct {
	Sources  []string        `yaml:"sources,flow"`
	Scenario string          `yaml:"scenario,omitempty"`
	Output   string          `yaml:"output"`
	Validate *bool           `yaml:"validate"`
	Selected *selectionEntry `yaml:"selected,omitempty"`
}

type selectionEntry struct {
	Tag    string `yaml:"tag"`
	Server string `yaml:"server,omitempty"`
	Port   uint16 `yaml:"port,omitempty"`
	Source string `yaml:"source,omitempty"`
}

// Builds reads builds.yaml.
func (s *Store) Builds() (map[string]app.BuildSpec, error) {
	var file map[string]buildEntry
	if err := s.readYAML(buildsName, &file); err != nil {
		return nil, err
	}
	builds := make(map[string]app.BuildSpec, len(file))
	for name, entry := range file {
		if err := app.CheckName(name); err != nil {
			return nil, fmt.Errorf("%s: %w", buildsName, err)
		}
		build := app.BuildSpec{
			Sources:  entry.Sources,
			Scenario: entry.Scenario,
			Output:   entry.Output,
			Validate: entry.Validate == nil || *entry.Validate,
		}
		if selected := entry.Selected; selected != nil {
			build.Selected = &app.Selection{
				Tag:    selected.Tag,
				Server: selected.Server,
				Port:   selected.Port,
				Source: selected.Source,
			}
		}
		builds[name] = build
	}
	return builds, nil
}

// SaveBuilds replaces builds.yaml.
func (s *Store) SaveBuilds(builds map[string]app.BuildSpec) error {
	file := make(map[string]buildEntry, len(builds))
	for name, build := range builds {
		entry := buildEntry{
			Sources:  build.Sources,
			Scenario: build.Scenario,
			Output:   build.Output,
			Validate: &build.Validate,
		}
		if selected := build.Selected; selected != nil {
			entry.Selected = &selectionEntry{
				Tag:    selected.Tag,
				Server: selected.Server,
				Port:   selected.Port,
				Source: selected.Source,
			}
		}
		file[name] = entry
	}
	return s.writeYAML(buildsName, file)
}
