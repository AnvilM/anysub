package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"anysub/app"
)

// Scenarios manages scenarios and templates.
type Scenarios struct {
	base *base
}

// List returns the names of the scenarios.
func (s *Scenarios) List() ([]string, error) {
	a, err := s.base.open()
	if err != nil {
		return nil, err
	}
	names, err := a.ListScenarios()
	return notNil(names), err
}

// Read returns the text of a scenario.
func (s *Scenarios) Read(name string) (string, error) {
	a, err := s.base.open()
	if err != nil {
		return "", err
	}
	data, err := a.ReadScenario(name)
	return string(data), err
}

// Create stores a new scenario from a starter, with its template if that does
// not exist yet.
func (s *Scenarios) Create(name, starterName string) error {
	initial, known := starters[starterName]
	if !known {
		return errors.New("unknown starter")
	}
	return s.base.mutate(changedScenarios, func(a *app.App) error {
		if err := app.CheckName(name); err != nil {
			return err
		}
		names, err := a.ListScenarios()
		if err != nil {
			return err
		}
		if slices.Contains(names, name) {
			return fmt.Errorf("scenario %q already exists", name)
		}
		if initial.templatePath != "" {
			templates, err := a.ListTemplates()
			if err != nil {
				return err
			}
			if !slices.Contains(templates, initial.templatePath) {
				if err := a.SaveTemplate(initial.templatePath, []byte(initial.template)); err != nil {
					return err
				}
			}
		}
		return a.SaveScenario(name, []byte(initial.scenario))
	})
}

// Check checks the text of a scenario.
func (s *Scenarios) Check(text string) error {
	a, err := s.base.open()
	if err != nil {
		return err
	}
	return a.CheckScenarioData([]byte(text))
}

// Save checks and stores the text of a scenario.
func (s *Scenarios) Save(name, text string) error {
	return s.base.mutate(changedScenarios, func(a *app.App) error {
		return a.SaveScenario(name, []byte(text))
	})
}

// Delete removes a scenario that no build uses.
func (s *Scenarios) Delete(name string) error {
	return s.base.mutate(changedScenarios, func(a *app.App) error {
		return a.DeleteScenario(name)
	})
}

// Preview returns what a build would produce with this unsaved scenario.
func (s *Scenarios) Preview(ctx context.Context, build, text string) (PreviewResult, error) {
	a, err := s.base.open()
	if err != nil {
		return preview(app.Outcome{}, err), nil
	}
	return preview(a.PreviewScenario(ctx, build, []byte(text))), nil
}

// Templates returns the paths of the templates.
func (s *Scenarios) Templates() ([]string, error) {
	a, err := s.base.open()
	if err != nil {
		return nil, err
	}
	paths, err := a.ListTemplates()
	return notNil(paths), err
}

// ReadTemplate returns the text of a template.
func (s *Scenarios) ReadTemplate(path string) (string, error) {
	a, err := s.base.open()
	if err != nil {
		return "", err
	}
	data, err := a.ReadTemplate(path)
	return string(data), err
}

// SaveTemplate stores a template.
func (s *Scenarios) SaveTemplate(path, text string) error {
	return s.base.mutate(changedScenarios, func(a *app.App) error {
		return a.SaveTemplate(path, []byte(text))
	})
}

// DeleteTemplate removes a template that no scenario names.
func (s *Scenarios) DeleteTemplate(path string) error {
	return s.base.mutate(changedScenarios, func(a *app.App) error {
		return a.DeleteTemplate(path)
	})
}
