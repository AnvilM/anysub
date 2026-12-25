package pipeline

import (
	"encoding/base64"
	"encoding/hex"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// xrayMethods are the Shadowsocks methods Xray accepts.
var xrayMethods = []string{
	"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305",
	"aes-128-gcm", "aes-256-gcm", "chacha20-ietf-poly1305", "xchacha20-ietf-poly1305",
}

// privateSuffixes are the domains Xray treats as private, subdomains included.
var privateSuffixes = []string{
	"lan", "localdomain", "example", "invalid", "localhost", "test", "local", "home.arpa", "internal",
}

var uuidPattern = regexp.MustCompile(
	`^([0-9A-Fa-f]{32}|[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12})$`)

const (
	maxShortUUID = 30 // bytes of a UUID written as a plain string
	maxShortID   = 16 // hex characters
)

// validXrayUUID accepts a UUID and a string Xray derives one from.
func validXrayUUID(s string) bool {
	return uuidPattern.MatchString(s) || (len(s) >= 1 && len(s) <= maxShortUUID)
}

func validXHTTPMode(mode string) bool {
	switch mode {
	case "", "auto", "packet-up", "stream-up", "stream-one":
		return true
	}
	return false
}

func validRealityKey(s string) bool {
	return decodedLength(base64.RawURLEncoding, s) == 32
}

func validShortID(s string) bool {
	_, err := hex.DecodeString(s) // rejects an odd length too
	return err == nil && len(s) <= maxShortID
}

// decodedLength is the number of bytes s decodes to, or -1.
func decodedLength(encoding *base64.Encoding, s string) int {
	// The decoder would skip line breaks.
	if strings.ContainsAny(s, "\r\n") {
		return -1
	}
	data, err := encoding.DecodeString(s)
	if err != nil {
		return -1
	}
	return len(data)
}

// valid2022Password checks the key of a 2022 method; other methods take any
// password. The AES methods also accept several keys joined by ":".
func valid2022Password(method, password string) bool {
	var size int
	keys := []string{password}
	switch method {
	case "2022-blake3-aes-128-gcm":
		size, keys = 16, strings.Split(password, ":")
	case "2022-blake3-aes-256-gcm":
		size, keys = 32, strings.Split(password, ":")
	case "2022-blake3-chacha20-poly1305":
		size = 32
	default:
		return true
	}
	return !slices.ContainsFunc(keys, func(key string) bool {
		return decodedLength(base64.StdEncoding, key) != size
	})
}

// validSingBoxPlugin checks the mode of a plugin in its options.
func validSingBoxPlugin(plugin, options string) bool {
	values := map[string]string{}
	for _, option := range strings.Split(options, ";") {
		key, value, _ := strings.Cut(option, "=")
		values[key] = value
	}
	var key string
	var modes []string
	switch plugin {
	case "obfs-local":
		key, modes = "obfs", []string{"http", "tls"}
	case "v2ray-plugin":
		key, modes = "mode", []string{"websocket", "quic"}
	default:
		return false
	}
	mode, set := values[key]
	return !set || slices.Contains(modes, mode)
}

// privateServer reports whether Xray allows VLESS without TLS to the server.
func privateServer(server string) bool {
	if addr, err := netip.ParseAddr(server); err == nil {
		addr = addr.Unmap()
		return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast()
	}
	domain := strings.ToLower(server)
	if !strings.Contains(domain, ".") {
		return true
	}
	return slices.ContainsFunc(privateSuffixes, func(suffix string) bool {
		return domain == suffix || strings.HasSuffix(domain, "."+suffix)
	})
}
