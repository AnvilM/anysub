package app

import (
	"strconv"

	"anysub/core"
)

// ClientScenario is the higher level form of a scenario that visual editors
// work on: spec section 4.6. A scenario is generated from it before every
// build (ADR-0015).
type ClientScenario struct {
	Target    core.Target
	Templates TemplatePaths
	Include   SourceSet // nodes that go into the config
	Groups    []Group   // order = priority of settings
	Nodes     []NodeSettings
	Use       *Ref // nil = nothing is selected
}

// SourceMode says which nodes of a source a set takes.
type SourceMode string

// Modes of a source in a source set.
const (
	SourceAll  SourceMode = "all"
	SourceOnly SourceMode = "only"
	SourceNone SourceMode = "none"
)

// SourceSet takes nodes by their source.
type SourceSet struct {
	Sources      map[string]SourceChoice
	OtherSources SourceMode // of the sources not listed; empty = none
}

// SourceChoice is the choice for one source.
type SourceChoice struct {
	Mode   SourceMode
	Except []NodeName // with SourceAll only
	Pick   []NodeName // with SourceOnly only
}

// NodeName names a node inside its source.
type NodeName struct {
	Name string
	N    int // occurrence; 0 = 1
}

// NodeRef names a node by its source, name and occurrence (ADR-0016).
type NodeRef struct {
	Source, Name string
	N            int // 0 = 1
}

// Ref names the target of a route or of use. Exactly one field is set; use
// cannot be direct. Text exists only in a draft and is never stored.
type Ref struct {
	Direct bool
	Group  string
	Node   *NodeRef
	Text   string // typed by hand: a group name or an outbound tag
}

// Group is a set of nodes with settings of its own.
type Group struct {
	Name    string
	Members Members
	URLTest *URLTest // set = the group is a urltest outbound
	ClientSettings
}

// Members says which nodes belong to a group.
type Members struct {
	SourceSet
	Filter *Filter  // nil = everything; it does not narrow picked nodes
	Groups []string // nested urltest groups
}

// Filter narrows the sources taken as a whole. Either the simple fields,
// combined with AND, or Expr.
type Filter struct {
	Type         core.Protocol // empty, vless or shadowsocks
	Security     string        // empty, tls or reality
	NameContains []string      // any of them is a substring of the tag
	Expr         *string       // one selection expression
}

// URLTest makes a group a urltest outbound.
type URLTest struct {
	Params map[string]any // applied on top of the group template
}

// ClientSettings are the settings of a group or a node. Nil = no opinion; false and a direct route
// are explicitly off.
type ClientSettings struct {
	VerifyName *bool
	UUID       *string
	Pass       *string
	SNI        *string
	Insecure   *bool
	ResolveDNS *bool
	Route      *Ref
}

// NodeSettings are the settings of a single node.
type NodeSettings struct {
	Ref NodeRef
	ClientSettings
}

// normalized returns the reference with its occurrence set.
func (r NodeRef) normalized() NodeRef {
	if r.N == 0 {
		r.N = 1
	}
	return r
}

// String is the reference as messages show it. It holds no secret.
func (r NodeRef) String() string {
	text := r.Source + "/" + r.Name
	if r.N > 1 {
		text += " #" + strconv.Itoa(r.N)
	}
	return text
}

// refOf is the reference of an available node.
func refOf(node core.NodeInfo) NodeRef {
	return NodeRef{Source: node.Source, Name: node.Name, N: node.Occurrence}
}

// ProblemCode names the situation of a Problem. An interface localizes by it.
type ProblemCode string

// Problem is an error of a client scenario. Group and Node say what it is
// about, if anything. Args are the values of the sentence of Code; they hold
// no secret. Message is the English sentence.
type Problem struct {
	Group   string
	Node    *NodeRef
	Code    ProblemCode
	Args    map[string]string
	Message string
}

// Codes of problems.
const (
	ProblemContentInvalid        ProblemCode = "content-invalid"
	ProblemExpressionInvalid     ProblemCode = "expression-invalid"
	ProblemFilterCombined        ProblemCode = "filter-combined"
	ProblemFilterNameEmpty       ProblemCode = "filter-name-empty"
	ProblemFilterSecurity        ProblemCode = "filter-security-invalid"
	ProblemFilterType            ProblemCode = "filter-type-invalid"
	ProblemGroupCycle            ProblemCode = "group-cycle"
	ProblemGroupMissing          ProblemCode = "group-missing"
	ProblemGroupNameMissing      ProblemCode = "group-name-missing"
	ProblemGroupNotURLTest       ProblemCode = "group-not-urltest"
	ProblemGroupsNeedURLTest     ProblemCode = "groups-need-urltest"
	ProblemNameInvalid           ProblemCode = "name-invalid"
	ProblemNameTaken             ProblemCode = "name-taken"
	ProblemNamesUnreadable       ProblemCode = "names-unreadable"
	ProblemNodeNameMissing       ProblemCode = "node-name-missing"
	ProblemNodeNumberNegative    ProblemCode = "node-number-negative"
	ProblemNodeSourceInvalid     ProblemCode = "node-source-invalid"
	ProblemNothingIncluded       ProblemCode = "nothing-included"
	ProblemOtherSourcesInvalid   ProblemCode = "other-sources-invalid"
	ProblemParamsNotObject       ProblemCode = "params-not-object"
	ProblemRouteGroupEmpty       ProblemCode = "route-group-empty"
	ProblemRouteGroupNotURLTest  ProblemCode = "route-group-not-urltest"
	ProblemRouteMissing          ProblemCode = "route-missing"
	ProblemRouteXrayGroup        ProblemCode = "route-xray-group"
	ProblemRoutesLoop            ProblemCode = "routes-loop"
	ProblemSettingEmpty          ProblemCode = "setting-empty"
	ProblemSourceExceptNeedsAll  ProblemCode = "source-except-needs-all"
	ProblemSourceModeInvalid     ProblemCode = "source-mode-invalid"
	ProblemSourceNameInvalid     ProblemCode = "source-name-invalid"
	ProblemSourceNodeInvalid     ProblemCode = "source-node-invalid"
	ProblemSourcePickNeedsOnly   ProblemCode = "source-pick-needs-only"
	ProblemTargetNotSingle       ProblemCode = "target-not-single"
	ProblemTargetUnknown         ProblemCode = "target-unknown"
	ProblemTemplateInvalid       ProblemCode = "template-invalid"
	ProblemUseMissing            ProblemCode = "use-missing"
)

// Error implements error.
func (p Problem) Error() string {
	switch {
	case p.Group != "":
		return "group " + strconv.Quote(p.Group) + ": " + p.Message
	case p.Node != nil:
		return "outbound " + strconv.Quote(p.Node.String()) + ": " + p.Message
	}
	return p.Message
}
