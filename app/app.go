package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"anysub/core"
)

// App runs the use cases over the ports a client chooses.
type App struct {
	Store    Store
	Fetcher  Fetcher
	Resolver core.Resolver
	Engines  []Engine // may be empty
}

// engine returns the engine of the target, or nil.
func (a *App) engine(target core.Target) Engine {
	for _, engine := range a.Engines {
		if engine.Target() == target {
			return engine
		}
	}
	return nil
}

// requireEngine returns the engine that runs and tests configs of the target.
func (a *App) requireEngine(target core.Target) (Engine, error) {
	if target == core.TargetLinks {
		return nil, errors.New("links cannot be run or tested")
	}
	if engine := a.engine(target); engine != nil {
		return engine, nil
	}
	return nil, fmt.Errorf("no engine for %s: set the path of its binary in %s of settings.yaml",
		target, engineField(target))
}

// engineField is the settings field that holds the path of an engine.
func engineField(target core.Target) string {
	return "engines." + string(target)
}

// sortedNames returns the keys of a map in order.
func sortedNames[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
