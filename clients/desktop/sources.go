package main

import (
	"context"
	"strings"

	"anysub/app"
)

// SourcesService exposes the source use cases.
type SourcesService struct{ h *holder }

// Source is a source without its secrets.
type Source struct {
	Name    string   `json:"name"`
	Updated string   `json:"updated"`
	Builds  []string `json:"builds"`
	Nodes   int      `json:"nodes"`
	Ready   bool     `json:"ready"`
}

// List returns the sources.
func (s *SourcesService) List() ([]Source, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	infos, err := a.ListSources()
	if err != nil {
		return nil, err
	}
	result := []Source{}
	for _, info := range infos {
		result = append(result, Source{
			Name:    info.Name,
			Updated: timeText(info.Updated),
			Builds:  list(info.Builds),
			Nodes:   info.Nodes,
			Ready:   info.Ready,
		})
	}
	return result, nil
}

// URL returns the subscription URL of a source for its dialog.
//
// INV DSK-3: a secret is sent only where the user asks for it.
func (s *SourcesService) URL(name string) (string, error) {
	a, err := s.h.use()
	if err != nil {
		return "", err
	}
	source, err := a.GetSource(name)
	return source.URL, err
}

// Add downloads and stores a new source.
func (s *SourcesService) Add(ctx context.Context, name, url string) (warnings []Warning, err error) {
	err = s.h.mutate(func(a *app.App) error {
		raised, err := a.AddSource(ctx, name, app.Source{URL: strings.TrimSpace(url)})
		warnings = warningsOf(raised)
		return err
	})
	return warnings, err
}

// Edit changes the URL of a source and keeps its other download settings.
func (s *SourcesService) Edit(ctx context.Context, name, url string) (warnings []Warning, err error) {
	err = s.h.mutate(func(a *app.App) error {
		source, err := a.GetSource(name)
		if err != nil {
			return err
		}
		source.URL = strings.TrimSpace(url)
		raised, err := a.EditSource(ctx, name, source)
		warnings = warningsOf(raised)
		return err
	})
	return warnings, err
}

// Update downloads one source again.
func (s *SourcesService) Update(ctx context.Context, name string) (warnings []Warning, err error) {
	err = s.h.mutate(func(a *app.App) error {
		raised, err := a.UpdateSources(ctx, name)
		warnings = warningsOf(raised)
		return err
	})
	return warnings, err
}

// Remove deletes a source; force also one that a build uses.
func (s *SourcesService) Remove(name string, force bool) error {
	return s.h.mutate(func(a *app.App) error { return a.RemoveSource(name, force) })
}
