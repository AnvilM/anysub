package main

import (
	"errors"
	"time"

	"anysub/adapters/storeyaml"
)

// PreferencesService exposes desktop.yaml.
type PreferencesService struct {
	h     *holder
	shell *shell
}

// Preferences are the preferences of the desktop client.
type Preferences struct {
	Theme        string `json:"theme"`
	Language     string `json:"language"`
	Build        string `json:"build"`
	CloseToTray  bool   `json:"closeToTray"`
	TestURL      string `json:"testUrl"`
	TestTimeout  string `json:"testTimeout"`
	TUNConfirmed bool   `json:"tunConfirmed"`
}

// Get returns the preferences.
func (s *PreferencesService) Get() (Preferences, error) {
	p, err := s.h.prefs()
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{
		Theme:        p.Theme,
		Language:     p.Language,
		Build:        p.Build,
		CloseToTray:  p.CloseToTray,
		TestURL:      p.TestURL,
		TestTimeout:  p.TestTimeout.String(),
		TUNConfirmed: p.TUNConfirmed,
	}, nil
}

func (s *PreferencesService) edit(change func(*storeyaml.DesktopPrefs)) error {
	s.h.mutation.Lock()
	defer s.h.mutation.Unlock()
	return s.h.editPrefs(change)
}

// SetTheme stores the theme: system, light or dark.
func (s *PreferencesService) SetTheme(theme string) error {
	return s.edit(func(p *storeyaml.DesktopPrefs) { p.Theme = theme })
}

// SetLanguage stores the language of the interface: ru or en.
func (s *PreferencesService) SetLanguage(language string) error {
	return s.edit(func(p *storeyaml.DesktopPrefs) { p.Language = language })
}

// SetCloseToTray stores and applies the setting.
func (s *PreferencesService) SetCloseToTray(enabled bool) error {
	if err := s.edit(func(p *storeyaml.DesktopPrefs) { p.CloseToTray = enabled }); err != nil {
		return err
	}
	s.shell.setTray(enabled)
	return nil
}

// SaveTest stores the settings of the latency test.
func (s *PreferencesService) SaveTest(url, timeout string) error {
	limit, err := time.ParseDuration(timeout)
	if err != nil {
		return errors.New("time limit: use a duration such as 5s")
	}
	return s.edit(func(p *storeyaml.DesktopPrefs) { p.TestURL, p.TestTimeout = url, limit })
}

// ConfirmTUN records that the notice about TUN was accepted.
func (s *PreferencesService) ConfirmTUN() error {
	return s.edit(func(p *storeyaml.DesktopPrefs) { p.TUNConfirmed = true })
}
