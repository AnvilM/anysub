package app

import (
	"context"
	"errors"
	"fmt"

	"anysub/core"
)

// Preview returns the nodes and groups a build would produce with its saved
// selection. Nothing is validated or written.
func (a *App) Preview(ctx context.Context, build string) ([]core.NodeInfo, []core.Warning, error) {
	outcome, err := a.RunBuild(ctx, build, "", true)
	return outcome.Nodes, outcome.Warnings, err
}

// Generate downloads subscriptions without saving them and generates from them.
// The sources are named url1, url2 and so on, after the position of the URL.
// The result is written to output; with an empty output or in a dry run it is
// only returned. A dry run does not validate. The outcome holds the warnings
// also together with an error.
func (a *App) Generate(ctx context.Context, urls []string, scenario, output string, dryRun bool) (Outcome, error) {
	var outcome Outcome
	if len(urls) == 0 {
		return outcome, errors.New("no URL to generate from")
	}
	// A missing scenario is reported before anything is downloaded.
	if scenario != "" {
		if _, err := a.scenarioTarget(scenario); err != nil {
			return outcome, err
		}
	}
	j := &job{resolver: cached(a.Resolver)}

	var contents []sourceContent
	var names []string
	for i, url := range urls {
		name := fmt.Sprintf("url%d", i+1)
		names = append(names, name)
		content, warnings, err := a.download(ctx, name, Source{URL: url})
		if canceled := ctx.Err(); canceled != nil {
			outcome.Warnings = j.warnings
			return outcome, canceled
		}
		if err != nil {
			j.warnings = append(j.warnings, warnings...)
			j.warnings = append(j.warnings, core.Warning{
				Code:    core.WarningSourceSkipped,
				Message: "the source is skipped: " + err.Error(),
				Source:  name,
			})
			continue
		}
		// The warnings of an accepted source come again from the build.
		contents = append(contents, sourceContent{source: name, data: content.data, kind: content.kind})
	}
	if err := j.setContents(contents, len(urls)); err != nil {
		outcome.Warnings = j.warnings
		return outcome, err
	}

	if err := a.loadScenario(ctx, j, scenario, names); err != nil {
		outcome.Warnings = j.warnings
		return outcome, err
	}

	var err error
	outcome.Result, err = j.generate(ctx, "")
	if err != nil || dryRun {
		return outcome, err
	}
	if err := a.validate(ctx, j.scenario.Target, &outcome); err != nil {
		return outcome, err
	}
	if output == "" {
		return outcome, nil
	}
	if err := a.Store.WriteResult(output, outcome.Output); err != nil {
		return outcome, err
	}
	outcome.Path = output
	return outcome, nil
}
