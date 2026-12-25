package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"anysub/core"
)

// ListScenarios returns the names of the stored scenarios in order.
func (a *App) ListScenarios() ([]string, error) {
	return a.Store.Scenarios()
}

// CheckScenario checks a stored scenario: its templates belong to its target,
// each one that the target reads is a JSON object, and core accepts it.
func (a *App) CheckScenario(name string) error {
	file, err := a.Store.Scenario(name)
	if err != nil {
		return err
	}
	if err := a.checkScenarioFile(file); err != nil {
		return fmt.Errorf("scenario %q: %w", name, err)
	}
	return nil
}

func (a *App) checkScenarioFile(file ScenarioFile) error {
	if err := checkTemplateKinds(file); err != nil {
		return err
	}
	// Links read no templates.
	if file.Scenario.Target != core.TargetLinks {
		for _, item := range []struct{ name, path string }{
			{"base", file.Templates.Base},
			{"outbound", file.Templates.Outbound},
			{"urltest", file.Templates.URLTest},
			{"balancer", file.Templates.Balancer},
			{"observatory", file.Templates.Observatory},
		} {
			if item.path == "" {
				continue
			}
			data, err := a.Store.Template(item.path)
			if err != nil {
				return err
			}
			if !isObject(data) {
				return fmt.Errorf("templates.%s is not a JSON object", item.name)
			}
		}
	}
	return core.Check(file.Scenario)
}

// CheckTemplatePath accepts a clean relative path of a .json file inside
// templates/.
func CheckTemplatePath(p string) error {
	if path.Clean(p) != p || !strings.HasPrefix(p, "templates/") ||
		!strings.HasSuffix(p, ".json") || strings.Contains(p, `\`) {
		return errors.New("a template is a .json file inside templates/")
	}
	return nil
}

// isObject reports whether data is one JSON object.
func isObject(data []byte) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(data, &object) == nil && object != nil
}

// ReadScenario returns the text of a stored scenario.
func (a *App) ReadScenario(name string) ([]byte, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	return a.Store.ScenarioData(name)
}

// CheckScenarioData checks the text of a scenario as CheckScenario does.
func (a *App) CheckScenarioData(data []byte) error {
	file, err := a.Store.ParseScenario("", data)
	if err != nil {
		return err
	}
	return a.checkScenarioFile(file)
}

// SaveScenario stores the text of a scenario. An invalid one is not stored.
func (a *App) SaveScenario(name string, data []byte) error {
	if err := CheckName(name); err != nil {
		return err
	}
	if err := a.CheckScenarioData(data); err != nil {
		return err
	}
	return a.Store.SaveScenarioData(name, data)
}

// DeleteScenario removes a scenario that no build uses.
func (a *App) DeleteScenario(name string) error {
	if err := CheckName(name); err != nil {
		return err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return err
	}
	var users []string
	for _, build := range sortedNames(builds) {
		if builds[build].Scenario == name {
			users = append(users, build)
		}
	}
	if len(users) > 0 {
		return fmt.Errorf("scenario %q is used by builds: %s", name, strings.Join(users, ", "))
	}
	return a.Store.DeleteScenario(name)
}

// ListTemplates returns the paths of the stored templates in order.
func (a *App) ListTemplates() ([]string, error) {
	return a.Store.Templates()
}

// ReadTemplate returns the text of a stored template.
func (a *App) ReadTemplate(p string) ([]byte, error) {
	if err := CheckTemplatePath(p); err != nil {
		return nil, err
	}
	return a.Store.Template(p)
}

// SaveTemplate stores a template, which must be one JSON object.
func (a *App) SaveTemplate(p string, data []byte) error {
	if err := CheckTemplatePath(p); err != nil {
		return err
	}
	if !isObject(data) {
		return errors.New("a template must be one JSON object")
	}
	return a.Store.SaveTemplate(p, data)
}

// DeleteTemplate removes a template that no scenario names.
func (a *App) DeleteTemplate(p string) error {
	if err := CheckTemplatePath(p); err != nil {
		return err
	}
	names, err := a.Store.Scenarios()
	if err != nil {
		return err
	}
	var users []string
	for _, name := range names {
		file, err := a.Store.Scenario(name)
		if err != nil {
			// A scenario that cannot be read may name the template.
			return err
		}
		t := file.Templates
		for _, used := range []string{t.Base, t.Outbound, t.URLTest, t.Balancer, t.Observatory} {
			if used != "" && path.Clean(used) == p {
				users = append(users, name)
				break
			}
		}
	}
	if len(users) > 0 {
		return fmt.Errorf("the template is used by scenarios: %s", strings.Join(users, ", "))
	}
	return a.Store.DeleteTemplate(p)
}

// PreviewScenario generates the stored build with this unsaved scenario and
// without the saved selection. Nothing is validated or written. The outcome
// holds the warnings also together with an error.
func (a *App) PreviewScenario(ctx context.Context, build string, data []byte) (Outcome, error) {
	var outcome Outcome
	_, spec, err := a.build(build)
	if err != nil {
		return outcome, err
	}
	file, err := a.Store.ParseScenario("", data)
	if err != nil {
		return outcome, err
	}
	j := &job{resolver: cached(a.Resolver), scenario: file.Scenario}
	if j.templates, err = a.loadTemplates(file); err != nil {
		return outcome, err
	}
	if err := a.loadSources(j, spec.Sources); err != nil {
		outcome.Warnings = j.warnings
		return outcome, err
	}
	outcome.Result, err = j.generate(ctx, "")
	return outcome, err
}
