package core

import (
	"context"
	"errors"

	"anysub/core/export"
	"anysub/core/model"
	"anysub/core/parse"
	"anysub/core/pipeline"
)

// Build turns the subscriptions of a request into a config or a list of links. The result holds
// the collected warnings also together with an error; Output and Nodes are
// then empty.
//
// INV COR-1: everything comes from the request and leaves in the result; no
// files, network, logs or state kept between calls.
func Build(ctx context.Context, req Request) (Result, error) {
	var result Result
	if err := ctx.Err(); err != nil {
		return result, err
	}
	scenario, err := pipeline.Compile(req.Scenario)
	if err != nil {
		return result, err
	}

	// Links need no templates.
	var templates *export.Templates
	options := pipeline.Options{Resolver: req.Resolver, Use: req.Use}
	if req.Scenario.Target != TargetLinks {
		if templates, err = export.DecodeTemplates(req.Templates); err != nil {
			return result, err
		}
		if options.Reserved, err = templates.BaseTags(); err != nil {
			return result, err
		}
		if options.GroupTag, err = templates.GroupTag(req.Scenario.Target); err != nil {
			return result, err
		}
	}

	// INV COR-2: parsing comes first and export last.
	var nodes []*model.Node
	for _, input := range req.Inputs {
		parsed, warnings := parse.Parse(input)
		nodes = append(nodes, parsed...)
		result.Warnings = append(result.Warnings, warnings...)
	}
	if len(nodes) == 0 {
		return result, errors.New("no nodes in the sources")
	}
	output, err := pipeline.Run(ctx, scenario, nodes, options)
	result.Warnings = append(result.Warnings, output.Warnings...)
	if err != nil {
		return result, err
	}

	data, warnings, err := render(req.Scenario.Target, templates, output)
	result.Warnings = append(result.Warnings, warnings...)
	if err != nil {
		return result, err
	}
	result.Output = data
	result.Nodes = describe(output.Nodes, output.Selected)
	return result, nil
}

// render writes the output of the target. Templates are nil for links.
func render(target Target, templates *export.Templates, output pipeline.Output) ([]byte, []Warning, error) {
	switch target {
	case TargetSingBox:
		data, err := templates.SingBox(output.Nodes, output.Selected)
		return data, nil, err
	case TargetXray:
		return templates.Xray(output.Nodes, output.Selected)
	default:
		// Compile accepts no other target than links here.
		data, err := export.Links(output.Nodes)
		return data, nil, err
	}
}

// Check validates a scenario and compiles all its expressions.
func Check(s Scenario) error {
	_, err := pipeline.Compile(s)
	return err
}

// describe lists nodes and groups without their secrets.
func describe(nodes []*model.Node, selected *model.Node) []NodeInfo {
	infos := make([]NodeInfo, 0, len(nodes))
	for _, node := range nodes {
		info := NodeInfo{
			Tag:          node.Tag,
			Type:         node.Protocol,
			Server:       node.Server,
			Port:         node.Port,
			Source:       node.Source,
			Selected:     node == selected,
			OriginServer: node.OriginServer,
		}
		if node.Group != nil {
			for _, member := range node.Group.Members {
				info.Members = append(info.Members, member.Tag)
			}
		}
		infos = append(infos, info)
	}
	return infos
}
