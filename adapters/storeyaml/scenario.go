package storeyaml

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"anysub/app"
	"anysub/core"
)

const (
	scenariosDir = "scenarios"
	scenarioExt  = ".yaml"
)

type scenarioFile struct {
	Target    string         `yaml:"target"`
	Templates templatesEntry `yaml:"templates,omitempty"`
	Select    []string       `yaml:"select,omitempty"`
	Exclude   []string       `yaml:"exclude,omitempty"`
	Steps     []stepEntry    `yaml:"steps,omitempty"`
	Use       *useEntry      `yaml:"use,omitempty"`
}

type templatesEntry struct {
	Base        string `yaml:"base,omitempty"`
	Outbound    string `yaml:"outbound,omitempty"`
	URLTest     string `yaml:"urltest,omitempty"`
	Balancer    string `yaml:"balancer,omitempty"`
	Observatory string `yaml:"observatory,omitempty"`
}

type useEntry struct {
	Tag string `yaml:"tag"`
}

// The actions and keys are pointers, so that core can tell which are set.
type stepEntry struct {
	Override *overrideEntry `yaml:"override,omitempty"`
	URLTest  *urlTestEntry  `yaml:"urltest,omitempty"`
	Detour   *detourEntry   `yaml:"detour,omitempty"`
	Where    string         `yaml:"where,omitempty"`
}

type overrideEntry struct {
	VLESSUUID            *string `yaml:"vless-uuid,omitempty"`
	SSPass               *string `yaml:"ss-pass,omitempty"`
	TLSSNI               *string `yaml:"tls-sni,omitempty"`
	TLSInsecure          *bool   `yaml:"tls-insecure,omitempty"`
	TLSVerifyNameFromSNI *bool   `yaml:"tls-verify-name-from-sni,omitempty"`
	ResolveDNS           *bool   `yaml:"resolve-dns,omitempty"`
}

type urlTestEntry struct {
	Tag    string         `yaml:"tag,omitempty"`
	Params map[string]any `yaml:"params,omitempty"`
}

type detourEntry struct {
	Via string `yaml:"via"`
}

// FormatScenario writes a scenario as the text of a scenario file.
func (s *Store) FormatScenario(scenario core.Scenario, paths app.TemplatePaths) ([]byte, error) {
	file := scenarioFile{
		Target:    string(scenario.Target),
		Templates: templatesEntry(paths),
		Select:    scenario.Select,
		Exclude:   scenario.Exclude,
	}
	if scenario.Use != nil {
		file.Use = &useEntry{Tag: scenario.Use.Tag}
	}
	for _, step := range scenario.Steps {
		entry := stepEntry{Where: step.Where}
		if o := step.Override; o != nil {
			value := overrideEntry(*o)
			entry.Override = &value
		}
		if u := step.URLTest; u != nil {
			entry.URLTest = &urlTestEntry{Tag: u.Tag, Params: u.Params}
		}
		if d := step.Detour; d != nil {
			entry.Detour = &detourEntry{Via: d.Via}
		}
		file.Steps = append(file.Steps, entry)
	}
	return encodeYAML("scenario", file)
}

// Scenarios returns the names of the scenario files, sorted.
func (s *Store) Scenarios() ([]string, error) {
	return s.names(scenariosDir)
}

// names returns the names of the .yaml files of a directory, sorted.
func (s *Store) names(dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", dir, err)
	}
	var names []string
	for _, entry := range entries {
		name, found := strings.CutSuffix(entry.Name(), scenarioExt)
		if found && !entry.IsDir() && app.CheckName(name) == nil {
			names = append(names, name)
		}
	}
	return names, nil
}

// Scenario reads scenarios/<name>.yaml.
func (s *Store) Scenario(name string) (app.ScenarioFile, error) {
	data, err := s.ScenarioData(name)
	if err != nil {
		return app.ScenarioFile{}, err
	}
	return s.ParseScenario(name, data)
}

// scenarioName is the file of a scenario, relative to the configuration
// directory.
func scenarioName(name string) (string, error) {
	if err := app.CheckName(name); err != nil {
		return "", fmt.Errorf("scenario: %w", err)
	}
	return scenariosDir + "/" + name + scenarioExt, nil
}

// ScenarioData reads the text of a scenario.
func (s *Store) ScenarioData(name string) ([]byte, error) {
	file, err := scenarioName(name)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(s.dir, file))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("scenario %q does not exist", name)
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	return data, nil
}

// SaveScenarioData replaces the text of a scenario.
func (s *Store) SaveScenarioData(name string, data []byte) error {
	file, err := scenarioName(name)
	if err != nil {
		return err
	}
	return s.writeInDir(file, data)
}

// DeleteScenario removes a scenario file.
func (s *Store) DeleteScenario(name string) error {
	file, err := scenarioName(name)
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.dir, file)); err != nil {
		return fmt.Errorf("delete %s: %w", file, err)
	}
	return nil
}

// ParseScenario decodes the text of a scenario.
func (s *Store) ParseScenario(name string, data []byte) (app.ScenarioFile, error) {
	var result app.ScenarioFile
	display := "scenario"
	if name != "" {
		display = scenariosDir + "/" + name + scenarioExt
	}
	var file scenarioFile
	if err := decodeYAML(display, data, &file); err != nil {
		return result, err
	}

	result.Templates = app.TemplatePaths(file.Templates)
	result.Scenario = core.Scenario{
		Target:  core.Target(file.Target),
		Select:  file.Select,
		Exclude: file.Exclude,
	}
	if file.Use != nil {
		result.Scenario.Use = &core.Use{Tag: file.Use.Tag}
	}
	for _, entry := range file.Steps {
		result.Scenario.Steps = append(result.Scenario.Steps, entry.step())
	}
	return result, nil
}

func (e stepEntry) step() core.Step {
	step := core.Step{Where: e.Where}
	if o := e.Override; o != nil {
		step.Override = &core.Override{
			VLESSUUID:            o.VLESSUUID,
			SSPass:               o.SSPass,
			TLSSNI:               o.TLSSNI,
			TLSInsecure:          o.TLSInsecure,
			TLSVerifyNameFromSNI: o.TLSVerifyNameFromSNI,
			ResolveDNS:           o.ResolveDNS,
		}
	}
	if u := e.URLTest; u != nil {
		step.URLTest = &core.URLTestStep{Tag: u.Tag, Params: u.Params}
	}
	if d := e.Detour; d != nil {
		step.Detour = &core.DetourStep{Via: d.Via}
	}
	return step
}

// ScenarioPath is the file of the scenario of this name.
func (s *Store) ScenarioPath(name string) string {
	return filepath.Join(s.dir, scenariosDir, name+scenarioExt)
}
