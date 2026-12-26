package main

import (
	"context"

	"anysub/app"
	"anysub/core"
)

// ScenariosService exposes both kinds of scenarios and the editor.
type ScenariosService struct{ h *holder }

// Scenario is a stored scenario of either kind.
type Scenario struct {
	Name    string   `json:"name"`
	Client  bool     `json:"client"`
	Target  string   `json:"target"`
	Builds  []string `json:"builds"`
	Sources []string `json:"sources"`
	Error   string   `json:"error"`
}

// ScenarioText is an ordinary scenario as text.
type ScenarioText struct {
	Text string `json:"text"`
	Path string `json:"path"`
}

// List returns the scenarios.
func (s *ScenariosService) List() ([]Scenario, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	infos, err := a.ListScenarios()
	if err != nil {
		return nil, err
	}
	result := []Scenario{}
	for _, i := range infos {
		result = append(result, Scenario{
			Name:    i.Name,
			Client:  i.Client,
			Target:  string(i.Target),
			Builds:  list(i.Builds),
			Sources: list(i.Sources),
			Error:   errorText(i.Err),
		})
	}
	return result, nil
}

// Templates returns the paths of the stored templates.
func (s *ScenariosService) Templates() ([]string, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	paths, err := a.ListTemplates()
	return list(paths), err
}

// ReadText returns an ordinary scenario.
func (s *ScenariosService) ReadText(name string) (ScenarioText, error) {
	a, err := s.h.use()
	if err != nil {
		return ScenarioText{}, err
	}
	data, err := a.ReadScenario(name)
	if err != nil {
		return ScenarioText{}, err
	}
	return ScenarioText{Text: string(data), Path: s.h.store.ScenarioPath(name)}, nil
}

// CheckText checks the text of a scenario.
func (s *ScenariosService) CheckText(text string) error {
	a, err := s.h.use()
	if err != nil {
		return err
	}
	return a.CheckScenarioData([]byte(text))
}

// SaveText stores a valid ordinary scenario.
func (s *ScenariosService) SaveText(name, text string) error {
	return s.h.mutate(func(a *app.App) error { return a.SaveScenario(name, []byte(text)) })
}

// Delete removes a scenario of either kind that no build uses.
func (s *ScenariosService) Delete(name string) error {
	return s.h.mutate(func(a *app.App) error { return a.DeleteScenario(name) })
}

// ReadClient returns a client scenario, secrets included, for the editor.
func (s *ScenariosService) ReadClient(name string) (ClientScenario, error) {
	a, err := s.h.use()
	if err != nil {
		return ClientScenario{}, err
	}
	stored, err := a.ReadClientScenario(name)
	if err != nil {
		return ClientScenario{}, err
	}
	return clientScenarioDTO(stored), nil
}

// SaveClient stores the draft of a client scenario.
func (s *ScenariosService) SaveClient(ctx context.Context, draft Draft) error {
	converted, problems := draft.Scenario.model()
	if len(problems) > 0 {
		return problems[0]
	}
	return s.h.mutate(func(a *app.App) error {
		return a.SaveClientScenario(ctx, app.Draft{Name: draft.Name, Create: draft.Create, Scenario: converted})
	})
}

// EditorNodes lists the outbounds of the sources; all sources if none is named.
func (s *ScenariosService) EditorNodes(ctx context.Context, sources []string, target string, templates Templates) ([]SourceNodes, error) {
	a, err := s.h.use()
	if err != nil {
		return nil, err
	}
	if len(sources) == 0 {
		stored, err := a.ListSources()
		if err != nil {
			return nil, err
		}
		for _, source := range stored {
			sources = append(sources, source.Name)
		}
	}
	lists, err := a.EditorNodes(ctx, sources, core.Target(target), app.TemplatePaths(templates))
	if err != nil {
		return nil, err
	}
	result := []SourceNodes{}
	for _, l := range lists {
		item := SourceNodes{
			Source:      l.Source,
			Ready:       l.Ready,
			Error:       errorText(l.Err),
			Nodes:       []Node{},
			Unsupported: []Node{},
		}
		for _, n := range l.Nodes {
			item.Nodes = append(item.Nodes, nodeDTO(n, ""))
		}
		for _, n := range l.Unsupported {
			item.Unsupported = append(item.Unsupported, nodeDTO(n.NodeInfo, n.Reason))
		}
		result = append(result, item)
	}
	return result, nil
}

// Analyze evaluates an unsaved draft. It writes nothing.
//
// INV DSK-1: membership, problems and the YAML come from app.
func (s *ScenariosService) Analyze(ctx context.Context, draft Draft) (Analysis, error) {
	a, err := s.h.use()
	if err != nil {
		return Analysis{}, err
	}
	converted, problems := draft.Scenario.model()
	analysis, err := a.AnalyzeDraft(ctx, app.Draft{Name: draft.Name, Create: draft.Create, Scenario: converted})
	if err != nil {
		return Analysis{}, err
	}
	return analysisDTO(analysis, problems), nil
}
