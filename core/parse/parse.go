package parse

import (
	"fmt"
	"strings"

	"anysub/core/model"
)

// Parse turns the lines of one subscription into nodes. A line that cannot be
// parsed is skipped with a warning.
func Parse(in model.Input) ([]*model.Node, []model.Warning) {
	var nodes []*model.Node
	var warnings []model.Warning
	// How many parsed nodes of this subscription have each name so far.
	named := map[string]int{}
	for i, line := range strings.Split(string(in.Data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		node, tag, err := parseLine(line)
		if err != nil {
			warnings = append(warnings, model.Warning{
				Code:    model.WarningLinkSkipped,
				Message: fmt.Sprintf("line %d: %v", i+1, err),
				Source:  in.Source,
				Tag:     tag,
			})
			continue
		}
		node.Source = in.Source
		named[node.Tag]++
		node.Name, node.Occurrence = node.Tag, named[node.Tag]
		nodes = append(nodes, node)
	}
	return nodes, warnings
}

// parseLine parses one link. With an error it returns the tag of the node only
// if user info, host and port were parsed.
func parseLine(line string) (*model.Node, string, error) {
	u, err := splitURI(line)
	if err != nil {
		return nil, "", err
	}
	var node *model.Node
	switch u.scheme {
	case schemeVLESS:
		node, err = parseVLESS(u)
	case schemeShadowsocks:
		node, err = parseShadowsocks(u)
	}
	if err != nil {
		tag := ""
		if node != nil {
			tag = node.Tag
		}
		return nil, tag, err
	}
	return node, node.Tag, nil
}

// newNode fills the fields every protocol takes from the link.
func newNode(u uri, protocol model.Protocol) *model.Node {
	tag := decodeTag(u.fragment)
	if tag == "" {
		tag = defaultTag(protocol, u.host, u.port)
	}
	return &model.Node{
		Tag:          tag,
		Server:       u.host,
		Port:         u.port,
		Protocol:     protocol,
		OriginServer: u.host,
	}
}
