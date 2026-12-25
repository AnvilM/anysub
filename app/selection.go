package app

import (
	"context"
	"fmt"

	"anysub/core"
)

// choose generates with the selected outbound. The priority is use, then the
// saved selection, then the use of the scenario. remember is the selection to
// save; nil keeps the saved one.
func choose(ctx context.Context, j *job, saved *Selection, use string) (result core.Result, remember *Selection, err error) {
	if use != "" {
		result, err = j.generate(ctx, use)
		if err != nil {
			return result, nil, err
		}
		return result, selectionOf(result.Nodes), nil
	}
	// A ready config and links have nothing to select.
	if saved == nil || j.ready != nil || j.scenario.Target == core.TargetLinks {
		result, err = j.generate(ctx, "")
		return result, nil, err
	}
	result, err = j.generate(ctx, "")
	if err != nil {
		return result, nil, err
	}
	match := matchSelection(result.Nodes, *saved)
	if match == nil {
		result.Warnings = append(result.Warnings, core.Warning{
			Code:    core.WarningSelectionLost,
			Message: fmt.Sprintf("the saved selection %q was not found", saved.Tag),
			Source:  saved.Source,
			Tag:     saved.Tag,
		})
		return result, nil, nil
	}
	tag := match.Tag
	result, err = j.generate(ctx, tag)
	if err != nil || tag == saved.Tag {
		return result, nil, err
	}
	return result, selectionOf(result.Nodes), nil
}

// matchSelection finds the saved outbound among the resulting ones, or returns
// nil. A group is matched by its tag. A node is matched by its tag, address,
// port and source, or else by the last three.
//
// INV APP-5: a node is taken under another tag only if exactly one matches.
func matchSelection(nodes []core.NodeInfo, saved Selection) *core.NodeInfo {
	group := saved.Server == "" && saved.Port == 0 && saved.Source == ""
	var found *core.NodeInfo
	count := 0
	for i := range nodes {
		node := &nodes[i]
		if node.Type == core.ProtocolURLTest {
			if group && node.Tag == saved.Tag {
				return node
			}
			continue
		}
		if group || node.OriginServer != saved.Server || node.Port != saved.Port || node.Source != saved.Source {
			continue
		}
		if node.Tag == saved.Tag {
			return node
		}
		found = node
		count++
	}
	if count != 1 {
		return nil
	}
	return found
}

// selectionOf returns the selection to save for the selected outbound, or nil.
func selectionOf(nodes []core.NodeInfo) *Selection {
	for _, node := range nodes {
		if !node.Selected {
			continue
		}
		if node.Type == core.ProtocolURLTest {
			return &Selection{Tag: node.Tag}
		}
		return &Selection{Tag: node.Tag, Server: node.OriginServer, Port: node.Port, Source: node.Source}
	}
	return nil
}
