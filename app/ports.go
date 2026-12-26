package app

import (
	"context"

	"anysub/core"
)

// Store keeps sources, builds, scenarios, settings, templates, subscription
// contents and results. A missing list is empty.
type Store interface {
	// EditableSettings returns the settings with defaults applied and engine
	// paths as written.
	EditableSettings() (Settings, error)
	SaveSettings(Settings) error
	Sources() (map[string]Source, error)
	SaveSources(map[string]Source) error
	Builds() (map[string]BuildSpec, error)
	SaveBuilds(map[string]BuildSpec) error
	// Scenarios returns the names of the stored scenarios in order.
	Scenarios() ([]string, error)
	Scenario(name string) (ScenarioFile, error)
	// ScenarioData returns the text of a stored scenario.
	ScenarioData(name string) ([]byte, error)
	// ParseScenario reads the text of a scenario; the name is for messages and
	// may be empty.
	ParseScenario(name string, data []byte) (ScenarioFile, error)
	SaveScenarioData(name string, data []byte) error
	DeleteScenario(name string) error
	// ClientScenarios returns the names of the stored client scenarios in
	// order.
	ClientScenarios() ([]string, error)
	ClientScenario(name string) (ClientScenario, error)
	SaveClientScenario(name string, s ClientScenario) error
	DeleteClientScenario(name string) error
	// FormatScenario writes a scenario in the text form of a scenario file.
	FormatScenario(s core.Scenario, templates TemplatePaths) ([]byte, error)
	Template(path string) ([]byte, error)
	// Templates returns the paths of the stored templates in order, such as
	// templates/xray/x.json.
	Templates() ([]string, error)
	Content(source string) ([]byte, error)
	SaveContent(source string, data []byte) error
	// DeleteContent succeeds if there is no content.
	DeleteContent(source string) error
	// WriteResult replaces the file atomically.
	WriteResult(path string, data []byte) error
	// ReadResult reads a result file.
	ReadResult(path string) ([]byte, error)
}

// Fetcher downloads a subscription.
type Fetcher interface {
	Fetch(ctx context.Context, req FetchRequest) ([]byte, error)
}

// FetchRequest describes one download.
type FetchRequest struct {
	URL, UserAgent, HWID string
	Headers              map[string]string
}
