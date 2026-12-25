package storeyaml

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

const desktopName = "desktop.yaml"

// Values of DesktopPrefs.Theme.
const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// DesktopPrefs are the preferences of the desktop client, with defaults applied.
type DesktopPrefs struct {
	Theme        string
	Build        string // chosen last; empty = none
	CloseToTray  bool
	TestURL      string // empty = the default of the latency test
	TestTimeout  time.Duration
	TUNConfirmed bool
}

type desktopFile struct {
	Theme        string `yaml:"theme,omitempty"`
	Build        string `yaml:"build,omitempty"`
	CloseToTray  bool   `yaml:"close_to_tray"`
	TestURL      string `yaml:"test_url,omitempty"`
	TestTimeout  string `yaml:"test_timeout,omitempty"`
	TUNConfirmed bool   `yaml:"tun_confirmed"`
}

// Desktop reads desktop.yaml.
func (s *Store) Desktop() (DesktopPrefs, error) {
	var file desktopFile
	if err := s.readYAML(desktopName, &file); err != nil {
		return DesktopPrefs{}, err
	}
	prefs := DesktopPrefs{
		Theme:        ThemeSystem,
		Build:        file.Build,
		CloseToTray:  file.CloseToTray,
		TestURL:      file.TestURL,
		TestTimeout:  5 * time.Second,
		TUNConfirmed: file.TUNConfirmed,
	}
	setText(&prefs.Theme, file.Theme)
	if err := setDuration(&prefs.TestTimeout, desktopName, "test_timeout", file.TestTimeout); err != nil {
		return DesktopPrefs{}, err
	}
	if err := checkPrefs(prefs); err != nil {
		return DesktopPrefs{}, fmt.Errorf("%s: %w", desktopName, err)
	}
	return prefs, nil
}

// SaveDesktop replaces desktop.yaml.
func (s *Store) SaveDesktop(prefs DesktopPrefs) error {
	if err := checkPrefs(prefs); err != nil {
		return err
	}
	return s.writeYAML(desktopName, desktopFile{
		Theme:        prefs.Theme,
		Build:        prefs.Build,
		CloseToTray:  prefs.CloseToTray,
		TestURL:      prefs.TestURL,
		TestTimeout:  prefs.TestTimeout.String(),
		TUNConfirmed: prefs.TUNConfirmed,
	})
}

// checkPrefs refuses values the client cannot use. No error repeats the URL,
// which may hold a secret.
func checkPrefs(prefs DesktopPrefs) error {
	switch prefs.Theme {
	case ThemeSystem, ThemeLight, ThemeDark:
	default:
		return errors.New("theme must be system, light or dark")
	}
	if prefs.TestTimeout <= 0 {
		return errors.New("the test timeout must be positive")
	}
	if prefs.TestURL != "" {
		parsed, err := url.Parse(prefs.TestURL)
		if err != nil || parsed.Host == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
			return errors.New("the test URL must be an http or https URL")
		}
	}
	return nil
}
