package proc

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

// secretKeys are the keys of a config whose string values are secrets.
var secretKeys = map[string]bool{
	"uuid": true, "id": true, "password": true, "pass": true, "auth_str": true,
	"public_key": true, "publicKey": true, "private_key": true, "privateKey": true,
	"pre_shared_key": true, "preSharedKey": true, "secretKey": true, "psk": true,
	"short_id": true, "shortId": true, "plugin_opts": true,
}

// minKeyLength is the shortest Base64 form of a Shadowsocks 2022 key.
const minKeyLength = 24

// redactor hides the secrets of one config in the output of a proxy core.
type redactor struct {
	secrets []string // longest first
}

// newRedactor collects the secrets of a config. A config that is not JSON is
// refused: its secrets cannot be found, so its output could not be redacted.
func newRedactor(config []byte) (redactor, error) {
	var value any
	if err := json.Unmarshal(config, &value); err != nil {
		return redactor{}, errors.New("the config is not valid JSON")
	}
	found := map[string]bool{}
	collect(value, false, found)

	secrets := make([]string, 0, len(found))
	for secret := range found {
		secrets = append(secrets, secret)
	}
	slices.SortFunc(secrets, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	return redactor{secrets: secrets}, nil
}

// collect adds the secrets found in value. secret tells that value stands under
// a secret key.
func collect(value any, secret bool, found map[string]bool) {
	switch value := value.(type) {
	case map[string]any:
		for key, item := range value {
			collect(item, secretKeys[key], found)
		}
	case []any:
		for _, item := range value {
			collect(item, secret, found)
		}
	case string:
		if secret {
			addSecret(value, found)
		}
	}
}

// addSecret adds a value, and its parts that can show up on their own: the
// lines of a multiline key and the members of joined keys.
func addSecret(value string, found map[string]bool) {
	if value == "" {
		return
	}
	found[value] = true
	if strings.Contains(value, "\n") {
		for line := range strings.SplitSeq(value, "\n") {
			if line = strings.TrimSpace(line); len(line) >= minKeyLength {
				found[line] = true
			}
		}
	}
	members := strings.Split(value, ":")
	if len(members) > 1 && !slices.ContainsFunc(members, func(m string) bool { return len(m) < minKeyLength }) {
		for _, member := range members {
			found[member] = true
		}
	}
}

// redact replaces every secret with ***.
//
// INV ENG-3: all output of a proxy core passes through here.
func (r redactor) redact(text string) string {
	for _, secret := range r.secrets {
		text = strings.ReplaceAll(text, secret, "***")
	}
	return text
}

// margin is the length of the longest secret: that much of a text cut at an end
// may be a part of a secret, which redact cannot recognize.
func (r redactor) margin() int {
	if len(r.secrets) == 0 {
		return 0
	}
	return len(r.secrets[0])
}
