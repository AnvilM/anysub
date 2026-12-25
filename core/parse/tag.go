package parse

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"

	"anysub/core/model"
)

// decodeTag decodes the fragment of a link: Base64 if it looks like it,
// otherwise percent-encoding, otherwise the text as is.
func decodeTag(fragment string) string {
	if decoded, ok := DecodeBase64Tag(fragment); ok {
		return decoded
	}
	if hasPercentEscape(fragment) {
		if decoded, err := url.QueryUnescape(fragment); err == nil {
			return decoded
		}
	}
	return fragment
}

// DecodeBase64Tag decodes s if it is canonical standard Base64 of mostly
// printable text. A link exporter uses it to keep a tag from being taken for
// Base64.
func DecodeBase64Tag(s string) (string, bool) {
	if s == "" || len(s)%4 != 0 {
		return "", false
	}
	data, err := base64.StdEncoding.DecodeString(s)
	// Re-encoding rejects everything that is not canonical, including line breaks.
	if err != nil || len(data) == 0 || base64.StdEncoding.EncodeToString(data) != s {
		return "", false
	}
	printable := 0
	for _, b := range data {
		if (b >= 0x20 && b <= 0x7e) || b == '\t' || b == '\r' || b == '\n' {
			printable++
		}
	}
	if printable*100 <= len(data)*85 {
		return "", false
	}
	return string(data), true
}

func hasPercentEscape(s string) bool {
	for i := strings.IndexByte(s, '%'); i >= 0 && i+2 < len(s); i++ {
		if s[i] == '%' && isHex(s[i+1]) && isHex(s[i+2]) {
			return true
		}
	}
	return false
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// defaultTag names a node whose link has no tag.
func defaultTag(protocol model.Protocol, host string, port uint16) string {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return string(protocol) + "-" + host + ":" + strconv.Itoa(int(port))
}
