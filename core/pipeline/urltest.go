package pipeline

import (
	"errors"
	"fmt"
	"slices"

	"anysub/core/model"
)

// defaultGroupTag names a group if neither the step nor the template does.
const defaultGroupTag = "urltest"

// urltest appends a group of the matched nodes to the set. The group is created
// after its members are chosen, so it never includes itself.
func (r *run) urltest(s *model.URLTestStep, matched []*model.Node) error {
	members := matched
	if r.scenario.target == model.TargetXray {
		// An Xray balancer cannot hold another one.
		members = slices.DeleteFunc(members, func(node *model.Node) bool {
			return node.Protocol == model.ProtocolURLTest
		})
	}
	if len(members) == 0 {
		return errors.New("urltest has no members")
	}
	tag := s.Tag
	if tag == "" {
		tag = r.options.GroupTag
	}
	if tag == "" {
		tag = defaultGroupTag
	}
	if r.find(tag) != nil || slices.Contains(r.options.Reserved, tag) {
		return fmt.Errorf("urltest tag %q is already taken", tag)
	}
	r.nodes = append(r.nodes, &model.Node{
		Tag:      tag,
		Protocol: model.ProtocolURLTest,
		Group:    &model.Group{Members: members, Params: s.Params},
	})
	return nil
}
