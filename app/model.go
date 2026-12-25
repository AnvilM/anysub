package app

import (
	"fmt"
	"regexp"
	"time"

	"anysub/core"
)

// Source is a named subscription. Its content is stored separately.
type Source struct {
	URL, UserAgent, HWID string
	Headers              map[string]string
	Updated              time.Time // last successful import, UTC; zero = unknown
}

// BuildSpec is the pair "sources and scenario" and the path of the result.
type BuildSpec struct {
	Sources  []string
	Scenario string // empty = default scenario
	Output   string
	Validate bool // default true
	Selected *Selection
}

// Selection is the saved choice of the user. A group has a tag only.
type Selection struct {
	Tag, Server string // Server is the address from the subscription
	Port        uint16
	Source      string
}

// ScenarioFile is a stored scenario.
type ScenarioFile struct {
	Scenario  core.Scenario
	Templates TemplatePaths
}

// TemplatePaths names the templates of a scenario; empty = not set.
type TemplatePaths struct {
	Base, Outbound, URLTest, Balancer, Observatory string
}

// Settings are the program settings, with defaults applied.
type Settings struct {
	HTTP    HTTPSettings
	DNS     DNSSettings
	Engines EngineSettings
}

// HTTPSettings are the download settings.
type HTTPSettings struct {
	Timeout         time.Duration
	UserAgent       string
	FollowRedirects bool
	Gzip            bool
}

// DNSSettings are the resolver settings.
type DNSSettings struct {
	Timeout time.Duration
	DoH     []string // JSON API endpoints, tried in order
}

// EngineSettings are the paths of the proxy core binaries.
type EngineSettings struct {
	SingBox, Xray string
}

// maxNameLength is the longest name of a source, scenario or build.
const maxNameLength = 64

var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*$`)

// CheckName checks the name of a source, scenario or build. A valid name is
// safe as a file name. The error does not repeat the name: a URL given in its
// place is a secret.
func CheckName(name string) error {
	if len(name) > maxNameLength || !namePattern.MatchString(name) {
		return fmt.Errorf("invalid name: use up to %d of A-Z a-z 0-9 . _ -, not starting with a dot",
			maxNameLength)
	}
	return nil
}
