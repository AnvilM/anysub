package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"anysub/core"
)

// Keys of the settings of a group or a node, in the order of their steps.
const (
	keyVerifyName = "verify_name"
	keyUUID       = "uuid"
	keyPass       = "pass"
	keySNI        = "sni"
	keyInsecure   = "insecure"
	keyResolveDNS = "resolve_dns"
	keyRoute      = "route"
)

var overrideKeys = []string{keyVerifyName, keyUUID, keyPass, keySNI, keyInsecure, keyResolveDNS}

var settingKeys = append(slices.Clone(overrideKeys), keyRoute)

// targetHas reports whether the target has a setting. A key it does not have
// is ignored.
func targetHas(target core.Target, key string) bool {
	switch key {
	case keyVerifyName:
		return target == core.TargetXray
	case keyInsecure:
		return target == core.TargetSingBox
	case keyRoute:
		return target != core.TargetLinks
	}
	return true
}

// appliesTo reports whether a setting changes anything on the node.
func appliesTo(node core.NodeInfo, key string) bool {
	switch key {
	case keyUUID:
		return node.Type == core.ProtocolVLESS
	case keyPass:
		return node.Type == core.ProtocolShadowsocks
	case keySNI, keyInsecure, keyVerifyName:
		return node.Security == "tls"
	}
	return true
}

// value returns the setting under key in a form that is equal for equal
// values, and whether it is set.
func (s ClientSettings) value(key string) (string, bool) {
	text := func(v *string) (string, bool) {
		if v == nil {
			return "", false
		}
		return *v, true
	}
	flag := func(v *bool) (string, bool) {
		if v == nil {
			return "", false
		}
		return strconv.FormatBool(*v), true
	}
	switch key {
	case keyVerifyName:
		return flag(s.VerifyName)
	case keyUUID:
		return text(s.UUID)
	case keyPass:
		return text(s.Pass)
	case keySNI:
		return text(s.SNI)
	case keyInsecure:
		return flag(s.Insecure)
	case keyResolveDNS:
		return flag(s.ResolveDNS)
	case keyRoute:
		switch r := s.Route; {
		case r == nil:
		case r.Direct:
			return "direct", true
		case r.Node != nil:
			ref := r.Node.normalized()
			return "node\x00" + ref.Source + "\x00" + ref.Name + "\x00" + strconv.Itoa(ref.N), true
		default:
			return "group\x00" + r.Group, true
		}
	}
	return "", false
}

// notice is a warning with what it is about.
type notice struct {
	core.Warning
	Group string
	Node  *NodeRef
}

// conflict is a setting that the groups of a node give different values.
type conflict struct {
	Key, Winner string
}

// resolvedNode is an available node with what the client scenario makes of it.
type resolvedNode struct {
	info      core.NodeInfo
	included  bool
	groups    []int             // indexes of its groups, in file order
	values    map[string]string // effective settings
	raw       map[string]ClientSettings
	conflicts []conflict
}

// resolvedGroup is a group with its members.
type resolvedGroup struct {
	group   *Group
	members []int    // indexes of nodes
	passing []int    // available nodes that pass the filter
	nested  []string // nested groups that are not empty
}

func (g *resolvedGroup) empty() bool { return len(g.members) == 0 && len(g.nested) == 0 }

// resolution is what a client scenario means for the available nodes.
type resolution struct {
	nodes    []*resolvedNode
	groups   []*resolvedGroup
	byName   map[string]int // group index by name
	byRef    map[NodeRef]int
	problems []Problem
	warnings []notice
}

// filterExpressions lists the expressions that core.Nodes is asked about: one
// for each group with a valid one, in file order.
func filterExpressions(s ClientScenario) []string {
	var list []string
	for _, group := range s.Groups {
		if f := group.Members.Filter; f != nil && f.Expr != nil && checkExpression(*f.Expr) == nil {
			list = append(list, *f.Expr)
		}
	}
	return list
}

// resolve decides which nodes are included, which groups they belong to and
// which settings they get. list comes from core.Nodes with the expressions of
// filterExpressions; sources are those of the build.
func resolve(s ClientScenario, sources []string, list core.NodeList) *resolution {
	r := &resolution{byName: map[string]int{}, byRef: map[NodeRef]int{}}
	for i, info := range list.Nodes {
		r.nodes = append(r.nodes, &resolvedNode{
			info:     info,
			included: takes(s.Include, refOf(info)) != "",
			values:   map[string]string{},
			raw:      map[string]ClientSettings{},
		})
		r.byRef[refOf(info)] = i
	}
	r.checkReferences(s, sources, list.Unsupported)

	match := 0
	for i := range s.Groups {
		group := &s.Groups[i]
		if _, exists := r.byName[group.Name]; !exists {
			r.byName[group.Name] = i
		}
		var matched map[string]bool
		if f := group.Members.Filter; f != nil && f.Expr != nil && checkExpression(*f.Expr) == nil {
			matched = map[string]bool{}
			if match < len(list.Matches) {
				for _, tag := range list.Matches[match] {
					matched[tag] = true
				}
			}
			match++
		}
		resolved := &resolvedGroup{group: group}
		for n, node := range r.nodes {
			passes := passesFilter(group.Members.Filter, node.info, matched)
			if passes {
				resolved.passing = append(resolved.passing, n)
			}
			mode := takes(group.Members.SourceSet, refOf(node.info))
			if node.included && (mode == SourceOnly || mode == SourceAll && passes) {
				resolved.members = append(resolved.members, n)
				node.groups = append(node.groups, i)
			}
		}
		r.groups = append(r.groups, resolved)
	}
	r.nest(s.Target)
	r.applySettings(s)

	if !slices.ContainsFunc(r.nodes, func(n *resolvedNode) bool { return n.included }) {
		r.problem("", nil, newFault(ProblemNothingIncluded, "no outbound is included"))
	}
	for _, node := range list.Nodes {
		if i, exists := r.byName[node.Tag]; exists {
			r.problem(s.Groups[i].Name, nil, newFault(ProblemNameTaken, "the name is the tag of an outbound", "name", node.Tag))
		}
	}
	for _, group := range r.groups {
		if group.empty() {
			r.warn(core.WarningGroupEmpty, group.group.Name, "", nil,
				"group "+quoted(group.group.Name)+" has no outbounds")
		}
	}
	r.checkTargets(s)
	return r
}

func (r *resolution) problem(group string, node *NodeRef, f fault) {
	r.problems = append(r.problems, f.problem(group, node))
}

func (r *resolution) warn(code core.WarningCode, group, source string, node *NodeRef, message string) {
	w := notice{Warning: core.Warning{Code: code, Message: message, Source: source}, Group: group, Node: node}
	if node != nil {
		w.Tag = node.Name
	}
	r.warnings = append(r.warnings, w)
}

// takes returns how the set takes the node: SourceAll, SourceOnly or "" if it
// does not.
func takes(set SourceSet, ref NodeRef) SourceMode {
	choice, listed := set.Sources[ref.Source]
	if !listed {
		if set.OtherSources == SourceAll {
			return SourceAll
		}
		return ""
	}
	named := func(list []NodeName) bool {
		return slices.ContainsFunc(list, func(n NodeName) bool {
			return NodeRef{Source: ref.Source, Name: n.Name, N: n.N}.normalized() == ref
		})
	}
	switch {
	case choice.Mode == SourceAll && !named(choice.Except):
		return SourceAll
	case choice.Mode == SourceOnly && named(choice.Pick):
		return SourceOnly
	}
	return ""
}

func passesFilter(filter *Filter, node core.NodeInfo, matched map[string]bool) bool {
	switch {
	case filter == nil:
		return true
	case filter.Expr != nil:
		return matched[node.Tag]
	}
	return (filter.Type == "" || node.Type == filter.Type) &&
		(filter.Security == "" || node.Security == filter.Security) &&
		(len(filter.NameContains) == 0 || slices.ContainsFunc(filter.NameContains, func(part string) bool {
			return strings.Contains(node.Tag, part)
		}))
}

// checkReferences warns about names that match nothing.
func (r *resolution) checkReferences(s ClientScenario, sources []string, unsupported []core.NodeInfo) {
	refused := map[NodeRef]bool{}
	for _, node := range unsupported {
		refused[refOf(node)] = true
	}
	absent := map[string]bool{}
	present := func(group, source string) bool {
		if slices.Contains(sources, source) {
			return true
		}
		if !absent[source] {
			absent[source] = true
			r.warn(core.WarningSourceNotInBuild, group, source, nil,
				"source "+quoted(source)+" is not in the build")
		}
		return false
	}
	missing := func(group string, ref NodeRef) {
		ref = ref.normalized()
		// An unsupported node has the warning of the compatibility filter.
		if _, found := r.byRef[ref]; found || refused[ref] || !present(group, ref.Source) {
			return
		}
		r.warn(core.WarningRefMissing, group, ref.Source, &ref, "no outbound "+quoted(ref.String()))
	}
	set := func(group string, set SourceSet) {
		for _, source := range sortedNames(set.Sources) {
			choice := set.Sources[source]
			if choice.Mode == SourceNone || !present(group, source) {
				continue
			}
			for _, name := range slices.Concat(choice.Except, choice.Pick) {
				missing(group, NodeRef{Source: source, Name: name.Name, N: name.N})
			}
		}
	}
	set("", s.Include)
	for _, group := range s.Groups {
		set(group.Name, group.Members.SourceSet)
	}
	for _, node := range s.Nodes {
		missing("", node.Ref)
	}
}

// nest fills the nested groups that are not empty. Only sing-box nests.
func (r *resolution) nest(target core.Target) {
	if target != core.TargetSingBox {
		return
	}
	// A group can become non-empty through a later one, so repeat until
	// nothing changes. Cycles add nothing without members.
	for changed := true; changed; {
		changed = false
		for _, group := range r.groups {
			if group.group.URLTest == nil {
				continue
			}
			var nested []string
			for _, name := range group.group.Members.Groups {
				i, exists := r.byName[name]
				if exists && r.groups[i] != group && !r.groups[i].empty() {
					nested = append(nested, name)
				}
			}
			if len(nested) != len(group.nested) {
				group.nested, changed = nested, true
			}
		}
	}
}

// applySettings gives every included node its settings: its own, else those
// of its first group that has the key.
func (r *resolution) applySettings(s ClientScenario) {
	own := map[NodeRef]map[string]string{}
	for _, entry := range s.Nodes {
		ref := entry.Ref.normalized()
		for _, key := range settingKeys {
			if value, ok := entry.value(key); ok {
				if own[ref] == nil {
					own[ref] = map[string]string{}
				}
				if _, set := own[ref][key]; !set {
					own[ref][key] = value
					if i, found := r.byRef[ref]; found {
						r.nodes[i].raw[key] = entry.ClientSettings
					}
				}
			}
		}
	}
	for _, node := range r.nodes {
		if !node.included {
			continue
		}
		mine := own[refOf(node.info)]
		for _, key := range settingKeys {
			if !targetHas(s.Target, key) {
				continue
			}
			value, set := mine[key]
			winner, differ := "", false
			if set {
				node.values[key] = value
				continue
			}
			for _, i := range node.groups {
				other, ok := s.Groups[i].value(key)
				switch {
				case !ok:
				case !set:
					value, set, winner = other, true, s.Groups[i].Name
					node.raw[key] = s.Groups[i].ClientSettings
				case other != value:
					differ = true
				}
			}
			if set {
				node.values[key] = value
			}
			if differ && appliesTo(node.info, key) {
				node.conflicts = append(node.conflicts, conflict{Key: key, Winner: winner})
			}
		}
	}
}

// member returns the index of the included node of a reference.
func (r *resolution) member(ref NodeRef) (int, bool) {
	i, found := r.byRef[ref.normalized()]
	return i, found && r.nodes[i].included
}

// checkTargets refuses a use or a route that cannot be resolved, and routes
// that form a loop.
//
// INV APP-10: a use or a route with no outbound is an error, never ignored.
func (r *resolution) checkTargets(s ClientScenario) {
	if s.Target == core.TargetLinks {
		return
	}
	// subject names what has the route; it is empty for use.
	check := func(ref *Ref, subject string) fault {
		missing := func(message string) fault {
			if subject == "" {
				return newFault(ProblemUseMissing, message)
			}
			return newFault(ProblemRouteMissing, message, "node", subject)
		}
		switch {
		case ref.Node != nil:
			if _, ok := r.member(*ref.Node); !ok {
				return missing("outbound " + quoted(ref.Node.normalized().String()) + " is not in the config")
			}
		case ref.Group != "":
			message := "group " + quoted(ref.Group) + " gives no outbound"
			i, exists := r.byName[ref.Group]
			switch {
			case !exists:
				return missing(message)
			case r.groups[i].group.URLTest == nil && subject != "":
				return newFault(ProblemRouteGroupNotURLTest, message, "group", ref.Group)
			case r.groups[i].group.URLTest == nil:
				return newFault(ProblemGroupNotURLTest, message, "group", ref.Group)
			case r.groups[i].empty() && subject != "":
				return newFault(ProblemRouteGroupEmpty, message, "node", subject)
			case r.groups[i].empty():
				return missing(message)
			}
		}
		return fault{}
	}
	if s.Use != nil {
		if f := check(s.Use, ""); f.found() {
			f.message = "use: " + f.message
			r.problem("", nil, f)
		}
	}
	for _, node := range r.nodes {
		raw, ok := node.raw[keyRoute]
		if !node.included || !ok || raw.Route.Direct {
			continue
		}
		ref := refOf(node.info)
		if f := check(raw.Route, ref.String()); f.found() {
			f.message = "route: " + f.message
			r.problem("", &ref, f)
		}
	}
	if loop := r.loop(); loop != "" {
		r.problem("", nil, newFault(ProblemRoutesLoop, "routes form a loop through "+quoted(loop), "loop", loop))
	}
}

// routeTarget returns the tag a node is routed through, or "". A node is never
// routed through itself, directly or as a member of the group.
func (r *resolution) routeTarget(n int) string {
	node := r.nodes[n]
	raw, ok := node.raw[keyRoute]
	if !node.included || !ok || raw.Route.Direct {
		return ""
	}
	if ref := raw.Route.Node; ref != nil {
		if i, found := r.member(*ref); found && i != n {
			return r.nodes[i].info.Tag
		}
		return ""
	}
	i, exists := r.byName[raw.Route.Group]
	if !exists || r.groups[i].empty() || r.holds(i, n, map[int]bool{}) {
		return ""
	}
	return raw.Route.Group
}

// holds reports whether node n is in group g, directly or through nesting.
func (r *resolution) holds(g, n int, seen map[int]bool) bool {
	seen[g] = true
	if slices.Contains(r.groups[g].members, n) {
		return true
	}
	for _, name := range r.groups[g].nested {
		if i := r.byName[name]; !seen[i] && r.holds(i, n, seen) {
			return true
		}
	}
	return false
}

// loop returns a tag on a cycle of routes, or "". An edge leads from a node to
// its route target and from a group to its members.
func (r *resolution) loop() string {
	edges := map[string][]string{}
	var tags []string
	for n, node := range r.nodes {
		if target := r.routeTarget(n); target != "" {
			edges[node.info.Tag] = []string{target}
			tags = append(tags, node.info.Tag)
		}
	}
	for _, group := range r.groups {
		name := group.group.Name
		for _, n := range group.members {
			edges[name] = append(edges[name], r.nodes[n].info.Tag)
		}
		edges[name] = append(edges[name], group.nested...)
	}
	state := map[string]int{} // 1 = on the path, 2 = done
	var visit func(tag string) string
	visit = func(tag string) string {
		switch state[tag] {
		case 1:
			return tag
		case 2:
			return ""
		}
		state[tag] = 1
		for _, next := range edges[tag] {
			if found := visit(next); found != "" {
				return found
			}
		}
		state[tag] = 2
		return ""
	}
	for _, tag := range tags {
		if found := visit(tag); found != "" {
			return found
		}
	}
	return ""
}

// quoteTag writes a tag as a quoted value of an expression.
func quoteTag(tag string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(tag) + "'"
}

func tagExpression(tags []string) string {
	quotedTags := make([]string, len(tags))
	for i, tag := range tags {
		quotedTags[i] = quoteTag(tag)
	}
	return "tag=" + strings.Join(quotedTags, ",")
}

func quoted(text string) string { return strconv.Quote(text) }

// scenario writes the resolution as an ordinary scenario. It is meaningful
// only without problems.
func (r *resolution) scenario(s ClientScenario) core.Scenario {
	result := core.Scenario{Target: s.Target}
	var included []string
	for _, node := range r.nodes {
		if node.included {
			included = append(included, node.info.Tag)
		}
	}
	if len(included) == 0 {
		return result
	}
	result.Select = []string{tagExpression(included)}

	// One override per key and value; values in the order of their first node.
	for _, key := range overrideKeys {
		var values []string
		tags := map[string][]string{}
		for _, node := range r.nodes {
			value, ok := node.values[key]
			// false is explicitly off and produces no step.
			if !node.included || !ok || value == "false" && isFlag(key) {
				continue
			}
			if tags[value] == nil {
				values = append(values, value)
			}
			tags[value] = append(tags[value], node.info.Tag)
		}
		for _, value := range values {
			result.Steps = append(result.Steps, core.Step{
				Where:    tagExpression(tags[value]),
				Override: overrideOf(key, value),
			})
		}
	}

	if s.Target != core.TargetLinks {
		for _, i := range r.groupOrder() {
			group := r.groups[i]
			var members []string
			for _, n := range group.members {
				members = append(members, r.nodes[n].info.Tag)
			}
			members = append(members, group.nested...)
			result.Steps = append(result.Steps, core.Step{
				Where:   tagExpression(members),
				URLTest: &core.URLTestStep{Tag: group.group.Name, Params: group.group.URLTest.Params},
			})
		}
	}

	var targets []string
	routed := map[string][]string{}
	for n, node := range r.nodes {
		target := r.routeTarget(n)
		if target == "" {
			continue
		}
		if routed[target] == nil {
			targets = append(targets, target)
		}
		routed[target] = append(routed[target], node.info.Tag)
	}
	for _, target := range targets {
		result.Steps = append(result.Steps, core.Step{
			Where:  tagExpression(routed[target]),
			Detour: &core.DetourStep{Via: target},
		})
	}

	if s.Use != nil && s.Target != core.TargetLinks {
		if s.Use.Node != nil {
			if i, ok := r.member(*s.Use.Node); ok {
				result.Use = &core.Use{Tag: r.nodes[i].info.Tag}
			}
		} else {
			result.Use = &core.Use{Tag: s.Use.Group}
		}
	}
	return result
}

// groupOrder returns the groups that become urltest steps: nested and
// route-target groups first, otherwise in file order, and every group after
// those it holds.
func (r *resolution) groupOrder() []int {
	first := map[string]bool{}
	for n := range r.nodes {
		first[r.routeTarget(n)] = true
	}
	for _, group := range r.groups {
		for _, name := range group.nested {
			first[name] = true
		}
	}
	var order []int
	done := map[int]bool{}
	var add func(i int)
	add = func(i int) {
		group := r.groups[i]
		if done[i] || group.group.URLTest == nil || group.empty() {
			return
		}
		done[i] = true
		for _, name := range group.nested {
			add(r.byName[name])
		}
		order = append(order, i)
	}
	for _, priority := range []bool{true, false} {
		for i, group := range r.groups {
			if first[group.group.Name] == priority {
				add(i)
			}
		}
	}
	return order
}

func isFlag(key string) bool {
	return key == keyVerifyName || key == keyInsecure || key == keyResolveDNS
}

func overrideOf(key, value string) *core.Override {
	on := value == "true"
	switch key {
	case keyVerifyName:
		return &core.Override{TLSVerifyNameFromSNI: &on}
	case keyUUID:
		return &core.Override{VLESSUUID: &value}
	case keyPass:
		return &core.Override{SSPass: &value}
	case keySNI:
		return &core.Override{TLSSNI: &value}
	case keyInsecure:
		return &core.Override{TLSInsecure: &on}
	}
	return &core.Override{ResolveDNS: &on}
}

// generate turns a client scenario into a scenario. It is a pure function:
// sources are those of the build and list is what core.Nodes gave for the
// expressions of filterExpressions. The warnings are returned also with an
// error.
//
// INV APP-9: the scenario exists only in memory and is never stored.
// INV APP-11: the same input gives the same scenario.
func generate(s ClientScenario, sources []string, list core.NodeList) (core.Scenario, []core.Warning, error) {
	r := resolve(s, sources, list)
	var warnings []core.Warning
	for _, w := range r.warnings {
		warnings = append(warnings, w.Warning)
	}
	if len(r.problems) > 0 {
		return core.Scenario{}, warnings, r.problems[0]
	}
	return r.scenario(s), warnings, nil
}

// reservedProblems refuses a group named like an outbound of the base template.
func reservedProblems(s ClientScenario, base []byte) ([]Problem, error) {
	var config struct {
		Outbounds []json.RawMessage `json:"outbounds"`
	}
	if len(base) > 0 {
		if err := json.Unmarshal(base, &config); err != nil {
			return nil, fmt.Errorf("base template: not a JSON config: %w", err)
		}
	}
	var problems []Problem
	for _, raw := range config.Outbounds {
		var outbound struct {
			Tag string `json:"tag"`
		}
		// An element that is not an object has no tag.
		if json.Unmarshal(raw, &outbound) != nil || outbound.Tag == "" {
			continue
		}
		if slices.ContainsFunc(s.Groups, func(g Group) bool { return g.Name == outbound.Tag }) {
			f := newFault(ProblemNameTaken, "the name is the tag of an outbound of the base template", "name", outbound.Tag)
			problems = append(problems, f.problem(outbound.Tag, nil))
		}
	}
	return problems, nil
}
