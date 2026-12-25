package app

import "context"

// Store keeps sources, builds, scenarios, settings, templates, subscription
// contents and results. A missing list is empty.
type Store interface {
	Settings() (Settings, error)
	Sources() (map[string]Source, error)
	SaveSources(map[string]Source) error
	Builds() (map[string]BuildSpec, error)
	SaveBuilds(map[string]BuildSpec) error
	// Scenarios returns the names of the stored scenarios in order.
	Scenarios() ([]string, error)
	Scenario(name string) (ScenarioFile, error)
	Template(path string) ([]byte, error)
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
