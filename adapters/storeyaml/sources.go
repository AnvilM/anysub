package storeyaml

import (
	"fmt"
	"time"

	"anysub/app"
)

const sourcesName = "sources.yaml"

type sourceEntry struct {
	URL       string            `yaml:"url"`
	UserAgent string            `yaml:"user_agent,omitempty"`
	HWID      string            `yaml:"hwid,omitempty"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Updated   string            `yaml:"updated,omitempty"`
}

// Sources reads sources.yaml.
func (s *Store) Sources() (map[string]app.Source, error) {
	var file map[string]sourceEntry
	if err := s.readYAML(sourcesName, &file); err != nil {
		return nil, err
	}
	sources := make(map[string]app.Source, len(file))
	for name, entry := range file {
		if err := app.CheckName(name); err != nil {
			return nil, fmt.Errorf("%s: %w", sourcesName, err)
		}
		source := app.Source{
			URL:       entry.URL,
			UserAgent: entry.UserAgent,
			HWID:      entry.HWID,
			Headers:   entry.Headers,
		}
		if entry.Updated != "" {
			updated, err := time.Parse(time.RFC3339, entry.Updated)
			if err != nil {
				return nil, fmt.Errorf("%s: source %q: updated is not an RFC 3339 time", sourcesName, name)
			}
			source.Updated = updated.UTC()
		}
		sources[name] = source
	}
	return sources, nil
}

// SaveSources replaces sources.yaml.
func (s *Store) SaveSources(sources map[string]app.Source) error {
	file := make(map[string]sourceEntry, len(sources))
	for name, source := range sources {
		entry := sourceEntry{
			URL:       source.URL,
			UserAgent: source.UserAgent,
			HWID:      source.HWID,
			Headers:   source.Headers,
		}
		if !source.Updated.IsZero() {
			entry.Updated = source.Updated.UTC().Format(time.RFC3339)
		}
		file[name] = entry
	}
	return s.writeYAML(sourcesName, file)
}
