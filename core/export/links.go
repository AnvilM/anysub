package export

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"anysub/core/model"
	"anysub/core/parse"
)

// Links renders one link per node, in set order, each line ending with a
// newline. Groups are skipped. What the link format does not have is not
// written: detour, source, certificate verification settings and the original
// address.
func Links(nodes []*model.Node) ([]byte, error) {
	var buffer bytes.Buffer
	for _, node := range nodes {
		var link string
		var err error
		switch node.Protocol {
		case model.ProtocolVLESS:
			link, err = vlessLink(node)
		case model.ProtocolShadowsocks:
			link = shadowsocksLink(node)
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		buffer.WriteString(link)
		buffer.WriteByte('\n')
	}
	return buffer.Bytes(), nil
}

func vlessLink(node *model.Node) (string, error) {
	var query []string
	add := func(name, value string) {
		if value != "" {
			query = append(query, name+"="+escapeValue(value))
		}
	}
	// INV COR-5: no parameter that disables certificate verification is written.
	if t := node.TLS; t != nil {
		add("security", t.Security)
		add("sni", t.SNI)
		add("pbk", t.PublicKey)
		add("sid", t.ShortID)
		add("spx", t.SpiderX)
		add("fp", t.Fingerprint)
		add("alpn", strings.Join(t.ALPN, ","))
	}
	add("flow", node.VLESS.Flow)
	if t := node.Transport; t != nil {
		add("type", t.Type)
		add("path", t.Path)
		add("host", t.Host)
		add("mode", t.Mode)
		if t.Extra != nil {
			extra, err := compactJSON(t.Extra)
			if err != nil {
				return "", err
			}
			add("extra", extra)
		}
	}
	link := "vless://" + escapeValue(node.VLESS.UUID) + "@" + address(node)
	if len(query) > 0 {
		link += "?" + strings.Join(query, "&")
	}
	return link + "#" + escapeTag(node.Tag), nil
}

func shadowsocksLink(node *model.Node) string {
	s := node.Shadowsocks
	userInfo := base64.RawURLEncoding.EncodeToString([]byte(s.Method + ":" + s.Password))
	link := "ss://" + userInfo + "@" + address(node)
	if s.Plugin != "" {
		plugin := s.Plugin
		if s.PluginOpts != "" {
			plugin += ";" + s.PluginOpts
		}
		link += "?plugin=" + escapeValue(plugin)
	}
	return link + "#" + escapeTag(node.Tag)
}

// address is the host and port of the node, an IPv6 host in brackets.
func address(node *model.Node) string {
	host := node.Server
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return host + ":" + strconv.Itoa(int(node.Port))
}

// escapeValue percent-encodes a value. A space is written as %20, so that the
// result reads the same with and without query unescaping.
func escapeValue(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// escapeTag percent-encodes a tag so that the parser gives it back.
//
// INV COR-9: "+" is always encoded, and a result the parser would take for
// Base64 gets its first character encoded.
func escapeTag(tag string) string {
	escaped := strings.ReplaceAll(url.PathEscape(tag), "+", "%2B")
	if _, ok := parse.DecodeBase64Tag(escaped); ok {
		escaped = fmt.Sprintf("%%%02X", escaped[0]) + escaped[1:]
	}
	return escaped
}

// compactJSON writes a value with sorted keys and unescaped HTML characters.
func compactJSON(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", fmt.Errorf("encode extra: %w", err)
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}
