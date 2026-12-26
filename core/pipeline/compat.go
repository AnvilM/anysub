package pipeline

import (
	"slices"

	"anysub/core/model"
)

const (
	flowVision       = "xtls-rprx-vision"
	flowVisionUDP443 = "xtls-rprx-vision-udp443"
)

// dropUnsupported removes the nodes the target's proxy core refuses, with one
// warning each, and returns them. It runs once, before the expressions, so that they cannot bring
// a node back. Links have no proxy core and no filter.
//
// INV COR-10: a node the pinned core is known to reject never reaches the
// output.
func (r *run) dropUnsupported() (dropped []*model.Node) {
	target := r.scenario.target
	if target == model.TargetLinks {
		return nil
	}
	r.nodes = slices.DeleteFunc(r.nodes, func(node *model.Node) bool {
		reason := unsupported(node, target)
		if reason == "" {
			return false
		}
		r.warn(model.WarningNodeUnsupported, node, "not supported by "+string(target)+": "+reason)
		dropped = append(dropped, node)
		return true
	})
	return dropped
}

// unsupported says why sing-box or Xray refuses the node, or "" if it does not.
// A reason never holds a value of the node: it may be a secret.
func unsupported(node *model.Node, target model.Target) string {
	switch node.Protocol {
	case model.ProtocolVLESS:
		return unsupportedVLESS(node, target)
	case model.ProtocolShadowsocks:
		return unsupportedShadowsocks(node.Shadowsocks, target)
	}
	return ""
}

func unsupportedVLESS(node *model.Node, target model.Target) string {
	xray := target == model.TargetXray
	reality := node.TLS != nil && node.TLS.Security == model.SecurityReality
	if flow := node.VLESS.Flow; flow != "" {
		switch {
		case flow != flowVision && flow != flowVisionUDP443:
			return "unknown flow"
		case flow == flowVisionUDP443 && !xray:
			return "flow " + flowVisionUDP443
		case node.TLS == nil:
			return "flow without tls or reality"
		case node.Transport != nil:
			return "flow with a transport"
		}
	}
	if t := node.Transport; t != nil {
		switch {
		case t.Type == model.TransportXHTTP && !xray:
			return "xhttp transport"
		case t.Type == model.TransportXHTTP && !validXHTTPMode(t.Mode):
			return "unknown xhttp mode"
		case t.Type == model.TransportWS && reality && xray:
			return "reality with ws"
		}
	}
	if reality {
		switch {
		case !validRealityKey(node.TLS.PublicKey):
			return "invalid reality public key"
		case !validShortID(node.TLS.ShortID):
			return "invalid reality short id"
		}
	}
	if xray {
		switch {
		case node.TLS == nil && !privateServer(node.Server):
			return "no tls and no reality to a public server"
		case !validXrayUUID(node.VLESS.UUID):
			return "invalid UUID"
		}
	}
	return ""
}

func unsupportedShadowsocks(s *model.Shadowsocks, target model.Target) string {
	if !valid2022Password(s.Method, s.Password) {
		return "invalid password for a 2022 method"
	}
	if target == model.TargetXray {
		switch {
		case !slices.Contains(xrayMethods, s.Method):
			return "method is not available"
		case s.Plugin != "":
			// Xray ignores a plugin, so the node could not connect (ADR-0005).
			return "shadowsocks plugin"
		}
		return ""
	}
	if s.Plugin != "" && !validSingBoxPlugin(s.Plugin, s.PluginOpts) {
		return "unsupported plugin mode"
	}
	return ""
}
