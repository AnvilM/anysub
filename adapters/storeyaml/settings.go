package storeyaml

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"anysub/app"
)

const settingsName = "settings.yaml"

type settingsFile struct {
	HTTP struct {
		Timeout         string `yaml:"timeout"`
		UserAgent       string `yaml:"user_agent"`
		FollowRedirects *bool  `yaml:"follow_redirects"`
		Gzip            *bool  `yaml:"gzip"`
	} `yaml:"http"`
	DNS struct {
		Timeout string   `yaml:"timeout"`
		DoH     []string `yaml:"doh"`
	} `yaml:"dns"`
	Engines struct {
		SingBox string `yaml:"sing-box"`
		Xray    string `yaml:"xray"`
	} `yaml:"engines"`
}

// defaultSettings are the values of the absent fields.
func defaultSettings() app.Settings {
	return app.Settings{
		HTTP: app.HTTPSettings{
			Timeout:         10 * time.Second,
			UserAgent:       "anysub/0.1",
			FollowRedirects: true,
			Gzip:            true,
		},
		DNS: app.DNSSettings{
			Timeout: 10 * time.Second,
			DoH:     []string{"https://8.8.8.8/resolve", "https://1.1.1.1/dns-query"},
		},
		Engines: app.EngineSettings{SingBox: "sing-box", Xray: "xray"},
	}
}

// Settings reads settings.yaml, applies the default of every absent field and
// resolves the engine paths.
func (s *Store) Settings() (app.Settings, error) {
	settings, err := s.EditableSettings()
	if err != nil {
		return app.Settings{}, err
	}
	for _, path := range []*string{&settings.Engines.SingBox, &settings.Engines.Xray} {
		resolved, err := s.enginePath(*path)
		if err != nil {
			return app.Settings{}, fmt.Errorf("%s: engines: %w", settingsName, err)
		}
		*path = resolved
	}
	return settings, nil
}

// EditableSettings reads settings.yaml and applies the default of every absent
// field.
func (s *Store) EditableSettings() (app.Settings, error) {
	var file settingsFile
	if err := s.readYAML(settingsName, &file); err != nil {
		return app.Settings{}, err
	}
	settings := defaultSettings()
	if err := setDuration(&settings.HTTP.Timeout, settingsName, "http.timeout", file.HTTP.Timeout); err != nil {
		return app.Settings{}, err
	}
	if err := setDuration(&settings.DNS.Timeout, settingsName, "dns.timeout", file.DNS.Timeout); err != nil {
		return app.Settings{}, err
	}
	setText(&settings.HTTP.UserAgent, file.HTTP.UserAgent)
	setText(&settings.Engines.SingBox, file.Engines.SingBox)
	setText(&settings.Engines.Xray, file.Engines.Xray)
	if file.HTTP.FollowRedirects != nil {
		settings.HTTP.FollowRedirects = *file.HTTP.FollowRedirects
	}
	if file.HTTP.Gzip != nil {
		settings.HTTP.Gzip = *file.HTTP.Gzip
	}
	if len(file.DNS.DoH) > 0 {
		settings.DNS.DoH = file.DNS.DoH
	}
	return settings, nil
}

// SaveSettings replaces settings.yaml.
func (s *Store) SaveSettings(settings app.Settings) error {
	var file settingsFile
	file.HTTP.Timeout = settings.HTTP.Timeout.String()
	file.HTTP.UserAgent = settings.HTTP.UserAgent
	file.HTTP.FollowRedirects = &settings.HTTP.FollowRedirects
	file.HTTP.Gzip = &settings.HTTP.Gzip
	file.DNS.Timeout = settings.DNS.Timeout.String()
	file.DNS.DoH = settings.DNS.DoH
	file.Engines.SingBox = settings.Engines.SingBox
	file.Engines.Xray = settings.Engines.Xray
	return s.writeYAML(settingsName, file)
}

// enginePath makes a relative path with a separator absolute, resolved against
// the configuration directory. A bare name stays: it is looked up in PATH.
func (s *Store) enginePath(path string) (string, error) {
	if !strings.ContainsRune(path, '/') && !strings.ContainsRune(path, filepath.Separator) {
		return path, nil
	}
	return filepath.Abs(s.resolve(path))
}

func setText(into *string, value string) {
	if value != "" {
		*into = value
	}
}

func setDuration(into *time.Duration, file, field, value string) error {
	if value == "" {
		return nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return fmt.Errorf("%s: %s is not a positive duration", file, field)
	}
	*into = duration
	return nil
}
