package storeyaml

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v3"

	"anysub/app"
)

// Store is the configuration directory.
type Store struct {
	dir string
}

var _ app.Store = (*Store)(nil)

// New returns the store of the directory, which need not exist yet.
func New(dir string) *Store {
	return &Store{dir: dir}
}

// resolve makes a relative path relative to the configuration directory.
func (s *Store) resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.dir, path)
}

// Template reads a template file.
func (s *Store) Template(path string) ([]byte, error) {
	data, err := os.ReadFile(s.resolve(path))
	if err != nil {
		return nil, fmt.Errorf("read template: %w", err)
	}
	return data, nil
}

// readYAML decodes a file of the directory into a value. A missing or empty
// file leaves the value as it is.
func (s *Store) readYAML(name string, into any) error {
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	return decodeYAML(name, data, into)
}

// decodeYAML decodes one YAML document.
//
// INV ADP-1: unknown fields are an error.
func decodeYAML(name string, data []byte, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	switch err := decoder.Decode(into); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return yamlError(name, err)
	}
	var extra yaml.Node
	switch err := decoder.Decode(&extra); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return yamlError(name, err)
	}
	return fmt.Errorf("%s: more than one YAML document", name)
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// yamlError keeps only the file and line of a decoder error: its text may quote
// secrets of the file.
func yamlError(name string, err error) error {
	message := err.Error()
	var typeError *yaml.TypeError
	if errors.As(err, &typeError) && len(typeError.Errors) > 0 {
		message = typeError.Errors[0]
	}
	if match := yamlLine.FindStringSubmatch(message); match != nil {
		return fmt.Errorf("%s: line %s: invalid YAML, unknown field or wrong type", name, match[1])
	}
	return fmt.Errorf("%s: invalid YAML, unknown field or wrong type", name)
}
