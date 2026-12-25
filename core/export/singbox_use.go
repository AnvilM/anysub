package export

import (
	"errors"
	"fmt"
	"maps"
)

// tunTag is the tag of the inbound added by use.
const tunTag = "anysub-tun"

// addSingBoxUse appends the TUN inbound and the rule that sends its traffic to
// the outbound. Missing objects and arrays are created. No DNS settings are
// added.
//
// INV COR-13: it is called only for a selected outbound of the result.
func addSingBoxUse(config map[string]any, outbound string) error {
	inbounds, err := arrayField(config, "inbounds")
	if err != nil {
		return fmt.Errorf("base template: %w", err)
	}
	for _, item := range inbounds {
		if inbound, ok := item.(map[string]any); ok && inbound["tag"] == tunTag {
			return fmt.Errorf("base template: an inbound is already tagged %q", tunTag)
		}
	}
	route := map[string]any{}
	if value, ok := config["route"]; ok {
		object, ok := value.(map[string]any)
		if !ok {
			return errors.New("base template: route is not an object")
		}
		route = maps.Clone(object)
	}
	rules, err := arrayField(route, "rules")
	if err != nil {
		return fmt.Errorf("base template: route: %w", err)
	}

	config["inbounds"] = append(inbounds, map[string]any{
		"type":       "tun",
		"tag":        tunTag,
		"address":    []string{"172.19.0.1/30", "fdfe:dcba:9876::1/126"},
		"auto_route": true,
	})
	route["rules"] = append(rules, map[string]any{"inbound": tunTag, "outbound": outbound})
	// Without it the traffic of the core can loop back into the TUN.
	route["auto_detect_interface"] = true
	config["route"] = route
	return nil
}
