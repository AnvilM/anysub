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
	Target    string `yaml:"target"`
	Templates struct {
		Base        string `yaml:"base"`
		Outbound    string `yaml:"outbound"`
		URLTest     string `yaml:"urltest"`
		Balancer    string `yaml:"balancer"`
		Observatory string `yaml:"observatory"`
	} `yaml:"templates"`
	Select  []string    `yaml:"select"`
	Exclude []string    `yaml:"exclude"`
	Steps   []stepEntry `yaml:"steps"`
	Use     *struct {
		Tag string `yaml:"tag"`
	} `yaml:"use"`
}

// The actions and keys are pointers, so that core can tell which are set.
type stepEntry struct {
	Where    string         `yaml:"where"`
	Override *overrideEntry `yaml:"override"`
	URLTest  *urlTestEntry  `yaml:"urltest"`
	Detour   *detourEntry   `yaml:"detour"`
}

type overrideEntry struct {
	VLESSUUID            *string `yaml:"vless-uuid"`
	SSPass               *string `yaml:"ss-pass"`
	TLSSNI               *string `yaml:"tls-sni"`
	TLSInsecure          *bool   `yaml:"tls-insecure"`
	TLSVerifyNameFromSNI *bool   `yaml:"tls-verify-name-from-sni"`
	ResolveDNS           *bool   `yaml:"resolve-dns"`
}

type urlTestEntry struct {
	Tag    string         `yaml:"tag"`
	Params map[string]any `yaml:"params"`
}

type detourEntry struct {
	Via string `yaml:"via"`
}

// Scenarios returns the names of the scenario files, sorted.
func (s *Store) Scenarios() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, scenariosDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list scenarios: %w", err)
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

	result.Templates = app.TemplatePaths{
		Base:        file.Templates.Base,
		Outbound:    file.Templates.Outbound,
		URLTest:     file.Templates.URLTest,
		Balancer:    file.Templates.Balancer,
		Observatory: file.Templates.Observatory,
	}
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
