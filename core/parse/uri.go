package parse

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	schemeVLESS       = "vless"
	schemeShadowsocks = "ss"
)

// uri is a link split into its parts. Nothing is decoded.
type uri struct {
	scheme   string // lower case
	userInfo string
	host     string // without brackets
	port     uint16
	query    string
	fragment string
}

// splitURI splits scheme://userInfo@host:port[/][?query][#fragment]. Links of
// real subscriptions are not always valid URLs, so url.Parse is not used.
func splitURI(line string) (uri, error) {
	var u uri
	scheme, rest, ok := strings.Cut(line, "://")
	u.scheme = strings.ToLower(scheme)
	if !ok || (u.scheme != schemeVLESS && u.scheme != schemeShadowsocks) {
		return u, errors.New("unsupported scheme")
	}
	rest, u.fragment, _ = strings.Cut(rest, "#")
	rest, u.query, _ = strings.Cut(rest, "?")
	at := strings.LastIndexByte(rest, '@')
	if at < 0 {
		return u, errors.New("missing user info")
	}
	u.userInfo = rest[:at]
	var err error
	u.host, u.port, err = splitHostPort(strings.TrimSuffix(rest[at+1:], "/"))
	return u, err
}

func splitHostPort(s string) (string, uint16, error) {
	var host, port string
	if bracketed, ok := strings.CutPrefix(s, "["); ok {
		inside, after, closed := strings.Cut(bracketed, "]")
		addr, err := netip.ParseAddr(inside)
		if !closed || err != nil || !addr.Is6() {
			return "", 0, errors.New("invalid IPv6 host")
		}
		after, ok = strings.CutPrefix(after, ":")
		if !ok {
			return "", 0, errors.New("missing port")
		}
		host, port = inside, after
	} else {
		colon := strings.LastIndexByte(s, ':')
		if colon < 0 {
			return "", 0, errors.New("missing port")
		}
		host, port = s[:colon], s[colon+1:]
		switch {
		case host == "":
			return "", 0, errors.New("missing host")
		case strings.Contains(host, ":"):
			return "", 0, errors.New("IPv6 host must be in brackets")
		case strings.ContainsAny(host, " \t/[]"):
			return "", 0, errors.New("invalid host")
		}
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return "", 0, errors.New("invalid port")
	}
	return host, uint16(n), nil
}

// parseQuery splits a raw query at "&" only, so that a raw ";" survives. The
// first value of a repeated parameter counts. known lists the parameter names
// an error may mention.
func parseQuery(raw string, known ...string) (map[string]string, error) {
	params := map[string]string{}
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		rawName, rawValue, _ := strings.Cut(part, "=")
		name, err := url.QueryUnescape(rawName)
		if err != nil {
			return nil, errors.New("bad percent-encoding in a parameter name")
		}
		value, err := url.QueryUnescape(rawValue)
		if err != nil {
			if slices.Contains(known, name) {
				return nil, fmt.Errorf("bad percent-encoding in parameter %s", name)
			}
			return nil, errors.New("bad percent-encoding in an unknown parameter")
		}
		if _, seen := params[name]; !seen {
			params[name] = value
		}
	}
	return params, nil
}
