package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/clients/desktop/platform"
)

// Settings manages the program settings and the preferences.
type Settings struct {
	base *base
}

// Get returns the effective settings.
func (s *Settings) Get() (SettingsData, error) {
	a, err := s.base.open()
	if err != nil {
		return SettingsData{}, err
	}
	settings, err := a.Settings()
	if err != nil {
		return SettingsData{}, err
	}
	return SettingsData{
		HTTPTimeoutMs:   settings.HTTP.Timeout.Milliseconds(),
		UserAgent:       settings.HTTP.UserAgent,
		FollowRedirects: settings.HTTP.FollowRedirects,
		Gzip:            settings.HTTP.Gzip,
		DNSTimeoutMs:    settings.DNS.Timeout.Milliseconds(),
		DoH:             notNil(settings.DNS.DoH),
		SingBox:         settings.Engines.SingBox,
		Xray:            settings.Engines.Xray,
	}, nil
}

// Save stores the settings.
func (s *Settings) Save(data SettingsData) error {
	return s.base.mutate(changedSettings, func(a *app.App) error {
		return a.SaveSettings(app.Settings{
			HTTP: app.HTTPSettings{
				Timeout:         time.Duration(data.HTTPTimeoutMs) * time.Millisecond,
				UserAgent:       data.UserAgent,
				FollowRedirects: data.FollowRedirects,
				Gzip:            data.Gzip,
			},
			DNS: app.DNSSettings{
				Timeout: time.Duration(data.DNSTimeoutMs) * time.Millisecond,
				DoH:     data.DoH,
			},
			Engines: app.EngineSettings{SingBox: data.SingBox, Xray: data.Xray},
		})
	})
}

// Engines returns the state of the engines.
func (s *Settings) Engines(ctx context.Context) ([]EngineStatus, error) {
	a, err := s.base.open()
	if err != nil {
		return nil, err
	}
	list := []EngineStatus{}
	for _, info := range a.EngineInfo(ctx) {
		list = append(list, EngineStatus{
			Target: string(info.Target), Found: info.Found,
			Version: info.Version, Error: errorText(info.Err),
		})
	}
	return list, nil
}

// Prefs returns the preferences.
func (s *Settings) Prefs() (Prefs, error) {
	prefs, err := s.base.store().Desktop()
	if err != nil {
		return Prefs{}, err
	}
	return Prefs{
		Theme: prefs.Theme, Build: prefs.Build, CloseToTray: prefs.CloseToTray,
		TestURL: prefs.TestURL, TestTimeoutMs: prefs.TestTimeout.Milliseconds(),
		TUNConfirmed: prefs.TUNConfirmed,
	}, nil
}

// SavePrefs stores the preferences.
func (s *Settings) SavePrefs(prefs Prefs) error {
	s.base.mutex.Lock()
	defer s.base.mutex.Unlock()
	err := s.base.store().SaveDesktop(storeyaml.DesktopPrefs{
		Theme: prefs.Theme, Build: prefs.Build, CloseToTray: prefs.CloseToTray,
		TestURL: prefs.TestURL, TestTimeout: time.Duration(prefs.TestTimeoutMs) * time.Millisecond,
		TUNConfirmed: prefs.TUNConfirmed,
	})
	if err != nil {
		return err
	}
	emit(EventDataChanged, changedSettings)
	return nil
}

// BrowseEngine asks for the binary of an engine; empty = cancelled.
func (s *Settings) BrowseEngine(target string) (string, error) {
	if target != "sing-box" && target != "xray" {
		return "", errors.New("unknown engine")
	}
	return application.Get().Dialog.OpenFile().
		SetTitle("Select the " + target + " binary").
		CanChooseFiles(true).
		PromptForSingleSelection()
}

// OpenConfigDir shows the configuration directory in the file manager.
func (s *Settings) OpenConfigDir() error {
	if err := os.MkdirAll(s.base.dir, 0o700); err != nil {
		return fmt.Errorf("create the configuration directory: %w", err)
	}
	return application.Get().Env.OpenFileManager(s.base.dir, false)
}

// Platform describes where the application runs.
func (s *Settings) Platform() PlatformInfo {
	return PlatformInfo{OS: runtime.GOOS, ConfigDir: s.base.dir}
}

// RestartElevated starts the application as administrator and quits.
func (s *Settings) RestartElevated() error {
	if err := platform.RestartElevated(); err != nil {
		return err
	}
	go application.Get().Quit()
	return nil
}

// CloseToTray reports whether closing the window keeps the application running.
// It is a method of Services, so that it is not bound to the frontend.
func (s *Services) CloseToTray() bool {
	prefs, err := s.Settings.base.store().Desktop()
	return err == nil && prefs.CloseToTray
}
