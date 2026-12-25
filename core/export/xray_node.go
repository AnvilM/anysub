package export

import (
	"slices"
	"strings"

	"anysub/core/model"
)

// xrayFingerprints are the uTLS fingerprints Xray accepts.
var xrayFingerprints = append(slices.Clone(singBoxFingerprints), "randomizednoalpn")

// xrayOutbound renders a node with the common fields of the template. Settings
// are flat: Xray rejects the nested vnext and servers lists. Empty fields and
// objects are omitted.
func xrayOutbound(node *model.Node, common map[string]any) map[string]any {
	settings := map[string]any{
		"address": node.Server,
		"port":    node.Port,
	}
	switch node.Protocol {
	case model.ProtocolVLESS:
		setString(settings, "id", node.VLESS.UUID)
		settings["encryption"] = "none"
		setString(settings, "flow", node.VLESS.Flow)
	case model.ProtocolShadowsocks:
		setString(settings, "method", node.Shadowsocks.Method)
		setString(settings, "password", node.Shadowsocks.Password)
	}
	outbound := map[string]any{
		"protocol": string(node.Protocol),
		"tag":      node.Tag,
		"settings": settings,
	}
	if stream := xrayStream(node); len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
	// The merge is deep, so the detour survives a sockopt of the template.
	return merge(common, outbound)
}

func xrayStream(node *model.Node) map[string]any {
	stream := map[string]any{}
	if t := node.TLS; t != nil {
		stream["security"] = t.Security
		if t.Security == model.SecurityReality {
			setObject(stream, "realitySettings", xrayReality(t))
		} else {
			setObject(stream, "tlsSettings", xrayTLS(t))
		}
	}
	if t := node.Transport; t != nil {
		settings := map[string]any{}
		setString(settings, "path", t.Path)
		setString(settings, "host", t.Host)
		switch t.Type {
		case model.TransportWS:
			stream["method"] = "websocket"
			setObject(stream, "wsSettings", settings)
		case model.TransportXHTTP:
			stream["method"] = "xhttp"
			setString(settings, "mode", t.Mode)
			setObject(settings, "extra", t.Extra)
			setObject(stream, "xhttpSettings", settings)
		}
	}
	if node.Detour != nil {
		stream["sockopt"] = map[string]any{"dialerProxy": node.Detour.Tag}
	}
	return stream
}

// xrayTLS renders tlsSettings.
//
// INV COR-6: allowInsecure is never written (ADR-0001).
func xrayTLS(t *model.TLS) map[string]any {
	tls := map[string]any{}
	setString(tls, "serverName", t.SNI)
	if slices.Contains(xrayFingerprints, t.Fingerprint) {
		tls["fingerprint"] = t.Fingerprint
	}
	if len(t.ALPN) > 0 {
		tls["alpn"] = t.ALPN
	}
	setString(tls, "verifyPeerCertByName", t.VerifyName)
	return tls
}

func xrayReality(t *model.TLS) map[string]any {
	reality := map[string]any{}
	setString(reality, "serverName", t.SNI)
	// Reality cannot do without a fingerprint.
	reality["fingerprint"] = fallbackFingerprint
	if slices.Contains(xrayFingerprints, t.Fingerprint) {
		reality["fingerprint"] = t.Fingerprint
	}
	setString(reality, "password", t.PublicKey)
	setString(reality, "shortId", t.ShortID)
	if strings.HasPrefix(t.SpiderX, "/") {
		reality["spiderX"] = t.SpiderX
	}
	return reality
}

func setObject(object map[string]any, key string, value map[string]any) {
	if len(value) > 0 {
		object[key] = value
	}
}
