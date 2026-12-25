package pipeline

import (
	"errors"
	"fmt"

	"anysub/core/model"
)

// runSteps applies the steps in order. Each sees the result of the previous
// ones.
func (r *run) runSteps() error {
	for _, s := range r.scenario.steps {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		if err := r.runStep(s); err != nil {
			return fmt.Errorf("step %d: %w", s.number, err)
		}
	}
	return nil
}

func (r *run) runStep(s step) error {
	if r.scenario.target == model.TargetLinks && s.override == nil {
		// Links have no groups and no detour, so the rule is not evaluated.
		r.warn(model.WarningStepSkipped, nil,
			fmt.Sprintf("step %d: urltest and detour do not apply to links", s.number))
		return nil
	}
	matched := r.matching(s)
	if len(matched) == 0 {
		return errors.New("no nodes match")
	}
	switch {
	case s.urltest != nil:
		return r.urltest(s.urltest, matched)
	case s.override != nil:
		return r.override(s.override, matched)
	default:
		return r.detour(s.detour, matched)
	}
}

// matching returns the nodes of the current set that the step applies to.
func (r *run) matching(s step) []*model.Node {
	var matched []*model.Node
	for _, node := range r.nodes {
		if s.where == nil || s.where.Match(node) {
			matched = append(matched, node)
		}
	}
	return matched
}

// find returns the node or group of the current set with the tag, or nil.
func (r *run) find(tag string) *model.Node {
	for _, node := range r.nodes {
		if node.Tag == tag {
			return node
		}
	}
	return nil
}
