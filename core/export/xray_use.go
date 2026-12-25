package export

import "fmt"

// addXrayUse appends the TUN inbound and the rule that sends its traffic to the
// outbound, or to the balancer for a group. Missing objects and arrays are
// created. No DNS settings are added.
//
// INV COR-13: it is called only for a selected outbound of the result.
func addXrayUse(config map[string]any, tag string, group bool) error {
	inbounds, err := arrayField(config, "inbounds")
	if err != nil {
		return fmt.Errorf("base template: %w", err)
	}
	for _, item := range inbounds {
		if inbound, ok := item.(map[string]any); ok && inbound["tag"] == tunTag {
			return fmt.Errorf("base template: an inbound is already tagged %q", tunTag)
		}
	}
	routing, err := routingObject(config)
	if err != nil {
		return err
	}
	rules, err := arrayField(routing, "rules")
	if err != nil {
		return fmt.Errorf("base template: routing: %w", err)
	}

	config["inbounds"] = append(inbounds, map[string]any{
		"protocol": "tun",
		"tag":      tunTag,
		"settings": map[string]any{
			"gateway":                []string{"172.19.0.1/30", "fdfe:dcba:9876::1/126"},
			"autoSystemRoutingTable": []string{"0.0.0.0/0", "::/0"},
			"autoOutboundsInterface": "auto",
		},
	})
	target := "outboundTag"
	if group {
		target = "balancerTag"
	}
	routing["rules"] = append(rules, map[string]any{
		"type":       "field",
		"inboundTag": []string{tunTag},
		target:       tag,
	})
	config["routing"] = routing
	return nil
}
