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

// SaveTemplate replaces a file inside templates/.
func (s *Store) SaveTemplate(path string, data []byte) error {
	if err := app.CheckTemplatePath(path); err != nil {
		return err
	}
	return s.writeInDir(filepath.FromSlash(path), data)
}

// DeleteTemplate removes a file inside templates/.
func (s *Store) DeleteTemplate(path string) error {
	if err := app.CheckTemplatePath(path); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.dir, filepath.FromSlash(path))); err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	return nil
}
