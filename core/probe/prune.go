package probe

import (
	"fmt"
	"slices"

	"anysub/core/internal/jsonobj"
	"anysub/core/model"
)

// Prune removes the excluded tags from a finished config, together with every
// entry that dials through a removed one and every group or balancer left
// without members. removed holds all of them in dependency order. Untagged
// outbounds are addressed by the names Tags gives them, which the pruned config
// holds as their tags.
func Prune(target model.Target, config []byte, excluded []string) (pruned []byte, removed []string, err error) {
	g, err := load(target, config)
	if err != nil {
		return nil, nil, err
	}
	gone := make([]bool, len(g.entries))
	for _, name := range excluded {
		i, ok := g.index[name]
		if !ok {
			return nil, nil, fmt.Errorf("no outbound %q to exclude", name)
		}
		gone[i] = true
	}
	g.spread(gone)

	names := map[string]bool{}
	for _, i := range g.order() {
		if gone[i] && g.entries[i].name != "" {
			removed = append(removed, g.entries[i].name)
			names[g.entries[i].name] = true
		}
	}

	g.nameOutbounds()
	if err := g.delete(gone); err != nil {
		return nil, nil, err
	}
	if err := g.unreference(gone, names); err != nil {
		return nil, nil, err
	}
	if pruned, err = jsonobj.Encode(g.config); err != nil {
		return nil, nil, err
	}
	return pruned, removed, nil
}

// spread marks everything that cannot stay without the marked entries.
func (g *graph) spread(gone []bool) {
	isGone := func(i int) bool { return gone[i] }
	isLeft := func(i int) bool { return !gone[i] }
	for changed := true; changed; {
		changed = false
		for i := range g.entries {
			if gone[i] {
				continue
			}
			emptied := len(g.members[i]) > 0 && !slices.ContainsFunc(g.members[i], isLeft)
			if emptied || slices.ContainsFunc(g.detours[i], isGone) {
				gone[i], changed = true, true
			}
		}
	}
}

// delete takes the marked entries out of their arrays.
func (g *graph) delete(gone []bool) error {
	first := 0 // entry of the first element of the current array
	filter := func(parent map[string]any, key string) error {
		array, err := arrayField(parent, key)
		if err != nil || array == nil {
			return err
		}
		left := make([]any, 0, len(array))
		for i, item := range array {
			if !gone[first+i] {
				left = append(left, item)
			}
		}
		first += len(array)
		parent[key] = left
		return nil
	}

	// The order is that of load.
	if err := filter(g.config, "outbounds"); err != nil {
		return err
	}
	if g.target == model.TargetSingBox {
		return filter(g.config, "endpoints")
	}
	routing, err := objectField(g.config, "routing")
	if err != nil {
		return err
	}
	return filter(routing, "balancers")
}

// unreference deletes the references to removed tags that the remaining config
// can do without.
func (g *graph) unreference(gone []bool, names map[string]bool) error {
	// drop deletes the field if it names a removed tag.
	drop := func(object map[string]any, key string) {
		if tag, ok := object[key].(string); ok && names[tag] {
			delete(object, key)
		}
	}
	for i, e := range g.entries {
		if gone[i] {
			continue
		}
		switch {
		case e.kind == balancer:
			drop(e.object, "fallbackTag")
		case g.target == model.TargetSingBox && isGroup(e):
			members, err := stringList(e.object, "outbounds")
			if err != nil {
				return err
			}
			e.object["outbounds"] = slices.DeleteFunc(members, func(tag string) bool { return names[tag] })
			drop(e.object, "default")
		}
	}
	if g.target != model.TargetSingBox {
		return nil
	}

	route, err := objectField(g.config, "route")
	if err != nil {
		return err
	}
	drop(route, "final")
	dns, err := objectField(g.config, "dns")
	if err != nil {
		return err
	}
	servers, err := arrayField(dns, "servers")
	if err != nil {
		return fmt.Errorf("dns: %w", err)
	}
	for _, item := range servers {
		if server, ok := item.(map[string]any); ok {
			drop(server, "detour")
		}
	}
	return nil
}
