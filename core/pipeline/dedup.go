package pipeline

import (
	"encoding/json"
	"fmt"
	"slices"

	"anysub/core/model"
)

// dedup drops every node equal to an earlier one in all but tag, source, name
// and occurrence.
func (r *run) dedup() error {
	seen := make(map[string]bool, len(r.nodes))
	var failure error
	r.nodes = slices.DeleteFunc(r.nodes, func(node *model.Node) bool {
		key, err := nodeKey(node)
		if err != nil {
			failure = err
			return false
		}
		if seen[key] {
			r.warn(model.WarningDuplicateNode, node, "duplicate node skipped")
			return true
		}
		seen[key] = true
		return false
	})
	return failure
}

// nodeKey is equal for nodes that count as one. encoding/json sorts the keys of
// maps, so the form of extra is canonical.
func nodeKey(node *model.Node) (string, error) {
	key := *node
	key.Tag, key.Source = "", ""
	key.Name, key.Occurrence = "", 0
	data, err := json.Marshal(key)
	if err != nil {
		return "", fmt.Errorf("compare nodes: %w", err)
	}
	return string(data), nil
}
