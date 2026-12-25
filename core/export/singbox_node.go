package export

import (
	"slices"

	"anysub/core/model"
)

// singBoxFingerprints are the uTLS fingerprints sing-box accepts.
var singBoxFingerprints = []string{
	"chrome", "firefox", "edge", "safari", "360", "qq", "ios", "android", "random", "randomized",
}

// fallbackFingerprint replaces a fingerprint reality cannot do without.
const fallbackFingerprint = "chrome"

// singBoxOutbound renders a node with the common fields of the template. Empty
// fields are omitted, false values are kept.
func singBoxOutbound(node *model.Node, common map[string]any) map[string]any {
	outbound := map[string]any{
		"type":        string(node.Protocol),
		"tag":         node.Tag,
		"server":      node.Server,
		"server_port": node.Port,
	}
	switch node.Protocol {
	case model.ProtocolVLESS:
		setString(outbound, "uuid", node.VLESS.UUID)
		setString(outbound, "flow", node.VLESS.Flow)
		if node.TLS != nil {
			outbound["tls"] = singBoxTLS(node.TLS)
		}
		if node.Transport != nil {
			outbound["transport"] = singBoxTransport(node.Transport)
		}
	case model.ProtocolShadowsocks:
		setString(outbound, "method", node.Shadowsocks.Method)
		setString(outbound, "password", node.Shadowsocks.Password)
		setString(outbound, "plugin", node.Shadowsocks.Plugin)
		setString(outbound, "plugin_opts", node.Shadowsocks.PluginOpts)
	}
	result := merge(common, outbound)
	if node.Detour != nil {
		result["detour"] = node.Detour.Tag
	}
	return result
}

func singBoxTLS(t *model.TLS) map[string]any {
	tls := map[string]any{"enabled": true}
	setString(tls, "server_name", t.SNI)
	fingerprint := t.Fingerprint
	accepted := slices.Contains(singBoxFingerprints, fingerprint)
	if t.Security == model.SecurityReality {
		reality := map[string]any{"enabled": true}
		setString(reality, "public_key", t.PublicKey)
		setString(reality, "short_id", t.ShortID)
		tls["reality"] = reality
		// sing-box requires uTLS with reality.
		if !accepted {
			fingerprint, accepted = fallbackFingerprint, true
		}
	} else {
		if len(t.ALPN) > 0 {
			tls["alpn"] = t.ALPN
		}
		if t.Insecure != nil {
			tls["insecure"] = *t.Insecure
		}
	}
	if accepted {
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fingerprint}
	}
	return tls
}

// singBoxTransport renders the ws transport, the only one that passes the
// compatibility filter for sing-box.
func singBoxTransport(t *model.Transport) map[string]any {
	transport := map[string]any{"type": t.Type}
	setString(transport, "path", t.Path)
	if t.Host != "" {
		transport["headers"] = map[string]any{"Host": t.Host}
	}
	return transport
}

func setString(object map[string]any, key, value string) {
	if value != "" {
		object[key] = value
	}
}
