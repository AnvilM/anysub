package app

import (
	"encoding/json"
	"fmt"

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
			var object map[string]json.RawMessage
			if json.Unmarshal(data, &object) != nil || object == nil {
				return fmt.Errorf("templates.%s is not a JSON object", item.name)
			}
		}
	}
	return core.Check(file.Scenario)
}
