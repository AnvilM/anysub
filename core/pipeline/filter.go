package pipeline

import (
	"errors"
	"slices"

	"anysub/core/model"
	"anysub/core/selector"
)

// filter keeps the nodes that every select expression matches and no exclude
// expression does. An empty result is an error.
func (r *run) filter() error {
	r.nodes = slices.DeleteFunc(r.nodes, func(node *model.Node) bool {
		matches := func(expr selector.Expr) bool { return expr.Match(node) }
		rejected := func(expr selector.Expr) bool { return !expr.Match(node) }
		return slices.ContainsFunc(r.scenario.selects, rejected) ||
			slices.ContainsFunc(r.scenario.excludes, matches)
	})
	if len(r.nodes) == 0 {
		return errors.New("no nodes left after filters")
	}
	return nil
}
