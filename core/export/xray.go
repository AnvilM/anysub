package export

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"anysub/core/internal/jsonobj"
	"anysub/core/model"
)

// Xray renders the Xray config: the base template with the nodes appended to
// its outbounds in set order. Groups become balancers appended to those of the
// template, with one observatory for all of them. A selected outbound, if not
// nil, also gets the inbound and rule of use.
//
// INV COR-7: everything else of the base template is kept as it is, unknown
// fields and empty objects included.
func (t *Templates) Xray(nodes []*model.Node, selected *model.Node) ([]byte, []model.Warning, error) {
	config := maps.Clone(t.base)
	outbounds, err := arrayField(config, "outbounds")
	if err != nil {
		return nil, nil, fmt.Errorf("base template: %w", err)
	}
	var groups []*model.Node
	for _, node := range nodes {
		if node.Protocol == model.ProtocolURLTest {
			groups = append(groups, node)
			continue
		}
		outbounds = append(outbounds, xrayOutbound(node, t.outbound))
	}
	config["outbounds"] = outbounds

	var warnings []model.Warning
	if len(groups) > 0 {
		if err := t.addXrayGroups(config, groups); err != nil {
			return nil, nil, err
		}
		warnings = prefixWarnings(nodes, groups)
	}
	if selected != nil {
		group := selected.Protocol == model.ProtocolURLTest
		if err := addXrayUse(config, selected.Tag, group); err != nil {
			return nil, warnings, err
		}
	}
	data, err := jsonobj.Encode(config)
	return data, warnings, err
}

// addXrayGroups appends one balancer per group and adds the observatory.
func (t *Templates) addXrayGroups(config map[string]any, groups []*model.Node) error {
	if _, ok := config["observatory"]; ok {
		return errors.New("base template: observatory is already set, the urltest steps need their own")
	}
	routing, err := routingObject(config)
	if err != nil {
		return err
	}
	balancers, err := arrayField(routing, "balancers")
	if err != nil {
		return fmt.Errorf("base template: routing: %w", err)
	}
	subjects, err := stringList(t.observatory, "subjectSelector")
	if err != nil {
		return fmt.Errorf("observatory template: %w", err)
	}
	for _, group := range groups {
		balancer, selectors, err := xrayBalancer(group, t.balancer)
		if err != nil {
			return err
		}
		balancers = append(balancers, balancer)
		subjects = append(subjects, selectors...)
	}
	routing["balancers"] = balancers
	config["routing"] = routing

	observatory := maps.Clone(t.observatory)
	observatory["subjectSelector"] = unique(subjects)
	config["observatory"] = observatory
	return nil
}

// xrayBalancer renders the balancer of a group: the template, the params of the
// group, then its tag and selector. It also returns the selector.
func xrayBalancer(node *model.Node, template map[string]any) (map[string]any, []string, error) {
	balancer := merge(template, node.Group.Params)
	balancer["tag"] = node.Tag
	selectors, err := stringList(balancer, "selector")
	if err != nil {
		return nil, nil, fmt.Errorf("balancer template: %w", err)
	}
	for _, member := range node.Group.Members {
		selectors = append(selectors, member.Tag)
	}
	balancer["selector"] = selectors
	// INV COR-12: without a strategy of the scenario the balancer is leastPing.
	if _, ok := balancer["strategy"]; !ok {
		balancer["strategy"] = map[string]any{"type": "leastPing"}
	}
	return balancer, selectors, nil
}

// stringList returns a copy of the array of strings under key; an absent one is
// empty.
func stringList(object map[string]any, key string) ([]string, error) {
	value, ok := object[key]
	if !ok {
		return nil, nil
	}
	invalid := fmt.Errorf("%s is not an array of strings", key)
	array, ok := value.([]any)
	if !ok {
		return nil, invalid
	}
	list := make([]string, 0, len(array))
	for _, item := range array {
		text, ok := item.(string)
		if !ok {
			return nil, invalid
		}
		list = append(list, text)
	}
	return list, nil
}

// unique drops repeated elements and keeps the order.
func unique(list []string) []string {
	seen := make(map[string]bool, len(list))
	return slices.DeleteFunc(list, func(item string) bool {
		repeated := seen[item]
		seen[item] = true
		return repeated
	})
}

// prefixWarnings reports the nodes a balancer captures without them being
// members: Xray matches selectors by tag prefix.
func prefixWarnings(nodes, groups []*model.Node) []model.Warning {
	var warnings []model.Warning
	for _, group := range groups {
		members := group.Group.Members
		for _, member := range members {
			for _, node := range nodes {
				if node.Protocol == model.ProtocolURLTest || slices.Contains(members, node) ||
					!strings.HasPrefix(node.Tag, member.Tag) {
					continue
				}
				warnings = append(warnings, model.Warning{
					Code: model.WarningSelectorPrefix,
					Message: fmt.Sprintf("urltest %q: member %q is a prefix of %q, which the balancer captures too",
						group.Tag, member.Tag, node.Tag),
					Source: member.Source,
					Tag:    member.Tag,
				})
			}
		}
	}
	return warnings
}

// routingObject returns a copy of the routing object of the config; an absent
// one is empty.
func routingObject(config map[string]any) (map[string]any, error) {
	value, ok := config["routing"]
	if !ok {
		return map[string]any{}, nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("base template: routing is not an object")
	}
	return maps.Clone(object), nil
}
