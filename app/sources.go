package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"anysub/core"
)

// SourceInfo describes a source without its secrets.
type SourceInfo struct {
	Name    string
	Updated time.Time // zero = unknown
	Builds  []string  // builds that use the source, in order
	Nodes   int       // outbounds of the stored content
	Ready   bool      // the content is a ready config
}

// AddSource downloads a subscription and stores the source with its content.
// Nothing is stored on failure.
func (a *App) AddSource(ctx context.Context, name string, source Source) ([]core.Warning, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	sources, err := a.Store.Sources()
	if err != nil {
		return nil, err
	}
	if _, exists := sources[name]; exists {
		return nil, fmt.Errorf("source %q already exists", name)
	}
	if sources == nil {
		sources = map[string]Source{}
	}
	warnings, err := a.importSource(ctx, sources, name, source)
	if err != nil {
		return warnings, fmt.Errorf("source %q: %w", name, err)
	}
	return warnings, nil
}

// GetSource returns a stored source with its secrets, for editing.
func (a *App) GetSource(name string) (Source, error) {
	_, source, err := a.source(name)
	return source, err
}

// EditSource downloads with the new settings and stores them with the content;
// nothing changes on failure.
func (a *App) EditSource(ctx context.Context, name string, source Source) ([]core.Warning, error) {
	sources, _, err := a.source(name)
	if err != nil {
		return nil, err
	}
	warnings, err := a.importSource(ctx, sources, name, source)
	if err != nil {
		return warnings, fmt.Errorf("source %q: %w", name, err)
	}
	return warnings, nil
}

// source returns all sources and the named one.
func (a *App) source(name string) (map[string]Source, Source, error) {
	if err := CheckName(name); err != nil {
		return nil, Source{}, err
	}
	sources, err := a.Store.Sources()
	if err != nil {
		return nil, Source{}, err
	}
	source, exists := sources[name]
	if !exists {
		return nil, Source{}, fmt.Errorf("source %q does not exist", name)
	}
	return sources, source, nil
}

// importSource downloads a subscription and stores the source with its content.
//
// INV APP-4: content, settings and time change only after a successful import.
func (a *App) importSource(ctx context.Context, sources map[string]Source, name string, source Source) ([]core.Warning, error) {
	content, warnings, err := a.download(ctx, name, source)
	if err != nil {
		return warnings, err
	}
	previous, previousErr := a.Store.Content(name)
	if err := a.Store.SaveContent(name, content.data); err != nil {
		return warnings, err
	}
	source.Updated = now()
	sources[name] = source
	if err := a.Store.SaveSources(sources); err != nil {
		if previousErr == nil {
			return warnings, errors.Join(err, a.Store.SaveContent(name, previous))
		}
		return warnings, errors.Join(err, a.Store.DeleteContent(name))
	}
	return warnings, nil
}

// UpdateSources downloads the named sources again, all of them if none is
// named. A failure does not stop the others; the error joins all failures.
func (a *App) UpdateSources(ctx context.Context, names ...string) ([]core.Warning, error) {
	sources, err := a.Store.Sources()
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		names = sortedNames(sources)
	}
	var warnings []core.Warning
	var failures []error
	for _, name := range names {
		more, err := a.update(ctx, sources, name)
		warnings = append(warnings, more...)
		if err != nil {
			failures = append(failures, err)
		}
	}
	return warnings, errors.Join(failures...)
}

// update replaces the content of one source.
func (a *App) update(ctx context.Context, sources map[string]Source, name string) ([]core.Warning, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	source, exists := sources[name]
	if !exists {
		return nil, fmt.Errorf("source %q does not exist", name)
	}
	warnings, err := a.importSource(ctx, sources, name, source)
	if err != nil {
		// A failed save must not leave the new time for the next source.
		sources[name] = source
		return warnings, fmt.Errorf("source %q: %w", name, err)
	}
	return warnings, nil
}

// download fetches a subscription and accepts its content.
func (a *App) download(ctx context.Context, name string, source Source) (imported, []core.Warning, error) {
	data, err := a.Fetcher.Fetch(ctx, FetchRequest{
		URL:       source.URL,
		UserAgent: source.UserAgent,
		HWID:      source.HWID,
		Headers:   source.Headers,
	})
	if err != nil {
		return imported{}, nil, err
	}
	return importContent(ctx, name, data)
}

// RemoveSource deletes a source and its content. A source that a build uses is
// removed only with force.
func (a *App) RemoveSource(name string, force bool) error {
	if err := CheckName(name); err != nil {
		return err
	}
	sources, err := a.Store.Sources()
	if err != nil {
		return err
	}
	if _, exists := sources[name]; !exists {
		return fmt.Errorf("source %q does not exist", name)
	}
	if !force {
		builds, err := a.Store.Builds()
		if err != nil {
			return err
		}
		if users := usersOf(builds, name); len(users) > 0 {
			return fmt.Errorf("source %q is used by builds: %s; removing it needs force",
				name, strings.Join(users, ", "))
		}
	}
	delete(sources, name)
	if err := a.Store.SaveSources(sources); err != nil {
		return err
	}
	return a.Store.DeleteContent(name)
}

// ListSources returns the sources in the order of their names.
func (a *App) ListSources() ([]SourceInfo, error) {
	sources, err := a.Store.Sources()
	if err != nil {
		return nil, err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return nil, err
	}
	var list []SourceInfo
	for _, name := range sortedNames(sources) {
		info := SourceInfo{
			Name:    name,
			Updated: sources[name].Updated,
			Builds:  usersOf(builds, name),
		}
		info.Nodes, info.Ready = a.countNodes(name)
		list = append(list, info)
	}
	return list, nil
}

// countNodes describes the stored content of a source. Content that cannot be
// read counts as no outbounds.
func (a *App) countNodes(name string) (nodes int, ready bool) {
	data, err := a.Store.Content(name)
	if err != nil {
		return 0, false
	}
	if json.Valid(data) {
		return 0, true
	}
	list, err := core.Nodes(context.Background(), core.Request{
		Inputs:   []core.Input{{Source: name, Data: data}},
		Scenario: core.Scenario{Target: core.TargetLinks},
	}, nil)
	if err != nil {
		return 0, false
	}
	return len(list.Nodes), false
}

// usersOf returns the builds that use the source.
func usersOf(builds map[string]BuildSpec, source string) []string {
	var users []string
	for _, name := range sortedNames(builds) {
		if slices.Contains(builds[name].Sources, source) {
			users = append(users, name)
		}
	}
	return users
}

// now is the time of an update, as it is stored.
func now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}
