package service

import (
	"time"

	"anysub/core"
)

// Warning is a problem that did not stop an operation.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Source  string `json:"source"`
	Tag     string `json:"tag"`
}

// Result is the outcome of an operation that can warn and fail at once.
type Result struct {
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// SourceItem is a source without its secrets.
type SourceItem struct {
	Name    string   `json:"name"`
	Updated string   `json:"updated"` // RFC 3339; empty = unknown
	Builds  []string `json:"builds"`
}

// Header is an extra HTTP header of a source.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// SourceInput is a source with its secrets.
type SourceInput struct {
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	UserAgent string   `json:"userAgent"`
	HWID      string   `json:"hwid"`
	Headers   []Header `json:"headers"`
}

// BuildItem is a stored build.
type BuildItem struct {
	Name     string   `json:"name"`
	Sources  []string `json:"sources"`
	Scenario string   `json:"scenario"`
	Output   string   `json:"output"`
	Validate bool     `json:"validate"`
	Target   string   `json:"target"` // empty = the scenario cannot be read
}

// BuildInput is a build as the form gives it.
type BuildInput struct {
	Name     string   `json:"name"`
	Sources  []string `json:"sources"`
	Scenario string   `json:"scenario"`
	Output   string   `json:"output"`
	Validate bool     `json:"validate"`
}

// Node is an outbound of a build.
type Node struct {
	Tag      string   `json:"tag"`
	Type     string   `json:"type"`
	Server   string   `json:"server"`
	Port     int      `json:"port"`
	Members  []string `json:"members"`
	Selected bool     `json:"selected"`
}

// WriteResult is the outcome of writing a build.
type WriteResult struct {
	Path     string    `json:"path"`
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// Outbounds describes a build without its secrets.
type Outbounds struct {
	Nodes    []Node    `json:"nodes"`
	Ready    bool      `json:"ready"` // the source returned a ready config
	TUN      bool      `json:"tun"`
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// PreviewResult is what a build would produce. Config holds secrets.
type PreviewResult struct {
	Nodes    []Node    `json:"nodes"`
	Config   string    `json:"config"`
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// LinksResult is the list of links of a build. Links holds secrets.
type LinksResult struct {
	Links    string    `json:"links"`
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// SessionState is the state of the proxy core.
type SessionState struct {
	Status         string    `json:"status"`
	Build          string    `json:"build"`
	Selected       string    `json:"selected"`
	Engine         string    `json:"engine"`
	Version        string    `json:"version"`
	StartedAt      string    `json:"startedAt"`
	Error          string    `json:"error"`
	TUN            bool      `json:"tun"`
	NeedsElevation bool      `json:"needsElevation"`
	Nodes          []Node    `json:"nodes"`
	Warnings       []Warning `json:"warnings"`
}

// TestItem is the latency of one outbound, or why there is none.
type TestItem struct {
	Build     string `json:"build"`
	Tag       string `json:"tag"`
	LatencyMs *int64 `json:"latencyMs"`
	Error     string `json:"error"`
}

// TestSummary ends a latency test.
type TestSummary struct {
	Notice   string    `json:"notice"`
	Warnings []Warning `json:"warnings"`
	Error    string    `json:"error"`
}

// SettingsData are the program settings.
type SettingsData struct {
	HTTPTimeoutMs   int64    `json:"httpTimeoutMs"`
	UserAgent       string   `json:"userAgent"`
	FollowRedirects bool     `json:"followRedirects"`
	Gzip            bool     `json:"gzip"`
	DNSTimeoutMs    int64    `json:"dnsTimeoutMs"`
	DoH             []string `json:"doh"`
	SingBox         string   `json:"singBox"`
	Xray            string   `json:"xray"`
}

// EngineStatus tells whether an engine is available.
type EngineStatus struct {
	Target  string `json:"target"`
	Found   bool   `json:"found"`
	Version string `json:"version"`
	Error   string `json:"error"`
}

// Prefs are the preferences of the application.
type Prefs struct {
	Theme         string `json:"theme"`
	Build         string `json:"build"`
	CloseToTray   bool   `json:"closeToTray"`
	TestURL       string `json:"testUrl"`
	TestTimeoutMs int64  `json:"testTimeoutMs"`
	TUNConfirmed  bool   `json:"tunConfirmed"`
}

// PlatformInfo describes where the application runs.
type PlatformInfo struct {
	OS        string `json:"os"`
	ConfigDir string `json:"configDir"`
}

func toWarnings(list []core.Warning) []Warning {
	warnings := make([]Warning, 0, len(list))
	for _, w := range list {
		warnings = append(warnings, Warning{Code: string(w.Code), Message: w.Message, Source: w.Source, Tag: w.Tag})
	}
	return warnings
}

func toNodes(list []core.NodeInfo) []Node {
	nodes := make([]Node, 0, len(list))
	for _, n := range list {
		nodes = append(nodes, Node{
			Tag: n.Tag, Type: string(n.Type), Server: n.Server, Port: int(n.Port),
			Members: notNil(n.Members), Selected: n.Selected,
		})
	}
	return nodes
}

func toResult(warnings []core.Warning, err error) Result {
	return Result{Warnings: toWarnings(warnings), Error: errorText(err)}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// notNil makes a slice that JSON writes as an array.
func notNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
