package app

import (
	"errors"
	"fmt"
)

// NamedBuild is a stored build with its name.
type NamedBuild struct {
	Name string
	BuildSpec
}

// AddBuild stores a new build. It needs at least one existing source, without
// repeats, an existing scenario if one is named, and an output.
func (a *App) AddBuild(name string, build BuildSpec) error {
	if err := CheckName(name); err != nil {
		return err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return err
	}
	if _, exists := builds[name]; exists {
		return fmt.Errorf("build %q already exists", name)
	}
	if err := a.checkBuild(build); err != nil {
		return err
	}
	if builds == nil {
		builds = map[string]BuildSpec{}
	}
	builds[name] = build
	return a.Store.SaveBuilds(builds)
}

// UpdateBuild replaces a stored build, with the checks of AddBuild. The saved
// selection is kept unless the scenario changes.
func (a *App) UpdateBuild(name string, build BuildSpec) error {
	builds, stored, err := a.build(name)
	if err != nil {
		return err
	}
	if err := a.checkBuild(build); err != nil {
		return err
	}
	build.Selected = stored.Selected
	if build.Scenario != stored.Scenario {
		build.Selected = nil
	}
	builds[name] = build
	return a.Store.SaveBuilds(builds)
}

// ClearSelection removes the saved selection of a build.
func (a *App) ClearSelection(name string) error {
	builds, build, err := a.build(name)
	if err != nil {
		return err
	}
	build.Selected = nil
	builds[name] = build
	return a.Store.SaveBuilds(builds)
}

// checkBuild requires existing sources, an existing scenario if one is named
// and an output.
func (a *App) checkBuild(build BuildSpec) error {
	if err := a.checkSources(build.Sources); err != nil {
		return err
	}
	if build.Scenario != "" {
		if err := CheckName(build.Scenario); err != nil {
			return fmt.Errorf("scenario of the build: %w", err)
		}
		if _, err := a.Store.Scenario(build.Scenario); err != nil {
			return err
		}
	}
	if build.Output == "" {
		return errors.New("a build needs an output")
	}
	return nil
}

// checkSources requires existing sources, at least one and each once.
func (a *App) checkSources(names []string) error {
	if len(names) == 0 {
		return errors.New("a build needs at least one source")
	}
	sources, err := a.Store.Sources()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, name := range names {
		// A URL given in place of a name is a secret: check before repeating it.
		if err := CheckName(name); err != nil {
			return fmt.Errorf("source of the build: %w", err)
		}
		if _, exists := sources[name]; !exists {
			return fmt.Errorf("source %q does not exist", name)
		}
		if seen[name] {
			return fmt.Errorf("source %q is named twice", name)
		}
		seen[name] = true
	}
	return nil
}

// ListBuilds returns the builds in the order of their names.
func (a *App) ListBuilds() ([]NamedBuild, error) {
	builds, err := a.Store.Builds()
	if err != nil {
		return nil, err
	}
	var list []NamedBuild
	for _, name := range sortedNames(builds) {
		list = append(list, NamedBuild{Name: name, BuildSpec: builds[name]})
	}
	return list, nil
}

// RemoveBuild deletes a stored build. Its result file is kept.
func (a *App) RemoveBuild(name string) error {
	builds, _, err := a.build(name)
	if err != nil {
		return err
	}
	delete(builds, name)
	return a.Store.SaveBuilds(builds)
}
