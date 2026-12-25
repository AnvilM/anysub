package pipeline

import (
	"context"

	"anysub/core/model"
)

// Options is what Run needs besides the scenario and the parsed nodes.
type Options struct {
	Reserved []string // outbound tags of the base template
	GroupTag string   // tag of the group template; empty = none
	Resolver model.Resolver
	Use      string // selected tag; overrides the scenario
}

// Output is the outcome of Run. Warnings are set also when Run fails.
type Output struct {
	Nodes    []*model.Node // nodes and groups in output order
	Selected *model.Node   // the outbound named by use; nil = none
	Warnings []model.Warning
}

// run is the state of one Run call.
type run struct {
	ctx      context.Context
	scenario *Scenario
	options  Options
	nodes    []*model.Node // the current set, in output order
	warnings []model.Warning
}

// Run turns parsed nodes into the resulting set. It changes the nodes given.
func Run(ctx context.Context, scenario *Scenario, nodes []*model.Node, options Options) (Output, error) {
	r := &run{ctx: ctx, scenario: scenario, options: options, nodes: nodes}
	if err := r.process(); err != nil {
		return Output{Warnings: r.warnings}, err
	}
	selected := r.selectUse()
	return Output{Nodes: r.nodes, Selected: selected, Warnings: r.warnings}, nil
}

// process runs the stages that change the set.
//
// INV COR-2: the order is dedup, compatibility filter, select and exclude,
// steps; parsing comes before Run and export after it.
func (r *run) process() error {
	if err := r.ctx.Err(); err != nil {
		return err
	}
	if err := r.dedup(); err != nil {
		return err
	}
	assignTags(r.nodes, r.options.Reserved)
	r.dropUnsupported()
	if err := r.filter(); err != nil {
		return err
	}
	if err := r.runSteps(); err != nil {
		return err
	}
	r.warnInsecure()
	return r.ctx.Err()
}

func (r *run) warn(code model.WarningCode, node *model.Node, message string) {
	w := model.Warning{Code: code, Message: message}
	if node != nil {
		w.Source, w.Tag = node.Source, node.Tag
	}
	r.warnings = append(r.warnings, w)
}
