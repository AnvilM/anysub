package service

import (
	"context"
	"maps"
	"slices"

	"anysub/app"
	"anysub/core"
)

// Sources manages subscriptions.
type Sources struct {
	base *base
}

// List returns the sources without their secrets.
func (s *Sources) List() ([]SourceItem, error) {
	a, err := s.base.open()
	if err != nil {
		return nil, err
	}
	sources, err := a.ListSources()
	if err != nil {
		return nil, err
	}
	items := make([]SourceItem, 0, len(sources))
	for _, source := range sources {
		items = append(items, SourceItem{
			Name: source.Name, Updated: formatTime(source.Updated), Builds: notNil(source.Builds),
		})
	}
	return items, nil
}

// Get returns a source with its secrets, for the form.
func (s *Sources) Get(name string) (SourceInput, error) {
	a, err := s.base.open()
	if err != nil {
		return SourceInput{}, err
	}
	source, err := a.GetSource(name)
	if err != nil {
		return SourceInput{}, err
	}
	input := SourceInput{
		Name: name, URL: source.URL, UserAgent: source.UserAgent, HWID: source.HWID,
		Headers: []Header{},
	}
	for _, header := range slices.Sorted(maps.Keys(source.Headers)) {
		input.Headers = append(input.Headers, Header{Name: header, Value: source.Headers[header]})
	}
	return input, nil
}

// Add downloads and stores a new source.
func (s *Sources) Add(ctx context.Context, input SourceInput) (Result, error) {
	return s.change(func(a *app.App) ([]core.Warning, error) {
		return a.AddSource(ctx, input.Name, input.source())
	}), nil
}

// Save downloads with the new settings and stores them.
func (s *Sources) Save(ctx context.Context, input SourceInput) (Result, error) {
	return s.change(func(a *app.App) ([]core.Warning, error) {
		return a.EditSource(ctx, input.Name, input.source())
	}), nil
}

// Update downloads one source again.
func (s *Sources) Update(ctx context.Context, name string) (Result, error) {
	return s.change(func(a *app.App) ([]core.Warning, error) {
		if err := app.CheckName(name); err != nil {
			return nil, err
		}
		return a.UpdateSources(ctx, name)
	}), nil
}

// UpdateAll downloads every source again.
func (s *Sources) UpdateAll(ctx context.Context) (Result, error) {
	return s.change(func(a *app.App) ([]core.Warning, error) {
		return a.UpdateSources(ctx)
	}), nil
}

// Remove deletes a source; force removes one that builds use.
func (s *Sources) Remove(name string, force bool) error {
	return s.base.mutate(changedSources, func(a *app.App) error {
		return a.RemoveSource(name, force)
	})
}

// change runs a mutation that warns. The change is announced also after a
// failure: updating all sources may have succeeded in part.
func (s *Sources) change(run func(*app.App) ([]core.Warning, error)) Result {
	s.base.mutex.Lock()
	defer s.base.mutex.Unlock()
	a, err := s.base.open()
	if err != nil {
		return toResult(nil, err)
	}
	warnings, err := run(a)
	emit(EventDataChanged, changedSources)
	return toResult(warnings, err)
}

func (input SourceInput) source() app.Source {
	source := app.Source{URL: input.URL, UserAgent: input.UserAgent, HWID: input.HWID}
	for _, header := range input.Headers {
		if header.Name == "" {
			continue
		}
		if source.Headers == nil {
			source.Headers = map[string]string{}
		}
		source.Headers[header.Name] = header.Value
	}
	return source
}
