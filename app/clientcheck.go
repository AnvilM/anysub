package app

import (
	"errors"
	"slices"

	"anysub/core"
)

// validateClientScenario returns the errors that need no subscription content:
// spec section 4.6.3. No message holds a secret.
func validateClientScenario(s ClientScenario) []Problem {
	var problems []Problem
	add := func(group string, node *NodeRef, f fault) {
		problems = append(problems, f.problem(group, node))
	}
	switch s.Target {
	case core.TargetSingBox, core.TargetXray, core.TargetLinks:
	default:
		add("", nil, newFault(ProblemTargetUnknown, "unknown target"))
	}
	if err := checkTemplateKinds(ScenarioFile{
		Scenario:  core.Scenario{Target: s.Target},
		Templates: s.Templates,
	}); err != nil {
		add("", nil, newFault(ProblemTemplateInvalid, err.Error(), "detail", err.Error()))
	}
	for _, f := range checkSourceSet(s.Include) {
		f.message = "include: " + f.message
		add("", nil, f)
	}

	groups := map[string]*Group{}
	for i := range s.Groups {
		group := &s.Groups[i]
		switch {
		case group.Name == "":
			add("", nil, newFault(ProblemGroupNameMissing, "a group needs a name"))
		case groups[group.Name] != nil:
			add(group.Name, nil, newFault(ProblemNameTaken, "the name is used by another group", "name", group.Name))
		default:
			groups[group.Name] = group
		}
	}
	// reference checks a target of a route or of use. subject names what has
	// the route; it is empty for use.
	reference := func(ref *Ref, subject string) fault {
		use := subject == ""
		missing := func(message string) fault {
			if use {
				return newFault(ProblemUseMissing, message)
			}
			return newFault(ProblemRouteMissing, message, "node", subject)
		}
		if ref.Text != "" {
			return missing("no group or outbound " + quoted(ref.Text))
		}
		set := 0
		for _, is := range []bool{ref.Direct, ref.Group != "", ref.Node != nil} {
			if is {
				set++
			}
		}
		switch {
		case set != 1 || ref.Direct && use:
			return newFault(ProblemTargetNotSingle, "exactly one target is needed")
		case ref.Node != nil:
			return checkNodeRef(*ref.Node)
		case ref.Group != "" && groups[ref.Group] == nil:
			return missing("no group " + quoted(ref.Group))
		case ref.Group != "" && groups[ref.Group].URLTest == nil:
			code := ProblemRouteGroupNotURLTest
			if use {
				code = ProblemGroupNotURLTest
			}
			return newFault(code, "group "+quoted(ref.Group)+" is not a urltest group", "group", ref.Group)
		}
		return fault{}
	}
	settings := func(group string, node *NodeRef, v ClientSettings) {
		for _, item := range []struct {
			name  string
			value *string
		}{{"uuid", v.UUID}, {"pass", v.Pass}, {"sni", v.SNI}} {
			if item.value != nil && *item.value == "" {
				add(group, node, newFault(ProblemSettingEmpty, item.name+" is empty", "setting", item.name))
			}
		}
		if v.Route == nil {
			return
		}
		subject := group
		if node != nil {
			subject = node.String()
		}
		if f := reference(v.Route, subject); f.found() {
			f.message = "route: " + f.message
			add(group, node, f)
		} else if v.Route.Group != "" && s.Target == core.TargetXray {
			add(group, node, newFault(ProblemRouteXrayGroup, "route: Xray cannot connect through a urltest group"))
		}
	}

	for i := range s.Groups {
		group := &s.Groups[i]
		for _, f := range checkSourceSet(group.Members.SourceSet) {
			add(group.Name, nil, f)
		}
		if f := checkFilter(group.Members.Filter); f.found() {
			add(group.Name, nil, f)
		}
		if len(group.Members.Groups) > 0 && group.URLTest == nil {
			add(group.Name, nil, newFault(ProblemGroupsNeedURLTest, "only a urltest group can hold other groups"))
		}
		for _, name := range group.Members.Groups {
			switch {
			case groups[name] == nil:
				add(group.Name, nil, newFault(ProblemGroupMissing, "no group "+quoted(name), "group", name))
			case groups[name].URLTest == nil:
				add(group.Name, nil, newFault(ProblemGroupNotURLTest, "group "+quoted(name)+" is not a urltest group", "group", name))
			}
		}
		if nests(groups, group.Name, group.Name, map[string]bool{}) {
			add(group.Name, nil, newFault(ProblemGroupCycle, "the group holds itself through nested groups", "group", group.Name))
		}
		settings(group.Name, nil, group.ClientSettings)
	}
	for i := range s.Nodes {
		ref := s.Nodes[i].Ref
		if f := checkNodeRef(ref); f.found() {
			add("", &ref, f)
		}
		settings("", &ref, s.Nodes[i].ClientSettings)
	}
	if s.Use != nil {
		if f := reference(s.Use, ""); f.found() {
			f.message = "use: " + f.message
			add("", nil, f)
		}
	}
	return problems
}

// fault is a problem before it is attached to a group or an outbound. The zero
// value means that nothing is wrong.
type fault struct {
	code    ProblemCode
	args    map[string]string
	message string
}

// newFault takes the arguments as name and value pairs.
func newFault(code ProblemCode, message string, pairs ...string) fault {
	f := fault{code: code, message: message}
	for i := 0; i+1 < len(pairs); i += 2 {
		if f.args == nil {
			f.args = map[string]string{}
		}
		f.args[pairs[i]] = pairs[i+1]
	}
	return f
}

func (f fault) found() bool { return f.code != "" }

func (f fault) problem(group string, node *NodeRef) Problem {
	return Problem{Group: group, Node: node, Code: f.code, Args: f.args, Message: f.message}
}

// nests reports whether target is nested in the group, directly or not.
func nests(groups map[string]*Group, group, target string, seen map[string]bool) bool {
	current := groups[group]
	if current == nil {
		return false
	}
	if slices.Contains(current.Members.Groups, target) {
		return true
	}
	for _, name := range current.Members.Groups {
		if !seen[name] {
			seen[name] = true
			if nests(groups, name, target, seen) {
				return true
			}
		}
	}
	return false
}

func checkNodeRef(ref NodeRef) fault {
	switch {
	case CheckName(ref.Source) != nil:
		return newFault(ProblemNodeSourceInvalid, "a node reference has an invalid source name")
	case ref.Name == "":
		return newFault(ProblemNodeNameMissing, "a node reference needs a name")
	case ref.N < 0:
		return newFault(ProblemNodeNumberNegative, "the number of a node reference is negative")
	}
	return fault{}
}

func checkSourceSet(set SourceSet) []fault {
	var faults []fault
	switch set.OtherSources {
	case "", SourceNone, SourceAll:
	default:
		faults = append(faults, newFault(ProblemOtherSourcesInvalid, "other_sources must be none or all"))
	}
	for _, source := range sortedNames(set.Sources) {
		// The name comes from a hand-written file and may be a secret.
		if err := CheckName(source); err != nil {
			faults = append(faults, newFault(ProblemSourceNameInvalid, "source: "+err.Error(), "detail", err.Error()))
			continue
		}
		choice := set.Sources[source]
		add := func(code ProblemCode, message string) {
			faults = append(faults, newFault(code, "source "+quoted(source)+": "+message, "source", source))
		}
		switch choice.Mode {
		case SourceAll, SourceOnly, SourceNone:
		default:
			add(ProblemSourceModeInvalid, "mode must be all, only or none")
		}
		if len(choice.Except) > 0 && choice.Mode != SourceAll {
			add(ProblemSourceExceptNeedsAll, "except needs mode all")
		}
		if len(choice.Pick) > 0 && choice.Mode != SourceOnly {
			add(ProblemSourcePickNeedsOnly, "pick needs mode only")
		}
		for _, node := range slices.Concat(choice.Except, choice.Pick) {
			if node.Name == "" || node.N < 0 {
				add(ProblemSourceNodeInvalid, "a node needs a name and a positive number")
				break
			}
		}
	}
	return faults
}

func checkFilter(filter *Filter) fault {
	if filter == nil {
		return fault{}
	}
	if filter.Expr != nil {
		if filter.Type != "" || filter.Security != "" || len(filter.NameContains) > 0 {
			return newFault(ProblemFilterCombined, "filter: expr cannot be combined with the other fields")
		}
		if err := checkExpression(*filter.Expr); err != nil {
			return newFault(ProblemExpressionInvalid, "filter: "+err.Error(), "detail", err.Error())
		}
		return fault{}
	}
	switch filter.Type {
	case "", core.ProtocolVLESS, core.ProtocolShadowsocks:
	default:
		return newFault(ProblemFilterType, "filter: type must be vless or shadowsocks")
	}
	switch filter.Security {
	case "", "tls", "reality":
	default:
		return newFault(ProblemFilterSecurity, "filter: security must be tls or reality")
	}
	if slices.Contains(filter.NameContains, "") {
		return newFault(ProblemFilterNameEmpty, "filter: name_contains has an empty value")
	}
	return fault{}
}

// checkExpression compiles one selection expression. An empty one is invalid.
func checkExpression(expression string) error {
	if expression == "" {
		return errors.New("the expression is empty")
	}
	err := core.Check(core.Scenario{Target: core.TargetSingBox, Select: []string{expression}})
	if inner := errors.Unwrap(err); inner != nil {
		return inner
	}
	return err
}
