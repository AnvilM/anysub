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

	templates, reserved, err := decodeTemplates(req.Scenario.Target, req.Templates)
	if err != nil {
		return result, err
	}
	options := pipeline.Options{Reserved: reserved, Resolver: req.Resolver, Use: req.Use}
	if templates != nil {
		if options.GroupTag, err = templates.GroupTag(req.Scenario.Target); err != nil {
			return result, err
		}
	}

	// INV COR-2: parsing comes first and export last.
	nodes, warnings := parseInputs(req.Inputs)
	result.Warnings = warnings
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

// decodeTemplates returns the templates of the target and the outbound tags
// its base template reserves. Links need no templates: both are then nil.
func decodeTemplates(target Target, raw Templates) (*export.Templates, []string, error) {
	if target == TargetLinks {
		return nil, nil, nil
	}
	templates, err := export.DecodeTemplates(raw)
	if err != nil {
		return nil, nil, err
	}
	reserved, err := templates.BaseTags()
	if err != nil {
		return nil, nil, err
	}
	return templates, reserved, nil
}

// parseInputs parses the subscriptions in their order.
func parseInputs(inputs []Input) ([]*model.Node, []Warning) {
	var nodes []*model.Node
	var warnings []Warning
	for _, input := range inputs {
		parsed, more := parse.Parse(input)
		nodes = append(nodes, parsed...)
		warnings = append(warnings, more...)
	}
	return nodes, warnings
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
			Name:         node.Name,
			Occurrence:   node.Occurrence,
		}
		if node.TLS != nil {
			info.Security = node.TLS.Security
		}
		if node.Transport != nil {
			info.Transport = node.Transport.Type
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
