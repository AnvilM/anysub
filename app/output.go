package app

import (
	"context"
	"fmt"

	"anysub/core"
)

// Outcome is the result of a use case that generates a config or links.
type Outcome struct {
	core.Result
	Path string // the written file; empty = none
}

// RunBuild generates the result of a stored build and writes its file. use
// names the outbound to select; empty keeps the saved selection. A dry run
// writes nothing and does not validate. The outcome holds the warnings also
// together with an error.
func (a *App) RunBuild(ctx context.Context, name, use string, dryRun bool) (Outcome, error) {
	var outcome Outcome
	builds, build, err := a.build(name)
	if err != nil {
		return outcome, err
	}
	if !dryRun && build.Output == "" {
		return outcome, fmt.Errorf("build %q has no output", name)
	}
	j, err := a.loadBuild(ctx, build)
	if err != nil {
		outcome.Warnings = j.warnings
		return outcome, err
	}
	result, remember, err := choose(ctx, j, build.Selected, use)
	outcome.Result = result
	if err != nil || dryRun {
		return outcome, err
	}
	if build.Validate {
		if err := a.validate(ctx, j.scenario.Target, &outcome); err != nil {
			return outcome, err
		}
	}
	// INV APP-3: the file is written only after all of the above succeeded.
	if err := a.Store.WriteResult(build.Output, outcome.Output); err != nil {
		return outcome, err
	}
	outcome.Path = build.Output
	if remember != nil {
		build.Selected = remember
		builds[name] = build
		if err := a.Store.SaveBuilds(builds); err != nil {
			return outcome, fmt.Errorf("the result is written, but the selection is not saved: %w", err)
		}
	}
	return outcome, nil
}

// build returns all builds and the named one.
func (a *App) build(name string) (map[string]BuildSpec, BuildSpec, error) {
	if err := CheckName(name); err != nil {
		return nil, BuildSpec{}, err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return nil, BuildSpec{}, err
	}
	build, exists := builds[name]
	if !exists {
		return nil, BuildSpec{}, fmt.Errorf("build %q does not exist", name)
	}
	return builds, build, nil
}

// validate checks the config of the outcome with the engine of the target.
// Without an engine it adds a warning. Links are never validated.
func (a *App) validate(ctx context.Context, target core.Target, outcome *Outcome) error {
	if target == core.TargetLinks {
		return nil
	}
	engine := a.engine(target)
	if engine == nil {
		outcome.Warnings = append(outcome.Warnings, core.Warning{
			Code:    core.WarningNotValidated,
			Message: fmt.Sprintf("config not validated: no engine for %s, see %s in settings.yaml",
				target, engineField(target)),
		})
		return nil
	}
	if err := engine.Validate(ctx, outcome.Output); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}
	return nil
}
