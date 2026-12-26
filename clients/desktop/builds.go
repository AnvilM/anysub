package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"anysub/app"
)

// BuildsService exposes the build use cases.
type BuildsService struct{ h *holder }

// Build is a stored build.
type Build struct {
	Name     string   `json:"name"`
	Sources  []string `json:"sources"`
	Scenario string   `json:"scenario"`
	Output   string   `json:"output"`
	Target   string   `json:"target"` // empty if the scenario cannot be read
}

// BuildInput is what the dialogs edit.
type BuildInput struct {
	Sources  []string `json:"sources"`
	Scenario string   `json:"scenario"`
	Output   string   `json:"output"`
}

// List returns the builds.
func (s *BuildsService) List() ([]Build, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	builds, err := a.ListBuilds()
	if err != nil {
		return nil, err
	}
	result := []Build{}
	for _, b := range builds {
		result = append(result, Build{
			Name:     b.Name,
			Sources:  list(b.Sources),
			Scenario: b.Scenario,
			Output:   b.Output,
			Target:   string(b.Target),
		})
	}
	return result, nil
}

// Add stores a new build.
func (s *BuildsService) Add(name string, input BuildInput) error {
	if err := checkOutput(input.Output); err != nil {
		return err
	}
	return s.h.mutate(func(a *app.App) error {
		return a.AddBuild(name, app.BuildSpec{
			Sources:  input.Sources,
			Scenario: input.Scenario,
			Output:   input.Output,
			Validate: true,
		})
	})
}

// Update changes a build that is not running.
func (s *BuildsService) Update(name string, input BuildInput) error {
	if err := checkOutput(input.Output); err != nil {
		return err
	}
	return s.h.mutate(func(a *app.App) error {
		if err := s.h.sessions.requireStopped(name); err != nil {
			return err
		}
		builds, err := a.ListBuilds()
		if err != nil {
			return err
		}
		for _, stored := range builds {
			if stored.Name != name {
				continue
			}
			spec := stored.BuildSpec
			spec.Sources, spec.Scenario, spec.Output = input.Sources, input.Scenario, input.Output
			return a.UpdateBuild(name, spec)
		}
		return fmt.Errorf("build %q does not exist", name)
	})
}

// Remove deletes a build that is not running.
func (s *BuildsService) Remove(name string) error {
	return s.h.mutate(func(a *app.App) error {
		if err := s.h.sessions.requireStopped(name); err != nil {
			return err
		}
		return a.RemoveBuild(name)
	})
}

// checkOutput requires an absolute path: a relative one resolves against the
// configuration directory, which the user does not see.
func checkOutput(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("the output file needs an absolute path")
	}
	return nil
}
