package main

import (
	"anysub/app"
	"anysub/core"
)

// Templates names the templates of a scenario; empty = not set.
type Templates struct {
	Base        string `json:"base"`
	Outbound    string `json:"outbound"`
	URLTest     string `json:"urltest"`
	Balancer    string `json:"balancer"`
	Observatory string `json:"observatory"`
}

// NodeName names a node inside its source.
type NodeName struct {
	Name string `json:"name"`
	N    int    `json:"n"`
}

// NodeRef names a node.
type NodeRef struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	N      int    `json:"n"`
}

// Ref is the target of a route or of use.
type Ref struct {
	Direct bool     `json:"direct"`
	Group  string   `json:"group"`
	Node   *NodeRef `json:"node"`
	Text   string   `json:"text"`
}

// SourceChoice is the choice for one source.
type SourceChoice struct {
	Mode   string     `json:"mode"`
	Except []NodeName `json:"except"`
	Pick   []NodeName `json:"pick"`
}

// SourceSet takes nodes by their source.
type SourceSet struct {
	Sources      map[string]SourceChoice `json:"sources"`
	OtherSources string                  `json:"otherSources"`
}

// Filter narrows the sources taken as a whole.
type Filter struct {
	Type         string   `json:"type"`
	Security     string   `json:"security"`
	NameContains []string `json:"nameContains"`
	Expr         *string  `json:"expr"`
}

// Members says which nodes belong to a group.
type Members struct {
	Sources      map[string]SourceChoice `json:"sources"`
	OtherSources string                  `json:"otherSources"`
	Filter       *Filter                 `json:"filter"`
	Groups       []string                `json:"groups"`
}

// URLTest holds the parameters of a urltest group. Text, if set, is what the
// user typed and replaces Params.
type URLTest struct {
	Params map[string]any `json:"params"`
	Text   *string        `json:"text"`
}

// GroupSettings are the settings of a group or a node; null = no opinion.
type GroupSettings struct {
	VerifyName *bool   `json:"verifyName"`
	UUID       *string `json:"uuid"`
	Pass       *string `json:"pass"`
	SNI        *string `json:"sni"`
	Insecure   *bool   `json:"insecure"`
	ResolveDNS *bool   `json:"resolveDns"`
	Route      *Ref    `json:"route"`
}

// Group is a set of nodes with settings of its own.
type Group struct {
	Name     string        `json:"name"`
	Members  Members       `json:"members"`
	URLTest  *URLTest      `json:"urltest"`
	Settings GroupSettings `json:"settings"`
}

// NodeSettings are the settings of a single node.
type NodeSettings struct {
	Ref      NodeRef       `json:"ref"`
	Settings GroupSettings `json:"settings"`
}

// ClientScenario is a client scenario as the editor holds it.
type ClientScenario struct {
	Target    string         `json:"target"`
	Templates Templates      `json:"templates"`
	Include   SourceSet      `json:"include"`
	Groups    []Group        `json:"groups"`
	Nodes     []NodeSettings `json:"nodes"`
	Use       *Ref           `json:"use"`
}

// Draft is an unsaved client scenario.
type Draft struct {
	Name     string         `json:"name"`
	Create   bool           `json:"create"`
	Scenario ClientScenario `json:"scenario"`
}

// Node is an outbound of a source.
type Node struct {
	Source    string `json:"source"`
	Name      string `json:"name"`
	N         int    `json:"n"`
	Tag       string `json:"tag"`
	Type      string `json:"type"`
	Security  string `json:"security"`
	Transport string `json:"transport"`
	Reason    string `json:"reason"` // why the target refuses it
}

// SourceNodes are the outbounds of one source.
type SourceNodes struct {
	Source      string `json:"source"`
	Nodes       []Node `json:"nodes"`
	Unsupported []Node `json:"unsupported"`
	Ready       bool   `json:"ready"`
	Error       string `json:"error"`
}

// Conflict is a setting with different values in the groups of a node.
type Conflict struct {
	Key   string `json:"key"`
	Group string `json:"group"`
}

// AnalyzedNode is an available node of the draft.
type AnalyzedNode struct {
	Ref       NodeRef    `json:"ref"`
	Tag       string     `json:"tag"`
	Type      string     `json:"type"`
	Security  string     `json:"security"`
	Included  bool       `json:"included"`
	Groups    []string   `json:"groups"`
	Conflicts []Conflict `json:"conflicts"`
}

// AnalyzedGroup is a group of the draft; members and passing index the nodes.
type AnalyzedGroup struct {
	Name     string `json:"name"`
	Members  []int  `json:"members"`
	Passing  []int  `json:"passing"`
	Nested   int    `json:"nested"`
	Outbound bool   `json:"outbound"`
}

// Issue is a problem, which blocks saving, or a warning.
type Issue struct {
	Code    string            `json:"code"` // of a problem or a warning
	Args    map[string]string `json:"args"`
	Group   string            `json:"group"`
	Node    *NodeRef          `json:"node"`
	Source  string            `json:"source"`
	Message string            `json:"message"`
}

// Analysis is what a draft means for the stored content.
type Analysis struct {
	Nodes    []AnalyzedNode  `json:"nodes"`
	Groups   []AnalyzedGroup `json:"groups"`
	Problems []Issue         `json:"problems"`
	Warnings []Issue         `json:"warnings"`
	YAML     string          `json:"yaml"`
}

func nodeDTO(n core.NodeInfo, reason string) Node {
	return Node{
		Source:    n.Source,
		Name:      n.Name,
		N:         n.Occurrence,
		Tag:       n.Tag,
		Type:      string(n.Type),
		Security:  n.Security,
		Transport: n.Transport,
		Reason:    reason,
	}
}

func refDTOOfNode(r *app.NodeRef) *NodeRef {
	if r == nil {
		return nil
	}
	return &NodeRef{Source: r.Source, Name: r.Name, N: max(r.N, 1)}
}

func refDTO(r *app.Ref) *Ref {
	if r == nil {
		return nil
	}
	return &Ref{Direct: r.Direct, Group: r.Group, Node: refDTOOfNode(r.Node), Text: r.Text}
}

func (r *Ref) model() *app.Ref {
	if r == nil {
		return nil
	}
	result := &app.Ref{Direct: r.Direct, Group: r.Group, Text: r.Text}
	if r.Node != nil {
		node := app.NodeRef(*r.Node)
		result.Node = &node
	}
	return result
}

func namesDTO(names []app.NodeName) []NodeName {
	result := []NodeName{}
	for _, n := range names {
		result = append(result, NodeName{Name: n.Name, N: max(n.N, 1)})
	}
	return result
}

func namesModel(names []NodeName) []app.NodeName {
	var result []app.NodeName
	for _, n := range names {
		result = append(result, app.NodeName(n))
	}
	return result
}

func choicesDTO(set app.SourceSet) map[string]SourceChoice {
	result := map[string]SourceChoice{}
	for name, c := range set.Sources {
		result[name] = SourceChoice{Mode: string(c.Mode), Except: namesDTO(c.Except), Pick: namesDTO(c.Pick)}
	}
	return result
}

func sourceSetModel(sources map[string]SourceChoice, other string) app.SourceSet {
	set := app.SourceSet{OtherSources: app.SourceMode(other)}
	for name, c := range sources {
		if set.Sources == nil {
			set.Sources = map[string]app.SourceChoice{}
		}
		set.Sources[name] = app.SourceChoice{
			Mode:   app.SourceMode(c.Mode),
			Except: namesModel(c.Except),
			Pick:   namesModel(c.Pick),
		}
	}
	return set
}

func settingsDTO(s app.ClientSettings) GroupSettings {
	return GroupSettings{
		VerifyName: s.VerifyName,
		UUID:       s.UUID,
		Pass:       s.Pass,
		SNI:        s.SNI,
		Insecure:   s.Insecure,
		ResolveDNS: s.ResolveDNS,
		Route:      refDTO(s.Route),
	}
}

func (s GroupSettings) model() app.ClientSettings {
	return app.ClientSettings{
		VerifyName: s.VerifyName,
		UUID:       s.UUID,
		Pass:       s.Pass,
		SNI:        s.SNI,
		Insecure:   s.Insecure,
		ResolveDNS: s.ResolveDNS,
		Route:      s.Route.model(),
	}
}

func clientScenarioDTO(s app.ClientScenario) ClientScenario {
	result := ClientScenario{
		Target:    string(s.Target),
		Templates: Templates(s.Templates),
		Include:   SourceSet{Sources: choicesDTO(s.Include), OtherSources: string(s.Include.OtherSources)},
		Groups:    []Group{},
		Nodes:     []NodeSettings{},
		Use:       refDTO(s.Use),
	}
	for _, g := range s.Groups {
		group := Group{
			Name: g.Name,
			Members: Members{
				Sources:      choicesDTO(g.Members.SourceSet),
				OtherSources: string(g.Members.OtherSources),
				Groups:       list(g.Members.Groups),
			},
			Settings: settingsDTO(g.ClientSettings),
		}
		if f := g.Members.Filter; f != nil {
			group.Members.Filter = &Filter{
				Type:         string(f.Type),
				Security:     f.Security,
				NameContains: list(f.NameContains),
				Expr:         f.Expr,
			}
		}
		if g.URLTest != nil {
			group.URLTest = &URLTest{Params: g.URLTest.Params}
		}
		result.Groups = append(result.Groups, group)
	}
	for _, n := range s.Nodes {
		result.Nodes = append(result.Nodes, NodeSettings{
			Ref:      *refDTOOfNode(&n.Ref),
			Settings: settingsDTO(n.ClientSettings),
		})
	}
	return result
}

// model converts the draft. The problems are what only typed text can have.
func (s ClientScenario) model() (app.ClientScenario, []app.Problem) {
	var problems []app.Problem
	result := app.ClientScenario{
		Target:    core.Target(s.Target),
		Templates: app.TemplatePaths(s.Templates),
		Include:   sourceSetModel(s.Include.Sources, s.Include.OtherSources),
		Use:       s.Use.model(),
	}
	for _, g := range s.Groups {
		group := app.Group{
			Name: g.Name,
			Members: app.Members{
				SourceSet: sourceSetModel(g.Members.Sources, g.Members.OtherSources),
				Groups:    g.Members.Groups,
			},
			ClientSettings: g.Settings.model(),
		}
		if f := g.Members.Filter; f != nil {
			group.Members.Filter = &app.Filter{
				Type:         core.Protocol(f.Type),
				Security:     f.Security,
				NameContains: f.NameContains,
				Expr:         f.Expr,
			}
		}
		if g.URLTest != nil {
			group.URLTest = &app.URLTest{Params: g.URLTest.Params}
			if g.URLTest.Text != nil {
				params, err := app.ParseParams(*g.URLTest.Text)
				if err != nil {
					problems = append(problems, app.Problem{
						Group:   g.Name,
						Code:    app.ProblemParamsNotObject,
						Message: err.Error(),
					})
				}
				group.URLTest.Params = params
			}
		}
		result.Groups = append(result.Groups, group)
	}
	for _, n := range s.Nodes {
		result.Nodes = append(result.Nodes, app.NodeSettings{
			Ref:                 app.NodeRef(n.Ref),
			ClientSettings: n.Settings.model(),
		})
	}
	return result, problems
}

func problemDTO(p app.Problem) Issue {
	return Issue{
		Code:    string(p.Code),
		Args:    args(p.Args),
		Group:   p.Group,
		Node:    refDTOOfNode(p.Node),
		Message: p.Message,
	}
}

// args is never nil, so that the frontend always gets an object.
func args(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	return values
}

// analysisDTO converts an analysis; extra are the problems of typed text.
func analysisDTO(a app.Analysis, extra []app.Problem) Analysis {
	result := Analysis{
		Nodes:    []AnalyzedNode{},
		Groups:   []AnalyzedGroup{},
		Problems: []Issue{},
		Warnings: []Issue{},
		YAML:     string(a.YAML),
	}
	for _, n := range a.Nodes {
		node := AnalyzedNode{
			Ref:       *refDTOOfNode(&n.Ref),
			Tag:       n.Tag,
			Type:      string(n.Type),
			Security:  n.Security,
			Included:  n.Included,
			Groups:    list(n.Groups),
			Conflicts: []Conflict{},
		}
		for _, c := range n.Conflicts {
			node.Conflicts = append(node.Conflicts, Conflict{Key: c.Key, Group: c.Group})
		}
		result.Nodes = append(result.Nodes, node)
	}
	for _, g := range a.Groups {
		result.Groups = append(result.Groups, AnalyzedGroup{
			Name:     g.Name,
			Members:  list(g.Members),
			Passing:  list(g.Passing),
			Nested:   g.Nested,
			Outbound: g.Outbound,
		})
	}
	for _, p := range extra {
		result.Problems = append(result.Problems, problemDTO(p))
		result.YAML = ""
	}
	for _, p := range a.Problems {
		result.Problems = append(result.Problems, problemDTO(p))
	}
	for _, w := range a.Warnings {
		values := args(nil)
		if w.Tag != "" {
			values["tag"] = w.Tag
		}
		result.Warnings = append(result.Warnings, Issue{
			Code:    string(w.Code),
			Args:    values,
			Group:   w.Group,
			Node:    refDTOOfNode(w.Node),
			Source:  w.Source,
			Message: w.Message,
		})
	}
	return result
}
