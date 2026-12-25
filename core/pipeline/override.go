package pipeline

import "anysub/core/model"

// override changes one field of the matched nodes. Nodes the action does not
// apply to and groups are left as they are. A value is not checked again
// against the compatibility limits.
//
// INV COR-3: steps run in order, so the last override of a field wins.
func (r *run) override(o *model.Override, matched []*model.Node) error {
	if o.ResolveDNS != nil {
		return r.resolveDNS(matched)
	}
	for _, node := range matched {
		ordinaryTLS := node.TLS != nil && node.TLS.Security == model.SecurityTLS
		switch {
		case o.VLESSUUID != nil:
			if node.VLESS != nil {
				node.VLESS.UUID = *o.VLESSUUID
			}
		case o.SSPass != nil:
			if node.Shadowsocks != nil {
				node.Shadowsocks.Password = *o.SSPass
			}
		case o.TLSSNI != nil:
			if ordinaryTLS {
				node.TLS.SNI = *o.TLSSNI
			}
		case o.TLSInsecure != nil:
			if ordinaryTLS {
				insecure := *o.TLSInsecure
				node.TLS.Insecure = &insecure
			}
		case o.TLSVerifyNameFromSNI != nil:
			if ordinaryTLS {
				node.TLS.VerifyName = node.TLS.SNI
			}
		}
	}
	return nil
}

// warnInsecure reports the nodes whose tls-insecure an Xray config cannot
// express.
func (r *run) warnInsecure() {
	if r.scenario.target != model.TargetXray {
		return
	}
	for _, node := range r.nodes {
		if node.TLS != nil && node.TLS.Insecure != nil && *node.TLS.Insecure {
			r.warn(model.WarningTLSInsecureUnsupported, node, "tls-insecure is not supported by Xray")
		}
	}
}
