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
}
