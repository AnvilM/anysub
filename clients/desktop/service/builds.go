package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"anysub/app"
	"anysub/core"
)

const resultsDir = "results"

// Builds manages builds.
type Builds struct {
	base *base
}

// List returns the builds in the order of their names.
func (s *Builds) List() ([]BuildItem, error) {
	a, err := s.base.open()
	if err != nil {
		return nil, err
	}
	builds, err := a.ListBuilds()
	if err != nil {
		return nil, err
	}
	items := make([]BuildItem, 0, len(builds))
	for _, build := range builds {
		// A broken scenario must not hide the list: its target stays empty.
		target, err := targetOf(a, build.Scenario)
		if err != nil {
			target = ""
		}
		items = append(items, BuildItem{
			Name: build.Name, Sources: notNil(build.Sources), Scenario: build.Scenario,
			Output: build.Output, Validate: build.Validate, Target: string(target),
		})
	}
	return items, nil
}

// Add stores a new build.
func (s *Builds) Add(input BuildInput) error {
	return s.store(input, (*app.App).AddBuild)
}

// Save replaces a stored build.
func (s *Builds) Save(input BuildInput) error {
	return s.store(input, (*app.App).UpdateBuild)
}

func (s *Builds) store(input BuildInput, save func(*app.App, string, app.BuildSpec) error) error {
	return s.base.mutate(changedBuilds, func(a *app.App) error {
		// The name becomes a part of the default output path.
		if err := app.CheckName(input.Name); err != nil {
			return err
		}
		output, err := s.output(a, input)
		if err != nil {
			return err
		}
		return save(a, input.Name, app.BuildSpec{
			Sources: input.Sources, Scenario: input.Scenario,
			Output: output, Validate: input.Validate,
		})
	})
}

// output returns the absolute output path of a build, the default one if the
// form gives none.
func (s *Builds) output(a *app.App, input BuildInput) (string, error) {
	if filepath.IsAbs(input.Output) {
		return input.Output, nil
	}
	if input.Output != "" {
		return filepath.Join(s.base.dir, input.Output), nil
	}
	if input.Scenario != "" {
		if err := app.CheckName(input.Scenario); err != nil {
			return "", err
		}
	}
	target, err := targetOf(a, input.Scenario)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(s.base.dir, resultsDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create the results directory: %w", err)
	}
	return filepath.Join(dir, input.Name+extension(target)), nil
}

func extension(target core.Target) string {
	if target == core.TargetLinks {
		return ".txt"
	}
	return ".json"
}

// Remove deletes a build.
func (s *Builds) Remove(name string) error {
	return s.base.mutate(changedBuilds, func(a *app.App) error {
		return a.RemoveBuild(name)
	})
}

// Write builds and writes the result file.
func (s *Builds) Write(ctx context.Context, name string) (WriteResult, error) {
	s.base.mutex.Lock()
	defer s.base.mutex.Unlock()
	var outcome app.Outcome
	a, err := s.base.open()
	if err == nil {
		outcome, err = a.RunBuild(ctx, name, "", false)
	}
	return WriteResult{Path: outcome.Path, Warnings: toWarnings(outcome.Warnings), Error: errorText(err)}, nil
}

// Outbounds returns what a build would produce, without the config.
func (s *Builds) Outbounds(ctx context.Context, name string) (Outbounds, error) {
	outcome, err := s.dryRun(ctx, name)
	result := Outbounds{
		Nodes: toNodes(outcome.Nodes), TUN: app.HasTUN(outcome.Output),
		Warnings: toWarnings(outcome.Warnings), Error: errorText(err),
	}
	for _, warning := range outcome.Warnings {
		if warning.Code == core.WarningScenarioNotApplied {
			result.Ready = true
		}
	}
	return result, nil
}

// Preview returns the outbounds and the config a build would produce.
func (s *Builds) Preview(ctx context.Context, name string) (PreviewResult, error) {
	return preview(s.dryRun(ctx, name)), nil
}

// Links returns the list of links of a build of the target links.
func (s *Builds) Links(ctx context.Context, name string) (LinksResult, error) {
	outcome, err := s.dryRun(ctx, name)
	return LinksResult{
		Links: string(outcome.Output), Warnings: toWarnings(outcome.Warnings), Error: errorText(err),
	}, nil
}

// BrowseOutput asks for the output file of a build; empty = cancelled.
func (s *Builds) BrowseOutput(name, target string) (string, error) {
	if app.CheckName(name) != nil {
		name = "result"
	}
	return application.Get().Dialog.SaveFile().
		SetFilename(name + extension(core.Target(target))).
		SetDirectory(s.base.dir).
		CanCreateDirectories(true).
		PromptForSingleSelection()
}

func (s *Builds) dryRun(ctx context.Context, name string) (app.Outcome, error) {
	a, err := s.base.open()
	if err != nil {
		return app.Outcome{}, err
	}
	return a.RunBuild(ctx, name, "", true)
}

func preview(outcome app.Outcome, err error) PreviewResult {
	return PreviewResult{
		Nodes: toNodes(outcome.Nodes), Config: string(outcome.Output),
		Warnings: toWarnings(outcome.Warnings), Error: errorText(err),
	}
}
