package model

import (
	"context"
	"net/netip"
)

// Request is everything a build needs.
type Request struct {
	Inputs    []Input // in the order set by the build
	Scenario  Scenario
	Templates Templates
	Resolver  Resolver // needed only for resolve-dns
	Use       string   // selected tag; empty = not set
}

// Input is the decoded text of one subscription.
type Input struct {
	Source string
	Data   []byte
}

// Resolver looks up the address of a host.
type Resolver interface {
	Resolve(ctx context.Context, host string) (netip.Addr, error)
}

// Result is the outcome of a build.
type Result struct {
	Output   []byte
	Nodes    []NodeInfo // all resulting nodes and groups
	Warnings []Warning
}

// NodeInfo describes a resulting node or group. It holds no secrets.
type NodeInfo struct {
	Tag          string
	Type         Protocol
	Server       string // empty for urltest
	Port         uint16
	Source       string
	Members      []string // urltest only
	Selected     bool
	OriginServer string // address from the subscription; empty for urltest
	Name         string // tag as parsed, before any " #n" suffix; empty for urltest
	Occurrence   int    // 1-based number among the nodes of the source with this Name
	Security     string // SecurityTLS, SecurityReality or empty
	Transport    string // TransportWS, TransportXHTTP or empty
}

// NodeList is what a build of a request could use.
type NodeList struct {
	Nodes       []NodeInfo // in output order
	Matches     [][]string // for each expression, the tags it matches, in node order
	Unsupported []NodeInfo // dropped by the compatibility filter
	Warnings    []Warning
}
