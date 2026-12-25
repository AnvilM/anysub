package probe

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"anysub/core/internal/jsonobj"
	"anysub/core/model"
)

type kind int

const (
	outbound kind = iota
	endpoint      // sing-box: takes part in dependencies, is not tested
	balancer      // Xray
)

// entry is one element of a config that can depend on another.
type entry struct {
	kind   kind
	name   string // the tag, or the name of an untagged outbound; may be empty
	tagged bool   // the config itself has the tag
	object map[string]any
}

// graph is a decoded config with its entries: the outbounds, then the endpoints
// or balancers, each in config order.
type graph struct {
	target  model.Target
	config  map[string]any
	entries []entry
	index   map[string]int // by name
	detours [][]int        // entries each one dials through
	members [][]int        // members of each group or balancer
}

func load(target model.Target, config []byte) (*graph, error) {
	if target != model.TargetSingBox && target != model.TargetXray {
		return nil, fmt.Errorf("no latency test for the target %q", target)
	}
	object, err := jsonobj.Decode(config)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	g := &graph{target: target, config: object, index: map[string]int{}}
	if err := g.add(object, "outbounds", outbound); err != nil {
		return nil, err
	}
	if target == model.TargetSingBox {
		if err := g.add(object, "endpoints", endpoint); err != nil {
			return nil, err
		}
	} else {
		routing, err := objectField(object, "routing")
		if err != nil {
			return nil, err
		}
		if err := g.add(routing, "balancers", balancer); err != nil {
			return nil, err
		}
	}
	if err := g.link(); err != nil {
		return nil, err
	}
	return g, nil
}

// add appends the entries of the array under key.
func (g *graph) add(parent map[string]any, key string, kind kind) error {
	array, err := arrayField(parent, key)
	if err != nil {
		return err
	}
	for i, item := range array {
		object, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("%s[%d] is not an object", key, i)
		}
		name, err := stringField(object, "tag")
		if err != nil {
			return fmt.Errorf("%s[%d]: %w", key, i, err)
		}
		e := entry{kind: kind, name: name, tagged: name != "", object: object}
		if name == "" {
			switch kind {
			case outbound:
				e.name = fmt.Sprintf("untagged-%d", i)
			case balancer:
				return fmt.Errorf("%s[%d] has no tag", key, i)
			}
		}
		if e.name != "" {
			if _, repeated := g.index[e.name]; repeated {
				return fmt.Errorf("the tag %q is repeated", e.name)
			}
			g.index[e.name] = len(g.entries)
		}
		g.entries = append(g.entries, e)
	}
	return nil
}

// link finds the dependencies of every entry. A reference to a missing tag is
// left to the proxy core.
func (g *graph) link() error {
	g.detours = make([][]int, len(g.entries))
	g.members = make([][]int, len(g.entries))
	for i, e := range g.entries {
		var err error
		if g.target == model.TargetSingBox {
			err = g.linkSingBox(i, e)
		} else {
			err = g.linkXray(i, e)
		}
		if err != nil {
			return fmt.Errorf("%q: %w", e.name, err)
		}
	}
	return nil
}

func (g *graph) linkSingBox(i int, e entry) error {
	detour, err := stringField(e.object, "detour")
	if err != nil {
		return err
	}
	g.detours[i] = g.find(detour)
	if !isGroup(e) {
		return nil
	}
	tags, err := stringList(e.object, "outbounds")
	if err != nil {
		return err
	}
	for _, tag := range tags {
		g.members[i] = append(g.members[i], g.find(tag)...)
	}
	return nil
}

func (g *graph) linkXray(i int, e entry) error {
	if e.kind == balancer {
		prefixes, err := stringList(e.object, "selector")
		if err != nil {
			return err
		}
		for j, member := range g.entries {
			matches := func(prefix string) bool { return strings.HasPrefix(member.name, prefix) }
			if member.kind == outbound && member.tagged && slices.ContainsFunc(prefixes, matches) {
				g.members[i] = append(g.members[i], j)
			}
		}
		return nil
	}
	stream, err := objectField(e.object, "streamSettings")
	if err != nil {
		return err
	}
	sockopt, err := objectField(stream, "sockopt")
	if err != nil {
		return err
	}
	proxy, err := objectField(e.object, "proxySettings")
	if err != nil {
		return err
	}
	for _, reference := range []struct {
		object map[string]any
		key    string
	}{{sockopt, "dialerProxy"}, {proxy, "tag"}} {
		tag, err := stringField(reference.object, reference.key)
		if err != nil {
			return err
		}
		g.detours[i] = append(g.detours[i], g.find(tag)...)
	}
	return nil
}

// isGroup reports whether a sing-box entry is a group of outbounds.
func isGroup(e entry) bool {
	return e.object["type"] == "urltest" || e.object["type"] == "selector"
}

// find returns the outbound or endpoint of a tag, as a list of at most one.
func (g *graph) find(tag string) []int {
	if i, ok := g.index[tag]; ok && tag != "" && g.entries[i].kind != balancer {
		return []int{i}
	}
	return nil
}

// nameOutbounds writes the names of untagged outbounds into the config.
func (g *graph) nameOutbounds() {
	for _, e := range g.entries {
		if e.kind == outbound && !e.tagged {
			e.object["tag"] = e.name
		}
	}
}

// objectField returns the object under key; an absent one is nil.
func objectField(object map[string]any, key string) (map[string]any, error) {
	value, ok := object[key]
	if !ok || value == nil {
		return nil, nil
	}
	field, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s is not an object", key)
	}
	return field, nil
}

// arrayField returns the array under key; an absent one is empty.
func arrayField(object map[string]any, key string) ([]any, error) {
	value, ok := object[key]
	if !ok || value == nil {
		return nil, nil
	}
	array, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s is not an array", key)
	}
	return array, nil
}

// stringField returns the string under key; an absent one is empty.
func stringField(object map[string]any, key string) (string, error) {
	value, ok := object[key]
	if !ok || value == nil {
		return "", nil
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s is not a string", key)
	}
	return text, nil
}

// stringList returns the array of strings under key; an absent one is empty.
func stringList(object map[string]any, key string) ([]string, error) {
	array, err := arrayField(object, key)
	if err != nil {
		return nil, err
	}
	list := make([]string, 0, len(array))
	for _, item := range array {
		text, ok := item.(string)
		if !ok {
			return nil, errors.New(key + " is not an array of strings")
		}
		list = append(list, text)
	}
	return list, nil
}
