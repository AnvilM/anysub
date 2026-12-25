package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"anysub/core"
)

// EngineInfo tells whether the engine of a target is available.
type EngineInfo struct {
	Target  core.Target
	Found   bool
	Version string
	Err     error // the binary is found, but its version cannot be read
}

// Settings returns the settings as they are edited: with defaults applied and
// engine paths as written.
func (a *App) Settings() (Settings, error) {
	return a.Store.EditableSettings()
}

// SaveSettings checks and stores the settings.
func (a *App) SaveSettings(s Settings) error {
	if s.HTTP.Timeout <= 0 || s.DNS.Timeout <= 0 {
		return errors.New("a timeout must be positive")
	}
	if len(s.DNS.DoH) == 0 {
		return errors.New("at least one DNS over HTTPS endpoint is needed")
	}
	for i, endpoint := range s.DNS.DoH {
		// The error does not repeat the endpoint, which may hold a secret.
		if parsed, err := url.Parse(endpoint); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return fmt.Errorf("DNS over HTTPS endpoint %d is not an https URL", i+1)
		}
	}
	if s.Engines.SingBox == "" || s.Engines.Xray == "" {
		return errors.New("the path of an engine must not be empty")
	}
	return a.Store.SaveSettings(s)
}

// EngineInfo describes the engine of every target that can have one.
func (a *App) EngineInfo(ctx context.Context) []EngineInfo {
	var list []EngineInfo
	for _, target := range []core.Target{core.TargetSingBox, core.TargetXray} {
		info := EngineInfo{Target: target}
		if engine := a.engine(target); engine != nil {
			info.Found = true
			info.Version, info.Err = engine.Version(ctx)
		}
		list = append(list, info)
	}
	return list
}
