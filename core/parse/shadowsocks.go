package parse

import (
	"encoding/base64"
	"errors"
	"net/url"
	"slices"
	"strings"

	"anysub/core/model"
)

// methodNone is the only method that takes an empty password.
const methodNone = "none"

var shadowsocksMethods = []string{
	"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305",
	methodNone, "aes-128-gcm", "aes-192-gcm", "aes-256-gcm",
	"chacha20-ietf-poly1305", "xchacha20-ietf-poly1305",
	"aes-128-ctr", "aes-192-ctr", "aes-256-ctr",
	"aes-128-cfb", "aes-192-cfb", "aes-256-cfb",
	"rc4-md5", "chacha20-ietf", "xchacha20",
}

var shadowsocksPlugins = []string{"obfs-local", "v2ray-plugin"}

// parseShadowsocks parses an ss link. It returns no node if the user info is
// unusable, and the node together with an error for a later failure.
func parseShadowsocks(u uri) (*model.Node, error) {
	method, password, err := parseUserInfo(u.userInfo)
	if err != nil {
		return nil, err
	}
	node := newNode(u, model.ProtocolShadowsocks)

	params, err := parseQuery(u.query, "plugin")
	if err != nil {
		return node, err
	}
	if !slices.Contains(shadowsocksMethods, method) {
		return node, errors.New("unsupported method")
	}
	if password == "" && method != methodNone {
		return node, errors.New("missing password")
	}
	node.Shadowsocks = &model.Shadowsocks{Method: method, Password: password}
	if plugin := params["plugin"]; plugin != "" {
		name, options, _ := strings.Cut(plugin, ";")
		if !slices.Contains(shadowsocksPlugins, name) {
			return node, errors.New("unsupported value of plugin")
		}
		node.Shadowsocks.Plugin, node.Shadowsocks.PluginOpts = name, options
	}
	return node, nil
}

// parseUserInfo reads method and password, written either as
// "method:password" with percent-encoding or as Base64 of it.
func parseUserInfo(userInfo string) (method, password string, err error) {
	badEscape := errors.New("bad percent-encoding in user info")
	if rawMethod, rawPassword, plain := strings.Cut(userInfo, ":"); plain {
		if method, err = url.PathUnescape(rawMethod); err != nil {
			return "", "", badEscape
		}
		if password, err = url.PathUnescape(rawPassword); err != nil {
			return "", "", badEscape
		}
		return method, password, nil
	}
	encoded, err := url.PathUnescape(userInfo)
	if err != nil {
		return "", "", badEscape
	}
	decoded, ok := decodeAnyBase64(encoded)
	if !ok {
		return "", "", errors.New("user info is neither method:password nor Base64")
	}
	method, password, ok = strings.Cut(decoded, ":")
	if !ok {
		return "", "", errors.New("user info holds no method and password")
	}
	return method, password, nil
}

// decodeAnyBase64 decodes the standard or the URL-safe alphabet, padded or not.
func decodeAnyBase64(s string) (string, bool) {
	s = strings.TrimRight(s, "=")
	for _, encoding := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if data, err := encoding.DecodeString(s); err == nil {
			return string(data), true
		}
	}
	return "", false
}
