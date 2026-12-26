package storeyaml

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// dirMode is the mode of the directories of the configuration directory.
const dirMode = 0o700

// writeFile replaces a file atomically. The new file has mode 0600.
//
// INV ADP-2: a temporary file in the same directory, then rename. os.CreateTemp
// creates it with mode 0600.
func writeFile(path string, data []byte) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".anysub-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// Close fails if the file is already closed, which is harmless.
			file.Close()
			os.Remove(file.Name())
		}
	}()
	if _, err = file.Write(data); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// writeInDir writes a file of the configuration directory, creating the
// missing directories.
func (s *Store) writeInDir(name string, data []byte) error {
	path := filepath.Join(s.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	if err := writeFile(path, data); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}

// writeYAML writes a value as YAML. Keys of maps come out sorted.
func (s *Store) writeYAML(name string, value any) error {
	data, err := encodeYAML(name, value)
	if err != nil {
		return err
	}
	return s.writeInDir(name, data)
}

// encodeYAML encodes one YAML document.
func encodeYAML(name string, value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("encode %s: %w", name, err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("encode %s: %w", name, err)
	}
	return buffer.Bytes(), nil
}

// WriteResult replaces a result file. Its directory must exist.
func (s *Store) WriteResult(path string, data []byte) error {
	if err := writeFile(s.resolve(path), data); err != nil {
		return fmt.Errorf("write result: %w", err)
	}
	return nil
}

// ReadResult reads a result file.
func (s *Store) ReadResult(path string) ([]byte, error) {
	data, err := os.ReadFile(s.resolve(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("the result file does not exist, build first")
	}
	if err != nil {
		return nil, fmt.Errorf("read result: %w", err)
	}
	return data, nil
}
