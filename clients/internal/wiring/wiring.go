package wiring

import (
	"fmt"
	"os"
	"path/filepath"

	"anysub/adapters/dns"
	"anysub/adapters/httpfetch"
	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/engines/execsingbox"
	"anysub/engines/execxray"
)

// Dir returns override, or <os.UserConfigDir>/anysub.
func Dir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no configuration directory, set --config-dir: %w", err)
	}
	return filepath.Join(base, "anysub"), nil
}

// Open wires the use cases to the adapters and the available engines. The
// settings are read once, so a change applies to the next App.
func Open(dir string) (*app.App, *storeyaml.Store, error) {
	store := storeyaml.New(dir)
	settings, err := store.Settings()
	if err != nil {
		return nil, nil, err
	}
	return &app.App{
		Store:    store,
		Fetcher:  httpfetch.New(settings.HTTP),
		Resolver: dns.New(settings.DNS),
		Engines:  engines(settings.Engines, dir),
	}, store, nil
}

// engines returns the engines whose binary exists. They work in the
// configuration directory, or in the current one if that does not exist.
func engines(settings app.EngineSettings, configDir string) []app.Engine {
	workDir := ""
	if info, err := os.Stat(configDir); err == nil && info.IsDir() {
		workDir = configDir
	}
	var found []app.Engine
	// A binary that cannot be found only makes its engine unavailable.
	if engine, err := execsingbox.New(settings.SingBox, workDir); err == nil {
		found = append(found, engine)
	}
	if engine, err := execxray.New(settings.Xray, workDir); err == nil {
		found = append(found, engine)
	}
	return found
}
