package app

import (
	"context"
	"fmt"

	"anysub/core"
)

// StartBuild starts the proxy core with the config of a stored build. It builds
// first, as RunBuild does with the saved selection; with noBuild it starts the
// existing result file as it is. The caller stops the session. The outcome
// holds the warnings also together with an error.
func (a *App) StartBuild(ctx context.Context, name string, noBuild bool) (Session, Outcome, error) {
	var outcome Outcome
	_, build, err := a.build(name)
	if err != nil {
		return nil, outcome, err
	}
	target, err := a.target(build)
	if err != nil {
		return nil, outcome, err
	}
	// A missing engine is reported before anything is generated or written.
	engine, err := a.requireEngine(target)
	if err != nil {
		return nil, outcome, err
	}
	switch {
	case !noBuild:
		if outcome, err = a.RunBuild(ctx, name, "", false); err != nil {
			return nil, outcome, err
		}
	case build.Output == "":
		return nil, outcome, fmt.Errorf("build %q has no output", name)
	default:
		if outcome.Output, err = a.Store.ReadResult(build.Output); err != nil {
			return nil, outcome, err
		}
	}
	session, err := engine.Start(ctx, outcome.Output)
	if err != nil {
		return nil, outcome, err
	}
	return session, outcome, nil
}

// target is the target of the scenario of a build.
func (a *App) target(build BuildSpec) (core.Target, error) {
	if build.Scenario == "" {
		return defaultScenario().Target, nil
	}
	file, err := a.Store.Scenario(build.Scenario)
	if err != nil {
		return "", err
	}
	return file.Scenario.Target, nil
}
