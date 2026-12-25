package app

import "encoding/json"

// HasTUN reports whether a config has a TUN inbound: an element of inbounds
// whose type (sing-box) or protocol (Xray) is tun.
func HasTUN(config []byte) bool {
	var parsed struct {
		Inbounds []struct {
			Type     string `json:"type"`
			Protocol string `json:"protocol"`
		} `json:"inbounds"`
	}
	if json.Unmarshal(config, &parsed) != nil {
		return false
	}
	for _, inbound := range parsed.Inbounds {
		if inbound.Type == "tun" || inbound.Protocol == "tun" {
			return true
		}
	}
	return false
}
