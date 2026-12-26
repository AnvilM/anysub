package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"anysub/core"
)

// ScenarioInfo describes a stored scenario of either kind.
type ScenarioInfo struct {
	Name   string
	Client bool        // a client scenario
	Target core.Target // empty if the file cannot be read
	Builds []string    // builds that use the scenario, in order
	// Sources are those a client scenario includes by name.
	Sources []string
	Err    error       // why the file cannot be used
}

// ListScenarios returns the scenarios and client scenarios in the order of
// their names.
func (a *App) ListScenarios() ([]ScenarioInfo, error) {
	ordinary, clients, err := a.scenarioNames()
	if err != nil {
		return nil, err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return nil, err
	}
	names := slices.Concat(ordinary, clients)
	slices.Sort(names)
	var list []ScenarioInfo
	for _, name := range slices.Compact(names) {
		info := ScenarioInfo{Name: name, Client: slices.Contains(clients, name), Builds: scenarioUsers(builds, name)}
		info.Target, info.Err = a.scenarioTarget(name)
		if info.Client && info.Err == nil {
			info.Sources, info.Err = a.includedSources(name)
		}
		list = append(list, info)
	}
	return list, nil
}

func (a *App) includedSources(name string) ([]string, error) {
	s, err := a.Store.ClientScenario(name)
	if err != nil {
		return nil, err
	}
	var sources []string
	for _, source := range sortedNames(s.Include.Sources) {
		if s.Include.Sources[source].Mode != SourceNone {
			sources = append(sources, source)
		}
	}
	return sources, nil
}

func scenarioUsers(builds map[string]BuildSpec, scenario string) []string {
	var users []string
	for _, name := range sortedNames(builds) {
		if builds[name].Scenario == scenario {
			users = append(users, name)
		}
	}
	return users
}

// scenarioNames returns the names of both kinds.
func (a *App) scenarioNames() (ordinary, clients []string, err error) {
	if ordinary, err = a.Store.Scenarios(); err != nil {
		return nil, nil, err
	}
	clients, err = a.Store.ClientScenarios()
	return ordinary, clients, err
}

// scenarioKind tells whether the name is that of a client scenario. The two
// kinds share one namespace, so a name used by both is an error.
func (a *App) scenarioKind(name string) (client bool, err error) {
	if err := CheckName(name); err != nil {
		return false, fmt.Errorf("scenario: %w", err)
	}
	ordinary, clients, err := a.scenarioNames()
	if err != nil {
		return false, err
	}
	isOrdinary, isClient := slices.Contains(ordinary, name), slices.Contains(clients, name)
	switch {
	case isOrdinary && isClient:
		return false, fmt.Errorf("the name %q is used by a scenario and a client scenario", name)
	case !isOrdinary && !isClient:
		return false, fmt.Errorf("scenario %q does not exist", name)
	}
	return isClient, nil
}

// scenarioTarget reads the target of a stored scenario of either kind.
func (a *App) scenarioTarget(name string) (core.Target, error) {
	client, err := a.scenarioKind(name)
	if err != nil {
		return "", err
	}
	if client {
		s, err := a.Store.ClientScenario(name)
		return s.Target, err
	}
	file, err := a.Store.Scenario(name)
	return file.Scenario.Target, err
}

// CheckScenario checks a stored scenario of either kind: its templates belong
// to its target, each one that the target reads is a JSON object, and its
// rules are valid.
func (a *App) CheckScenario(name string) error {
	client, err := a.scenarioKind(name)
	if err != nil {
		return err
	}
	if client {
		s, err := a.Store.ClientScenario(name)
		if err != nil {
			return err
		}
		if err := a.checkClientScenario(s); err != nil {
			return fmt.Errorf("client scenario %q: %w", name, err)
		}
		return nil
	}
	file, err := a.Store.Scenario(name)
	if err != nil {
		return err
	}
	if err := a.checkScenarioFile(file); err != nil {
		return fmt.Errorf("scenario %q: %w", name, err)
	}
	return nil
}

func (a *App) checkClientScenario(s ClientScenario) error {
	if problems := validateClientScenario(s); len(problems) > 0 {
		return problems[0]
	}
	return a.checkTemplates(s.Target, s.Templates)
}

func (a *App) checkScenarioFile(file ScenarioFile) error {
	if err := checkTemplateKinds(file); err != nil {
		return err
	}
	if err := a.checkTemplates(file.Scenario.Target, file.Templates); err != nil {
		return err
	}
	return core.Check(file.Scenario)
}

// checkTemplates requires every named template to be a JSON object.
func (a *App) checkTemplates(target core.Target, paths TemplatePaths) error {
	// Links read no templates.
	if target == core.TargetLinks {
		return nil
	}
	for _, item := range []struct{ name, path string }{
		{"base", paths.Base},
		{"outbound", paths.Outbound},
		{"urltest", paths.URLTest},
		{"balancer", paths.Balancer},
		{"observatory", paths.Observatory},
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
	return nil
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
	client, err := a.scenarioKind(name)
	if err != nil {
		return nil, err
	}
	if client {
		return nil, fmt.Errorf("%q is a client scenario", name)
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
	clients, err := a.Store.ClientScenarios()
	if err != nil {
		return err
	}
	if slices.Contains(clients, name) {
		return fmt.Errorf("the name %q is used by a client scenario", name)
	}
	if err := a.CheckScenarioData(data); err != nil {
		return err
	}
	return a.Store.SaveScenarioData(name, data)
}

// DeleteScenario removes a scenario of either kind that no build uses.
func (a *App) DeleteScenario(name string) error {
	client, err := a.scenarioKind(name)
	if err != nil {
		return err
	}
	builds, err := a.Store.Builds()
	if err != nil {
		return err
	}
	if users := scenarioUsers(builds, name); len(users) > 0 {
		return fmt.Errorf("scenario %q is used by builds: %s", name, strings.Join(users, ", "))
	}
	if client {
		return a.Store.DeleteClientScenario(name)
	}
	return a.Store.DeleteScenario(name)
}

// ListTemplates returns the paths of the stored templates in order.
func (a *App) ListTemplates() ([]string, error) {
	return a.Store.Templates()
}
