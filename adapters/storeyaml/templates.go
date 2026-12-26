package storeyaml

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"anysub/app"
)

const templatesDir = "templates"

// Template reads a template file.
func (s *Store) Template(path string) ([]byte, error) {
	data, err := os.ReadFile(s.resolve(path))
	if err != nil {
		return nil, fmt.Errorf("read template: %w", err)
	}
	return data, nil
}

// Templates returns the .json files inside templates/, sorted.
func (s *Store) Templates() ([]string, error) {
	var paths []string
	root := filepath.Join(s.dir, templatesDir)
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(s.dir, file)
		if err != nil {
			return err
		}
		if path := filepath.ToSlash(relative); app.CheckTemplatePath(path) == nil {
			paths = append(paths, path)
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	slices.Sort(paths)
	return paths, nil
}
