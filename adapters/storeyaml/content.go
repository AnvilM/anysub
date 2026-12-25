package storeyaml

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"anysub/app"
)

const contentDir = "subscriptions"

// contentName is the file of the content of a source, relative to the
// configuration directory.
func contentName(source string) (string, error) {
	if err := app.CheckName(source); err != nil {
		return "", fmt.Errorf("source: %w", err)
	}
	return filepath.Join(contentDir, source), nil
}

// Content reads the stored content of a source.
func (s *Store) Content(source string) ([]byte, error) {
	name, err := contentName(source)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("source %q has no stored content, update it first", source)
	}
	if err != nil {
		return nil, fmt.Errorf("read content of source %q: %w", source, err)
	}
	return data, nil
}

// SaveContent replaces the stored content of a source.
func (s *Store) SaveContent(source string, data []byte) error {
	name, err := contentName(source)
	if err != nil {
		return err
	}
	return s.writeInDir(name, data)
}

// DeleteContent removes the stored content of a source, if there is any.
func (s *Store) DeleteContent(source string) error {
	name, err := contentName(source)
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(s.dir, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete content of source %q: %w", source, err)
	}
	return nil
}
