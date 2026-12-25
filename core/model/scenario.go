package model

// Templates holds JSON documents already read. An empty one means {}.
type Templates struct {
	Base        []byte // the user's full config
	Outbound    []byte // common fields of every node
	URLTest     []byte // sing-box: common fields of groups
	Balancer    []byte // Xray: common fields of balancers
	Observatory []byte // Xray: the observatory
}

// Scenario holds the rules that turn nodes into a config.
type Scenario struct {
	Target  Target
	Select  []string // expressions combined with AND
	Exclude []string // expressions combined with OR
	Steps   []Step
	Use     *Use
}

// Step is one rule of a scenario. Exactly one action is set.
type Step struct {
	Where    string // expression; empty = all nodes
	Override *Override
	URLTest  *URLTestStep
	Detour   *DetourStep
}

// Override changes one field of the nodes. Exactly one pointer is set.
type Override struct {
	VLESSUUID            *string
	SSPass               *string
	TLSSNI               *string
	TLSInsecure          *bool
	TLSVerifyNameFromSNI *bool
	ResolveDNS           *bool
}

// URLTestStep creates a urltest group.
type URLTestStep struct {
	Tag    string
	Params map[string]any // applied on top of the group template
}

// DetourStep assigns an intermediate outbound.
type DetourStep struct {
	Via string
}

// Use names the selected outbound.
type Use struct {
	Tag string
}
