package export

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"anysub/core/model"
)

// SingBox renders the sing-box config: the base template with the nodes and
// groups appended to its outbounds in set order. A selected outbound, if not
// nil, also gets the inbound and rule of use.
//
// INV COR-7: everything else of the base template is kept as it is, unknown
// fields and empty objects included.
func (t *Templates) SingBox(nodes []*model.Node, selected *model.Node) ([]byte, error) {
	config := maps.Clone(t.base)
	outbounds, err := arrayField(config, "outbounds")
	if err != nil {
		return nil, fmt.Errorf("base template: %w", err)
	}
	for _, node := range nodes {
		var outbound map[string]any
		if node.Protocol == model.ProtocolURLTest {
			if outbound, err = singBoxGroup(node, t.group); err != nil {
				return nil, err
			}
		} else {
			outbound = singBoxOutbound(node, t.outbound)
		}
		outbounds = append(outbounds, outbound)
	}
	config["outbounds"] = outbounds
	if selected != nil {
		if err := addSingBoxUse(config, selected.Tag); err != nil {
			return nil, err
		}
	}
	return encode(config)
}

// singBoxGroup renders a urltest group: the template, the params of the group,
// then its type, tag and members.
func singBoxGroup(node *model.Node, template map[string]any) (map[string]any, error) {
	group := merge(template, node.Group.Params)
	group["type"] = string(model.ProtocolURLTest)
	group["tag"] = node.Tag

	invalid := errors.New("urltest template: outbounds is not an array of strings")
	var members []any
	if value, ok := group["outbounds"]; ok {
		list, ok := value.([]any)
		if !ok {
			return nil, invalid
		}
		for _, item := range list {
			if _, ok := item.(string); !ok {
				return nil, invalid
			}
		}
		// A copy, so that groups never share the array of the template.
		members = append(members, list...)
	}
	for _, member := range node.Group.Members {
		members = append(members, member.Tag)
	}
	group["outbounds"] = members
	return group, nil
}

// encode writes a config with sorted keys, two-space indentation and one
// trailing newline.
func encode(config map[string]any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return nil, fmt.Errorf("encode config: %w", err)
	}
	return buffer.Bytes(), nil
}
