package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"

	"anysub/core"
)

// contentKind is what a subscription returned.
type contentKind int

const (
	kindLinks  contentKind = iota + 1 // a list of links
	kindConfig                        // a ready JSON config
)

// linkStart matches the start of a line that holds a link.
var linkStart = regexp.MustCompile(`(?mi)^[a-z][a-z0-9+.-]*://`)

var percentEscape = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

// detect finds the format of a subscription and decodes it, in the order of
// spec section 5.
func detect(data []byte) ([]byte, contentKind, error) {
	text := bytes.TrimSpace(data)
	if json.Valid(text) || !linkStart.Match(text) {
		if decoded, ok := decodeBase64(text); ok {
			text = bytes.TrimSpace(decoded)
		} else if percentEscape.Match(text) {
			if decoded, err := url.PathUnescape(string(text)); err == nil {
				text = bytes.TrimSpace([]byte(decoded))
			}
		}
	}
	if json.Valid(text) {
		return text, kindConfig, nil
	}
	if first := linkStart.FindIndex(text); first != nil {
		text = bytes.ReplaceAll(text[first[0]:], []byte("\r"), nil)
	}
	if bytes.Contains(text, []byte("://")) {
		return text, kindLinks, nil
	}
	return nil, 0, errors.New("unsupported subscription format")
}

// decodeBase64 decodes the standard or the URL-safe alphabet, padded or not.
// Whitespace is ignored.
func decodeBase64(data []byte) ([]byte, bool) {
	compact := bytes.TrimRight(bytes.Join(bytes.Fields(data), nil), "=")
	if len(compact) == 0 {
		return nil, false
	}
	for _, encoding := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if decoded, err := encoding.DecodeString(string(compact)); err == nil {
			return decoded, true
		}
	}
	return nil, false
}

// imported is a subscription that can be used.
type imported struct {
	data []byte // decoded
	kind contentKind
}

// importContent accepts a download if it is a ready config or a link list with
// at least one node. The warnings are those of the skipped lines.
func importContent(ctx context.Context, source string, data []byte) (imported, []core.Warning, error) {
	decoded, kind, err := detect(data)
	if err != nil {
		return imported{}, nil, err
	}
	content := imported{data: decoded, kind: kind}
	if kind == kindConfig {
		return content, nil, nil
	}
	result, err := core.Build(ctx, core.Request{
		Inputs:   []core.Input{{Source: source, Data: decoded}},
		Scenario: core.Scenario{Target: core.TargetLinks},
	})
	var warnings []core.Warning
	for _, warning := range result.Warnings {
		if warning.Code == core.WarningLinkSkipped {
			warnings = append(warnings, warning)
		}
	}
	if err != nil {
		return imported{}, warnings, err
	}
	return content, warnings, nil
}
