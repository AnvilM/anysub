package proc

import (
	"fmt"
	"os"
	"path/filepath"
)

// configName is the name of a temporary config. Xray needs the .json extension.
const configName = "config.json"

// writeTempConfig writes a config into a new temporary directory. cleanup
// removes the directory.
//
// INV ENG-1: the file has mode 0600 and lives until cleanup is called.
func writeTempConfig(config []byte) (path string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "anysub-*")
	if err != nil {
		return "", nil, fmt.Errorf("create a temporary directory: %w", err)
	}
	cleanup = func() {
		// Nothing can be done about a failure here.
		os.RemoveAll(dir)
	}
	path = filepath.Join(dir, configName)
	if err := os.WriteFile(path, config, 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write the temporary config: %w", err)
	}
	return path, cleanup, nil
}
