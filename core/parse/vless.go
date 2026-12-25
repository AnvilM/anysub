package parse

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"anysub/core/model"
)

// alpnPattern is the form of an alpn element that is kept.
var alpnPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

// parseVLESS parses a vless link. It returns no node if the user info is
// unusable, and the node together with an error for a later failure.
// INV COR-5: allowInsecure and insecure parameters of a link are never read.
func parseVLESS(u uri) (*model.Node, error) {
	uuid, err := url.PathUnescape(u.userInfo)
	if err != nil {
		return nil, errors.New("bad percent-encoding in user info")
	}
	if uuid == "" {
		return nil, errors.New("missing UUID")
	}
	node := newNode(u, model.ProtocolVLESS)

	params, err := parseQuery(u.query,
		"security", "sni", "pbk", "sid", "spx", "fp", "alpn", "flow",
		"encryption", "headerType", "type", "path", "host", "mode", "extra")
	if err != nil {
		return node, err
	}
	switch params["encryption"] {
	case "", "none":
	default:
		return node, errors.New("unsupported value of encryption")
	}
	switch params["headerType"] {
	case "", "none":
	default:
		return node, errors.New("unsupported value of headerType")
	}
	node.VLESS = &model.VLESS{UUID: uuid, Flow: params["flow"]}
	if node.TLS, err = vlessTLS(params); err != nil {
		return node, err
	}
	if node.Transport, err = vlessTransport(params); err != nil {
		return node, err
	}
	return node, nil
}

func vlessTLS(params map[string]string) (*model.TLS, error) {
	security := params["security"]
	switch security {
	case "", "none":
		return nil, nil
	case model.SecurityTLS, model.SecurityReality:
	default:
		return nil, errors.New("unsupported value of security")
	}
	tls := &model.TLS{
		Security:    security,
		SNI:         params["sni"],
		Fingerprint: strings.ToLower(params["fp"]),
	}
	if tls.SNI == "" {
		return nil, errors.New("missing sni")
	}
	if security == model.SecurityTLS {
		tls.ALPN = parseALPN(params["alpn"])
		return tls, nil
	}
	tls.PublicKey = params["pbk"]
	if tls.PublicKey == "" {
		return nil, errors.New("missing pbk")
	}
	tls.ShortID = params["sid"]
	tls.SpiderX = params["spx"]
	return tls, nil
}

func parseALPN(s string) []string {
	var list []string
	for _, item := range strings.Split(s, ",") {
		if alpnPattern.MatchString(item) && !slices.Contains(list, item) {
			list = append(list, item)
		}
	}
	return list
}

func vlessTransport(params map[string]string) (*model.Transport, error) {
	switch params["type"] {
	case "", "tcp", "raw":
		return nil, nil
	case model.TransportWS:
		if params["path"] == "" {
			return nil, errors.New("missing path")
		}
		return &model.Transport{
			Type: model.TransportWS,
			Path: params["path"],
			Host: params["host"],
		}, nil
	case model.TransportXHTTP:
		transport := &model.Transport{
			Type: model.TransportXHTTP,
			Path: params["path"],
			Host: params["host"],
			Mode: params["mode"],
		}
		if raw := params["extra"]; raw != "" {
			extra, err := parseExtra(raw)
			if err != nil {
				return nil, err
			}
			transport.Extra = extra
		}
		return transport, nil
	default:
		return nil, errors.New("unsupported value of type")
	}
}

// parseExtra decodes the extra parameter, which must be one JSON object.
func parseExtra(raw string) (map[string]any, error) {
	invalid := errors.New("extra is not a JSON object")
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, invalid
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, invalid
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, invalid
	}
	removeAllowInsecure(object)
	return object, nil
}

// removeAllowInsecure deletes every allowInsecure key at any depth.
// INV COR-5: a link cannot disable certificate verification through extra.
func removeAllowInsecure(value any) {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			if strings.EqualFold(key, "allowInsecure") {
				delete(value, key)
				continue
			}
			removeAllowInsecure(child)
		}
	case []any:
		for _, child := range value {
			removeAllowInsecure(child)
		}
	}
}
