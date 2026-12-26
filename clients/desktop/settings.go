package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"anysub/app"
)

// SettingsService exposes settings.yaml and the state of the engines.
type SettingsService struct{ h *holder }

// Settings are the settings as edited. Durations are text such as "30s".
type Settings struct {
	HTTPTimeout     string   `json:"httpTimeout"`
	UserAgent       string   `json:"userAgent"`
	FollowRedirects bool     `json:"followRedirects"`
	Gzip            bool     `json:"gzip"`
	DNSTimeout      string   `json:"dnsTimeout"`
	DoH             []string `json:"doh"`
	SingBox         string   `json:"singBox"`
	Xray            string   `json:"xray"`
}

// Engine tells whether the engine of a target is available.
type Engine struct {
	Target  string `json:"target"`
	Found   bool   `json:"found"`
	Version string `json:"version"`
	Error   string `json:"error"`
}

// Get returns the settings. They are read from the store directly, so that a
// file the application cannot be wired with is still reported.
func (s *SettingsService) Get() (Settings, error) {
	v, err := s.h.store.EditableSettings()
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		HTTPTimeout:     v.HTTP.Timeout.String(),
		UserAgent:       v.HTTP.UserAgent,
		FollowRedirects: v.HTTP.FollowRedirects,
		Gzip:            v.HTTP.Gzip,
		DNSTimeout:      v.DNS.Timeout.String(),
		DoH:             list(v.DNS.DoH),
		SingBox:         v.Engines.SingBox,
		Xray:            v.Engines.Xray,
	}, nil
}

// Save stores the settings and rebuilds the use cases. It is refused while a
// proxy session or a latency test runs.
func (s *SettingsService) Save(input Settings) error {
	httpTimeout, err := time.ParseDuration(input.HTTPTimeout)
	if err != nil {
		return fmt.Errorf("download time limit: use a duration such as 30s")
	}
	dnsTimeout, err := time.ParseDuration(input.DNSTimeout)
	if err != nil {
		return fmt.Errorf("DNS time limit: use a duration such as 5s")
	}
	return s.h.mutate(func(a *app.App) error {
		if s.h.sessions.busy() || s.h.latency.busy() {
			return errors.New("stop the running build and the latency test first")
		}
		if err := a.SaveSettings(app.Settings{
			HTTP: app.HTTPSettings{
				Timeout:         httpTimeout,
				UserAgent:       input.UserAgent,
				FollowRedirects: input.FollowRedirects,
				Gzip:            input.Gzip,
			},
			DNS:     app.DNSSettings{Timeout: dnsTimeout, DoH: input.DoH},
			Engines: app.EngineSettings{SingBox: input.SingBox, Xray: input.Xray},
		}); err != nil {
			return err
		}
		s.h.reset()
		s.h.cache.Reset()
		return nil
	})
}

// Engines describes the engines.
func (s *SettingsService) Engines(ctx context.Context) ([]Engine, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	result := []Engine{}
	for _, info := range a.EngineInfo(ctx) {
		result = append(result, Engine{
			Target:  string(info.Target),
			Found:   info.Found,
			Version: info.Version,
			Error:   errorText(info.Err),
		})
	}
	return result, nil
}

// ResolveAgain forgets the DNS answers.
func (s *SettingsService) ResolveAgain() {
	s.h.cache.Reset()
}
