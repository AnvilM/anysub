package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"anysub/core"
)

// job is everything one generation needs, already loaded.
type job struct {
	scenario  core.Scenario
	templates core.Templates
	inputs    []core.Input
	ready     []byte // a ready config to output as is; nil = generate
	resolver  core.Resolver
	warnings  []core.Warning // raised while loading
}

// sourceContent is the decoded content of one source.
type sourceContent struct {
	source string
	data   []byte
	kind   contentKind
}

// generate runs the job with the selected tag. The result holds the warnings
// also together with an error.
func (j *job) generate(ctx context.Context, use string) (core.Result, error) {
	if j.ready != nil {
		result := core.Result{Output: j.ready, Warnings: j.warnings}
		if use != "" {
			result.Warnings = append(result.Warnings, core.Warning{
				Code:    core.WarningUseNotFound,
				Message: "use: a ready config has no outbounds to select",
				Tag:     use,
			})
		}
		return result, ctx.Err()
	}
	result, err := core.Build(ctx, core.Request{
		Inputs:    j.inputs,
		Scenario:  j.scenario,
		Templates: j.templates,
		Resolver:  j.resolver,
		Use:       use,
	})
	result.Warnings = append(append([]core.Warning(nil), j.warnings...), result.Warnings...)
	return result, err
}

// setContents applies the rule of ready configs. total is the number of sources
// asked for, including those that gave no content.
func (j *job) setContents(contents []sourceContent, total int) error {
	for _, content := range contents {
		switch {
		case content.kind != kindConfig:
			j.inputs = append(j.inputs, core.Input{Source: content.source, Data: content.data})
		case total == 1:
			j.ready = content.data
			j.warnings = append(j.warnings, core.Warning{
				Code:    core.WarningScenarioNotApplied,
				Message: "the source returned a ready config, the scenario is not applied",
				Source:  content.source,
			})
		default:
			j.warnings = append(j.warnings, core.Warning{
				Code:    core.WarningSourceSkipped,
				Message: "a ready config is not merged with other sources, the source is skipped",
				Source:  content.source,
			})
		}
	}
	if j.ready == nil && len(j.inputs) == 0 {
		return errors.New("no source left to build from")
	}
	return nil
}

// loadBuild loads the stored content of the sources of a build, then its
// scenario. The job is returned also with an error, for its warnings.
func (a *App) loadBuild(ctx context.Context, build BuildSpec) (*job, error) {
	j := &job{resolver: cached(a.Resolver)}
	if err := a.loadSources(j, build.Sources); err != nil {
		return j, err
	}
	return j, a.loadScenario(ctx, j, build.Scenario, build.Sources)
}

// loadSources adds the stored content of the sources to the job.
//
// INV APP-2: only stored content is used; nothing is downloaded.
func (a *App) loadSources(j *job, names []string) error {
	sources, err := a.Store.Sources()
	if err != nil {
		return err
	}
	var contents []sourceContent
	for _, name := range names {
		if _, exists := sources[name]; !exists {
			// The name comes from a hand-written file and may be a secret.
			if err := CheckName(name); err != nil {
				return fmt.Errorf("source of the build: %w", err)
			}
			return fmt.Errorf("source %q does not exist", name)
		}
		data, err := a.Store.Content(name)
		if err != nil {
			return err
		}
		kind := kindLinks
		if json.Valid(data) {
			kind = kindConfig
		}
		contents = append(contents, sourceContent{source: name, data: data, kind: kind})
	}
	return j.setContents(contents, len(names))
}

// loadScenario adds the scenario and the templates its target takes to a job
// that holds the content of the sources. An empty name stands for the default
// scenario. A client scenario is turned into a scenario here.
func (a *App) loadScenario(ctx context.Context, j *job, name string, sources []string) error {
	if name == "" {
		j.scenario = defaultScenario()
		return nil
	}
	client, err := a.scenarioKind(name)
	if err != nil {
		return err
	}
	if !client {
		file, err := a.Store.Scenario(name)
		if err != nil {
			return err
		}
		if j.templates, err = a.loadTemplates(file); err != nil {
			return fmt.Errorf("scenario %q: %w", name, err)
		}
		j.scenario = file.Scenario
		return nil
	}
	stored, err := a.Store.ClientScenario(name)
	if err != nil {
		return err
	}
	if err := a.applyClientScenario(ctx, j, stored, sources); err != nil {
		return fmt.Errorf("client scenario %q: %w", name, err)
	}
	return nil
}

// applyClientScenario generates the scenario of the job from a client
// scenario. A ready config is output as is, so nothing is generated for it.
func (a *App) applyClientScenario(ctx context.Context, j *job, s ClientScenario, sources []string) error {
	if problems := validateClientScenario(s); len(problems) > 0 {
		return problems[0]
	}
	var err error
	j.scenario = core.Scenario{Target: s.Target}
	j.templates, err = a.loadTemplates(ScenarioFile{Scenario: j.scenario, Templates: s.Templates})
	if err != nil || j.ready != nil {
		return err
	}
	list, err := core.Nodes(ctx, core.Request{
		Inputs:    j.inputs,
		Scenario:  j.scenario,
		Templates: j.templates,
	}, filterExpressions(s))
	if err != nil {
		j.warnings = append(j.warnings, list.Warnings...)
		return err
	}
	problems, err := reservedProblems(s, j.templates.Base)
	if err != nil {
		return err
	}
	scenario, warnings, err := generate(s, sources, list)
	if err == nil && len(problems) > 0 {
		err = problems[0]
	}
	if err != nil {
		// Without a build the warnings of core do not come again.
		j.warnings = append(append(j.warnings, list.Warnings...), warnings...)
		return err
	}
	j.warnings = append(j.warnings, warnings...)
	j.scenario = scenario
	return nil
}

// loadTemplates reads the templates that the target of a scenario takes.
func (a *App) loadTemplates(file ScenarioFile) (core.Templates, error) {
	var templates core.Templates
	if err := checkTemplateKinds(file); err != nil {
		return templates, err
	}
	// Links need no templates.
	if file.Scenario.Target == core.TargetLinks {
		return templates, nil
	}
	for _, item := range []struct {
		path string
		into *[]byte
	}{
		{file.Templates.Base, &templates.Base},
		{file.Templates.Outbound, &templates.Outbound},
		{file.Templates.URLTest, &templates.URLTest},
		{file.Templates.Balancer, &templates.Balancer},
		{file.Templates.Observatory, &templates.Observatory},
	} {
		if item.path == "" {
			continue
		}
		data, err := a.Store.Template(item.path)
		if err != nil {
			return core.Templates{}, err
		}
		*item.into = data
	}
	return templates, nil
}

// checkTemplateKinds refuses a template that belongs to another target.
func checkTemplateKinds(file ScenarioFile) error {
	for _, item := range []struct {
		name, path string
		target     core.Target
	}{
		{"urltest", file.Templates.URLTest, core.TargetSingBox},
		{"balancer", file.Templates.Balancer, core.TargetXray},
		{"observatory", file.Templates.Observatory, core.TargetXray},
	} {
		if item.path != "" && file.Scenario.Target != item.target {
			return fmt.Errorf("templates.%s is only for the target %s", item.name, item.target)
		}
	}
	return nil
}
