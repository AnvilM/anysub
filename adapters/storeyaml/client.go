package storeyaml

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"anysub/app"
	"anysub/core"
)

const clientScenariosDir = "client-scenarios"

type clientFile struct {
	Target    string         `yaml:"target"`
	Templates templatesEntry `yaml:"templates,omitempty"`
	Include   sourceSetEntry `yaml:"include,omitempty"`
	Groups    []groupEntry   `yaml:"groups,omitempty"`
	Nodes     []nodeEntry    `yaml:"nodes,omitempty"`
	Use       *refEntry      `yaml:"use,omitempty"`
}

type sourceSetEntry struct {
	Sources      map[string]choiceEntry `yaml:"sources,omitempty"`
	OtherSources string                 `yaml:"other_sources,omitempty"`
}

type choiceEntry struct {
	Mode   string          `yaml:"mode"`
	Except []nodeNameEntry `yaml:"except,omitempty"`
	Pick   []nodeNameEntry `yaml:"pick,omitempty"`
}

type nodeNameEntry struct {
	Name string `yaml:"name"`
	N    int    `yaml:"n,omitempty"`
}

type nodeRefEntry struct {
	Source string `yaml:"source"`
	Name   string `yaml:"name"`
	N      int    `yaml:"n,omitempty"`
}

// refEntry is the target of a route or of use: the word direct, {group} or
// {node}.
type refEntry struct {
	Direct bool
	Group  string
	Node   *app.NodeRef
}

func refOf(entry *refEntry) *app.Ref {
	if entry == nil {
		return nil
	}
	return &app.Ref{Direct: entry.Direct, Group: entry.Group, Node: entry.Node}
}

func entryOf(ref *app.Ref) *refEntry {
	if ref == nil {
		return nil
	}
	return &refEntry{Direct: ref.Direct, Group: ref.Group, Node: ref.Node}
}

type refMapping struct {
	Group string        `yaml:"group,omitempty"`
	Node  *nodeRefEntry `yaml:"node,omitempty"`
}

// UnmarshalYAML checks the keys itself: Node.Decode does not refuse unknown
// ones.
func (r *refEntry) UnmarshalYAML(node *yaml.Node) error {
	invalid := fmt.Errorf("line %d: invalid target", node.Line)
	switch {
	case node.Kind == yaml.ScalarNode && node.Value == "direct":
		r.Direct = true
		return nil
	case node.Kind != yaml.MappingNode || !onlyKeys(node, "group", "node"):
		return invalid
	}
	for i := 1; i < len(node.Content); i += 2 {
		value := node.Content[i]
		if node.Content[i-1].Value == "node" &&
			(value.Kind != yaml.MappingNode || !onlyKeys(value, "source", "name", "n")) {
			return invalid
		}
	}
	var mapping refMapping
	if err := node.Decode(&mapping); err != nil {
		return invalid
	}
	r.Group = mapping.Group
	if mapping.Node != nil {
		ref := app.NodeRef(*mapping.Node)
		r.Node = &ref
	}
	return nil
}

// MarshalYAML implements yaml.Marshaler.
func (r refEntry) MarshalYAML() (any, error) {
	if r.Direct {
		return "direct", nil
	}
	mapping := refMapping{Group: r.Group}
	if r.Node != nil {
		node := nodeRefEntry(*r.Node)
		mapping.Node = &node
	}
	return mapping, nil
}

func onlyKeys(mapping *yaml.Node, allowed ...string) bool {
	seen := map[string]bool{}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key := mapping.Content[i].Value
		known := false
		for _, name := range allowed {
			known = known || key == name
		}
		if !known || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

type settingsEntry struct {
	VerifyName *bool     `yaml:"verify_name,omitempty"`
	UUID       *string   `yaml:"uuid,omitempty"`
	Pass       *string   `yaml:"pass,omitempty"`
	SNI        *string   `yaml:"sni,omitempty"`
	Insecure   *bool     `yaml:"insecure,omitempty"`
	ResolveDNS *bool     `yaml:"resolve_dns,omitempty"`
	Route      *refEntry `yaml:"route,omitempty"`
}

func (e settingsEntry) settings() app.ClientSettings {
	return app.ClientSettings{
		VerifyName: e.VerifyName, UUID: e.UUID, Pass: e.Pass, SNI: e.SNI,
		Insecure: e.Insecure, ResolveDNS: e.ResolveDNS, Route: refOf(e.Route),
	}
}

func settingsOf(s app.ClientSettings) settingsEntry {
	return settingsEntry{
		VerifyName: s.VerifyName, UUID: s.UUID, Pass: s.Pass, SNI: s.SNI,
		Insecure: s.Insecure, ResolveDNS: s.ResolveDNS, Route: entryOf(s.Route),
	}
}

type groupEntry struct {
	Name     string        `yaml:"name"`
	Members  membersEntry  `yaml:"members,omitempty"`
	URLTest  *testEntry    `yaml:"urltest,omitempty"`
	Settings settingsEntry `yaml:",inline"`
}

type membersEntry struct {
	Sources      map[string]choiceEntry `yaml:"sources,omitempty"`
	OtherSources string                 `yaml:"other_sources,omitempty"`
	Filter       *filterEntry           `yaml:"filter,omitempty"`
	Groups       []string               `yaml:"groups,omitempty"`
}

type filterEntry struct {
	Type         string   `yaml:"type,omitempty"`
	Security     string   `yaml:"security,omitempty"`
	NameContains []string `yaml:"name_contains,omitempty"`
	Expr         *string  `yaml:"expr,omitempty"`
}

type testEntry struct {
	Params map[string]any `yaml:"params,omitempty"`
}

type nodeEntry struct {
	Ref      nodeRefEntry  `yaml:"ref"`
	Settings settingsEntry `yaml:",inline"`
}

func sourceSet(sources map[string]choiceEntry, other string) app.SourceSet {
	set := app.SourceSet{OtherSources: app.SourceMode(other)}
	if len(sources) > 0 {
		set.Sources = map[string]app.SourceChoice{}
	}
	names := func(list []nodeNameEntry) []app.NodeName {
		var result []app.NodeName
		for _, node := range list {
			result = append(result, app.NodeName(node))
		}
		return result
	}
	for name, choice := range sources {
		set.Sources[name] = app.SourceChoice{
			Mode:   app.SourceMode(choice.Mode),
			Except: names(choice.Except),
			Pick:   names(choice.Pick),
		}
	}
	return set
}

func sourceEntries(set app.SourceSet) map[string]choiceEntry {
	if len(set.Sources) == 0 {
		return nil
	}
	names := func(list []app.NodeName) []nodeNameEntry {
		var result []nodeNameEntry
		for _, node := range list {
			result = append(result, nodeNameEntry(node))
		}
		return result
	}
	entries := map[string]choiceEntry{}
	for name, choice := range set.Sources {
		entries[name] = choiceEntry{
			Mode:   string(choice.Mode),
			Except: names(choice.Except),
			Pick:   names(choice.Pick),
		}
	}
	return entries
}

func clientScenarioName(name string) (string, error) {
	if err := app.CheckName(name); err != nil {
		return "", fmt.Errorf("client scenario: %w", err)
	}
	return clientScenariosDir + "/" + name + scenarioExt, nil
}

// ClientScenarios returns the names of the client scenario files, sorted.
func (s *Store) ClientScenarios() ([]string, error) {
	return s.names(clientScenariosDir)
}

// ClientScenario reads client-scenarios/<name>.yaml.
func (s *Store) ClientScenario(name string) (app.ClientScenario, error) {
	var result app.ClientScenario
	path, err := clientScenarioName(name)
	if err != nil {
		return result, err
	}
	data, err := os.ReadFile(filepath.Join(s.dir, path))
	if errors.Is(err, fs.ErrNotExist) {
		return result, fmt.Errorf("client scenario %q does not exist", name)
	}
	if err != nil {
		return result, fmt.Errorf("read %s: %w", path, err)
	}
	var file clientFile
	if err := decodeYAML(path, data, &file); err != nil {
		return result, err
	}

	result.Target = core.Target(file.Target)
	result.Templates = app.TemplatePaths(file.Templates)
	result.Include = sourceSet(file.Include.Sources, file.Include.OtherSources)
	result.Use = refOf(file.Use)
	for _, entry := range file.Groups {
		group := app.Group{
			Name: entry.Name,
			Members: app.Members{
				SourceSet: sourceSet(entry.Members.Sources, entry.Members.OtherSources),
				Groups:    entry.Members.Groups,
			},
			ClientSettings: entry.Settings.settings(),
		}
		if f := entry.Members.Filter; f != nil {
			group.Members.Filter = &app.Filter{
				Type:         core.Protocol(f.Type),
				Security:     f.Security,
				NameContains: f.NameContains,
				Expr:         f.Expr,
			}
		}
		if entry.URLTest != nil {
			group.URLTest = &app.URLTest{Params: entry.URLTest.Params}
		}
		result.Groups = append(result.Groups, group)
	}
	for _, entry := range file.Nodes {
		result.Nodes = append(result.Nodes, app.NodeSettings{
			Ref:      app.NodeRef(entry.Ref),
			ClientSettings: entry.Settings.settings(),
		})
	}
	return result, nil
}

// SaveClientScenario replaces a client scenario file. It may hold secrets, and
// like every file of the store it has mode 0600.
func (s *Store) SaveClientScenario(name string, scenario app.ClientScenario) error {
	path, err := clientScenarioName(name)
	if err != nil {
		return err
	}
	file := clientFile{
		Target:    string(scenario.Target),
		Templates: templatesEntry(scenario.Templates),
		Include: sourceSetEntry{
			Sources:      sourceEntries(scenario.Include),
			OtherSources: string(scenario.Include.OtherSources),
		},
		Use: entryOf(scenario.Use),
	}
	for _, group := range scenario.Groups {
		entry := groupEntry{
			Name: group.Name,
			Members: membersEntry{
				Sources:      sourceEntries(group.Members.SourceSet),
				OtherSources: string(group.Members.OtherSources),
				Groups:       group.Members.Groups,
			},
			Settings: settingsOf(group.ClientSettings),
		}
		if f := group.Members.Filter; f != nil {
			entry.Members.Filter = &filterEntry{
				Type:         string(f.Type),
				Security:     f.Security,
				NameContains: f.NameContains,
				Expr:         f.Expr,
			}
		}
		if group.URLTest != nil {
			entry.URLTest = &testEntry{Params: group.URLTest.Params}
		}
		file.Groups = append(file.Groups, entry)
	}
	for _, node := range scenario.Nodes {
		file.Nodes = append(file.Nodes, nodeEntry{Ref: nodeRefEntry(node.Ref), Settings: settingsOf(node.ClientSettings)})
	}
	return s.writeYAML(path, file)
}

// DeleteClientScenario removes a client scenario file.
func (s *Store) DeleteClientScenario(name string) error {
	path, err := clientScenarioName(name)
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.dir, path)); err != nil {
		return fmt.Errorf("delete %s: %w", path, err)
	}
	return nil
}
