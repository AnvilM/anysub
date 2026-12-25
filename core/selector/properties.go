package selector

import (
	"errors"
	"strconv"
	"strings"

	"anysub/core/model"
)

// property describes one name an expression can test.
type property struct {
	name string // lower case
	// get returns the value of a node; false means the node has none.
	get        func(*model.Node) (string, bool)
	operators  []operator        // allowed operators; nil = all
	ignoreCase bool              // values are compared case-insensitively
	aliases    map[string]string // other names of values, for = and != only
	// validate checks a value and returns its canonical form; nil = any value.
	validate func(string) (string, error)
}

// prepare turns a value written in an expression into the form it is compared
// in.
func (p *property) prepare(value string, op operator) (string, error) {
	if p.ignoreCase {
		value = strings.ToLower(value)
	}
	if full, ok := p.aliases[value]; ok && (op == opEqual || op == opNotEqual) {
		value = full
	}
	if p.validate != nil {
		return p.validate(value)
	}
	return value, nil
}

// properties lists every property. It is never modified.
var properties = []*property{
	{
		name: "type",
		get: func(n *model.Node) (string, bool) {
			return nonEmpty(string(n.Protocol))
		},
		ignoreCase: true,
		aliases:    map[string]string{"ss": string(model.ProtocolShadowsocks)},
	},
	{name: "tag", get: func(n *model.Node) (string, bool) { return nonEmpty(n.Tag) }},
	{name: "source", get: func(n *model.Node) (string, bool) { return nonEmpty(n.Source) }},
	{name: "server", get: func(n *model.Node) (string, bool) { return nonEmpty(n.Server) }},
	{
		name: "port",
		get: func(n *model.Node) (string, bool) {
			return strconv.Itoa(int(n.Port)), n.Port != 0
		},
		operators: []operator{opEqual, opNotEqual},
		validate:  validatePort,
	},
	{
		name: "security",
		get: tlsValue(func(t *model.TLS) string {
			return t.Security
		}),
		ignoreCase: true,
	},
	{name: "sni", get: tlsValue(func(t *model.TLS) string { return t.SNI })},
	{name: "fingerprint", get: tlsValue(func(t *model.TLS) string { return t.Fingerprint })},
	{
		name: "transport",
		get: func(n *model.Node) (string, bool) {
			if n.Transport == nil {
				return "", false
			}
			return nonEmpty(n.Transport.Type)
		},
	},
	{
		name: "flow",
		get: func(n *model.Node) (string, bool) {
			if n.VLESS == nil {
				return "", false
			}
			return nonEmpty(n.VLESS.Flow)
		},
	},
	{
		name: "method",
		get: shadowsocksValue(func(s *model.Shadowsocks) string {
			return s.Method
		}),
	},
	{
		name: "plugin",
		get: shadowsocksValue(func(s *model.Shadowsocks) string {
			return s.Plugin
		}),
	},
}

// lookupProperty finds a property by its name in any letter case.
func lookupProperty(name string) (*property, bool) {
	name = strings.ToLower(name)
	for _, p := range properties {
		if p.name == name {
			return p, true
		}
	}
	return nil, false
}

func nonEmpty(s string) (string, bool) {
	return s, s != ""
}

func tlsValue(field func(*model.TLS) string) func(*model.Node) (string, bool) {
	return func(n *model.Node) (string, bool) {
		if n.TLS == nil {
			return "", false
		}
		return nonEmpty(field(n.TLS))
	}
}

func shadowsocksValue(field func(*model.Shadowsocks) string) func(*model.Node) (string, bool) {
	return func(n *model.Node) (string, bool) {
		if n.Shadowsocks == nil {
			return "", false
		}
		return nonEmpty(field(n.Shadowsocks))
	}
}

func validatePort(value string) (string, error) {
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil || port == 0 {
		return "", errors.New("port must be an integer from 1 to 65535")
	}
	return strconv.FormatUint(port, 10), nil
}
