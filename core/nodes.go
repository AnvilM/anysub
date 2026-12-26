package core

import (
	"context"
	"fmt"

	"anysub/core/model"
	"anysub/core/pipeline"
	"anysub/core/selector"
)

// Nodes returns what a build of the request could use, without building a
// config. Of the scenario only the target counts, and no resolver is called.
// Each expression is a selection expression. An empty result is not an error.
// The result holds the warnings also together with an error.
func Nodes(ctx context.Context, req Request, expressions []string) (NodeList, error) {
	var list NodeList
	if err := ctx.Err(); err != nil {
		return list, err
	}
	target := req.Scenario.Target
	switch target {
	case TargetSingBox, TargetXray, TargetLinks:
	default:
		return list, fmt.Errorf("unknown target %q", target)
	}
	compiled := make([]selector.Expr, len(expressions))
	for i, expression := range expressions {
		expr, err := selector.Compile(expression)
		if err != nil {
			return list, fmt.Errorf("expression %d: %w", i+1, err)
		}
		compiled[i] = expr
	}
	_, reserved, err := decodeTemplates(target, req.Templates)
	if err != nil {
		return list, err
	}

	nodes, warnings := parseInputs(req.Inputs)
	list.Warnings = warnings
	kept, unsupported, more, err := pipeline.Available(ctx, target, nodes, reserved)
	list.Warnings = append(list.Warnings, more...)
	if err != nil {
		return list, err
	}
	list.Nodes = describe(kept, (*model.Node)(nil))
	list.Unsupported = describe(unsupported, (*model.Node)(nil))
	list.Matches = make([][]string, len(compiled))
	for i, expr := range compiled {
		for _, node := range kept {
			if expr.Match(node) {
				list.Matches[i] = append(list.Matches[i], node.Tag)
			}
		}
	}
	return list, nil
}
