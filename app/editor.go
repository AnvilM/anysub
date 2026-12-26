package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"anysub/core"
)

// SourceNodes are the outbounds of one source for an editor.
type SourceNodes struct {
	Source      string
	Nodes       []core.NodeInfo
	Unsupported []UnsupportedNode
	Ready       bool  // the content is a ready config, so there are no outbounds
	Err         error // why the source cannot be read
}

// UnsupportedNode is a node the target refuses.
type UnsupportedNode struct {
	core.NodeInfo
	Reason string
}

// EditorNodes lists the outbounds of the sources for a target and templates.
// Each source is evaluated alone, so that the duplicates of another one hide
// nothing.
func (a *App) EditorNodes(ctx context.Context, sources []string, target core.Target, paths TemplatePaths) ([]SourceNodes, error) {
	// A template that cannot be used only loses its reserved tags here; the
	// analysis of the scenario reports it.
	templates, err := a.loadTemplates(ScenarioFile{Scenario: core.Scenario{Target: target}, Templates: paths})
	if err != nil {
		templates = core.Templates{}
	}
	var result []SourceNodes
	for _, name := range sources {
		item := SourceNodes{Source: name}
		data, err := a.Store.Content(name)
		switch {
		case err != nil:
			item.Err = err
		case json.Valid(data):
			item.Ready = true
		default:
			list, err := core.Nodes(ctx, core.Request{
				Inputs:    []core.Input{{Source: name, Data: data}},
				Scenario:  core.Scenario{Target: target},
				Templates: templates,
			}, nil)
			if canceled := ctx.Err(); canceled != nil {
				return nil, canceled
			}
			item.Nodes, item.Err = list.Nodes, err
			reasons := map[string]string{}
			for _, w := range list.Warnings {
				if w.Code == core.WarningNodeUnsupported {
					reasons[w.Tag] = w.Message
				}
			}
			for _, node := range list.Unsupported {
				item.Unsupported = append(item.Unsupported, UnsupportedNode{NodeInfo: node, Reason: reasons[node.Tag]})
			}
		}
		result = append(result, item)
	}
	return result, nil
}

// Analysis is what a draft of a client scenario means for the stored content.
type Analysis struct {
	Nodes    []AnalyzedNode // available nodes of the included sources
	Groups   []AnalyzedGroup
	Problems []Problem // they block saving
	Warnings []AnalyzedWarning
	YAML     []byte // the generated scenario; empty while there is a problem
}

// AnalyzedNode is an available node.
type AnalyzedNode struct {
	Ref       NodeRef
	Tag       string
	Type      core.Protocol
	Security  string
	Included  bool
	Groups    []string // its groups, in file order
	Conflicts []SettingConflict
}

// SettingConflict is a setting that the groups of a node give different
// values; Group is the one that wins.
type SettingConflict struct {
	Key, Group string
}

// AnalyzedGroup is a group of the draft. Members and Passing index
// Analysis.Nodes.
type AnalyzedGroup struct {
	Name     string
	Members  []int
	Passing  []int // nodes that pass the filter
	Nested   int   // nested groups that are not empty
	Outbound bool  // it becomes a urltest outbound
}

// AnalyzedWarning is a warning with what it is about.
type AnalyzedWarning struct {
	core.Warning
	Group string
	Node  *NodeRef
}

// Draft is an unsaved client scenario.
type Draft struct {
	Name     string
	Create   bool // the name must be free
	Scenario ClientScenario
}

// AnalyzeDraft evaluates an unsaved client scenario over the sources it
// includes, in the order of their names. It writes nothing and does not fail
// because of the content of the draft: that becomes a problem. A node that
// only a duplicate in another source keeps out of a build shows there as
// missing.
func (a *App) AnalyzeDraft(ctx context.Context, draft Draft) (Analysis, error) {
	var result Analysis
	stored, err := a.Store.Sources()
	if err != nil {
		return result, err
	}
	s := draft.Scenario
	if err := a.checkDraftName(draft); err != nil {
		var problem Problem
		if !errors.As(err, &problem) {
			problem = detailedProblem(ProblemNamesUnreadable, err)
		}
		result.Problems = append(result.Problems, problem)
	}
	var names []string
	for _, name := range sortedNames(stored) {
		choice, listed := s.Include.Sources[name]
		if listed && choice.Mode != SourceNone || !listed && s.Include.OtherSources == SourceAll {
			names = append(names, name)
		}
	}
	inputs, err := a.draftInputs(names)
	if err != nil {
		return result, err
	}
	templates, err := a.loadTemplates(ScenarioFile{Scenario: core.Scenario{Target: s.Target}, Templates: s.Templates})
	if err == nil {
		err = a.checkTemplates(s.Target, s.Templates)
	}
	if err != nil {
		result.Problems = append(result.Problems, detailedProblem(ProblemTemplateInvalid, err))
		templates = core.Templates{}
	}
	list, err := core.Nodes(ctx, core.Request{
		Inputs:    inputs,
		Scenario:  core.Scenario{Target: s.Target},
		Templates: templates,
	}, filterExpressions(s))
	if canceled := ctx.Err(); canceled != nil {
		return result, canceled
	}
	if err != nil {
		result.Problems = append(result.Problems, detailedProblem(ProblemContentInvalid, err))
		return result, nil
	}
	resolveTypedRefs(&s, list.Nodes)
	result.Problems = append(result.Problems, validateClientScenario(s)...)
	reserved, err := reservedProblems(s, templates.Base)
	if err != nil {
		result.Problems = append(result.Problems, detailedProblem(ProblemTemplateInvalid, err))
	}

	r := resolve(s, names, list)
	result.Problems = append(result.Problems, reserved...)
	result.Problems = append(result.Problems, r.problems...)
	for _, node := range r.nodes {
		analyzed := AnalyzedNode{
			Ref:      refOf(node.info),
			Tag:      node.info.Tag,
			Type:     node.info.Type,
			Security: node.info.Security,
			Included: node.included,
		}
		for _, i := range node.groups {
			analyzed.Groups = append(analyzed.Groups, s.Groups[i].Name)
		}
		for _, c := range node.conflicts {
			analyzed.Conflicts = append(analyzed.Conflicts, SettingConflict{Key: c.Key, Group: c.Winner})
		}
		result.Nodes = append(result.Nodes, analyzed)
	}
	for _, group := range r.groups {
		result.Groups = append(result.Groups, AnalyzedGroup{
			Name:     group.group.Name,
			Members:  group.members,
			Passing:  group.passing,
			Nested:   len(group.nested),
			Outbound: s.Target != core.TargetLinks && group.group.URLTest != nil && !group.empty(),
		})
	}
	for _, w := range r.warnings {
		// A source that the draft leaves out keeps its choices in the groups.
		if _, exists := stored[w.Source]; exists && !slices.Contains(names, w.Source) {
			continue
		}
		result.Warnings = append(result.Warnings, AnalyzedWarning(w))
	}
	if len(result.Problems) == 0 {
		yaml, err := a.Store.FormatScenario(r.scenario(s), s.Templates)
		if err != nil {
			return result, err
		}
		result.YAML = yaml
	}
	return result, nil
}

// draftInputs is the link content of the sources. A source without content or
// with a ready config has no outbounds.
func (a *App) draftInputs(names []string) ([]core.Input, error) {
	var inputs []core.Input
	for _, name := range names {
		data, err := a.Store.Content(name)
		if err != nil || json.Valid(data) {
			continue
		}
		inputs = append(inputs, core.Input{Source: name, Data: data})
	}
	return inputs, nil
}

// resolveTypedRefs turns a target typed by hand into a reference: a group of
// that name, else the node with that tag. A text that names neither stays, and
// validation reports it.
func resolveTypedRefs(s *ClientScenario, nodes []core.NodeInfo) {
	resolveRef := func(ref *Ref) *Ref {
		if ref == nil || ref.Text == "" {
			return ref
		}
		if slices.ContainsFunc(s.Groups, func(g Group) bool { return g.Name == ref.Text }) {
			return &Ref{Group: ref.Text}
		}
		for _, node := range nodes {
			if node.Tag == ref.Text {
				found := refOf(node)
				return &Ref{Node: &found}
			}
		}
		return ref
	}
	s.Use = resolveRef(s.Use)
	s.Groups = slices.Clone(s.Groups)
	for i := range s.Groups {
		s.Groups[i].Route = resolveRef(s.Groups[i].Route)
	}
	s.Nodes = slices.Clone(s.Nodes)
	for i := range s.Nodes {
		s.Nodes[i].Route = resolveRef(s.Nodes[i].Route)
	}
}

// detailedProblem is a problem whose sentence wraps the error of another part.
func detailedProblem(code ProblemCode, err error) Problem {
	return newFault(code, err.Error(), "detail", err.Error()).problem("", nil)
}

// checkDraftName requires a valid name, free for a new scenario. A refused name
// is a Problem.
func (a *App) checkDraftName(draft Draft) error {
	if err := CheckName(draft.Name); err != nil {
		return newFault(ProblemNameInvalid, "name: "+err.Error()).problem("", nil)
	}
	ordinary, clients, err := a.scenarioNames()
	if err != nil {
		return err
	}
	switch {
	case slices.Contains(ordinary, draft.Name):
		return newFault(ProblemNameTaken, fmt.Sprintf("the name %q is used by a scenario", draft.Name), "name", draft.Name).problem("", nil)
	case draft.Create && slices.Contains(clients, draft.Name):
		return newFault(ProblemNameTaken, fmt.Sprintf("client scenario %q already exists", draft.Name), "name", draft.Name).problem("", nil)
	}
	return nil
}

// ParseParams reads urltest parameters typed by hand.
func ParseParams(text string) (map[string]any, error) {
	var params map[string]any
	if err := json.Unmarshal([]byte(text), &params); err != nil || params == nil {
		return nil, errors.New("the parameters are not a JSON object")
	}
	return params, nil
}

// ReadClientScenario returns a stored client scenario, secrets included.
func (a *App) ReadClientScenario(name string) (ClientScenario, error) {
	client, err := a.scenarioKind(name)
	if err != nil {
		return ClientScenario{}, err
	}
	if !client {
		return ClientScenario{}, fmt.Errorf("%q is not a client scenario", name)
	}
	return a.Store.ClientScenario(name)
}

// SaveClientScenario stores a draft that passes the checks of spec 4.6.3.
func (a *App) SaveClientScenario(ctx context.Context, draft Draft) error {
	if err := a.checkDraftName(draft); err != nil {
		return err
	}
	s := draft.Scenario
	if hasTypedRef(s) {
		sources, err := a.Store.Sources()
		if err != nil {
			return err
		}
		lists, err := a.EditorNodes(ctx, sortedNames(sources), s.Target, s.Templates)
		if err != nil {
			return err
		}
		var nodes []core.NodeInfo
		for _, list := range lists {
			nodes = append(nodes, list.Nodes...)
		}
		resolveTypedRefs(&s, nodes)
	}
	if err := a.checkClientScenario(s); err != nil {
		return err
	}
	return a.Store.SaveClientScenario(draft.Name, s)
}

func hasTypedRef(s ClientScenario) bool {
	typed := func(ref *Ref) bool { return ref != nil && ref.Text != "" }
	return typed(s.Use) ||
		slices.ContainsFunc(s.Groups, func(g Group) bool { return typed(g.Route) }) ||
		slices.ContainsFunc(s.Nodes, func(n NodeSettings) bool { return typed(n.Route) })
}
