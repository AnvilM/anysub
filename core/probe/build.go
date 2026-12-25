package probe

import (
	"fmt"

	"anysub/core/internal/jsonobj"
	"anysub/core/model"
)

// Inbound is the local port through which one tag is tested.
type Inbound struct {
	Tag  string // tag to test
	Port uint16
}

const listen = "127.0.0.1"

// Build derives the probe config from a finished config: one local inbound and
// one rule per tag, in the order of inbounds. A sing-box inbound is a mixed
// proxy, an Xray inbound an HTTP proxy.
//
// INV COR-8: the probe config is the finished config with its inbounds and
// rules replaced; the outbounds are kept.
func Build(target model.Target, config []byte, inbounds []Inbound) ([]byte, error) {
	g, err := load(target, config)
	if err != nil {
		return nil, err
	}
	g.nameOutbounds()

	listeners := make([]any, 0, len(inbounds))
	rules := make([]any, 0, len(inbounds))
	for i, inbound := range inbounds {
		at, ok := g.index[inbound.Tag]
		if !ok || g.entries[at].kind == endpoint {
			return nil, fmt.Errorf("no outbound %q to test", inbound.Tag)
		}
		name := fmt.Sprintf("probe-%d", i)
		if target == model.TargetSingBox {
			listeners = append(listeners, map[string]any{
				"type": "mixed", "tag": name, "listen": listen, "listen_port": inbound.Port,
			})
			rules = append(rules, map[string]any{"inbound": name, "outbound": inbound.Tag})
			continue
		}
		listeners = append(listeners, map[string]any{
			"tag": name, "listen": listen, "port": inbound.Port,
			"protocol": "http", "settings": map[string]any{},
		})
		key := "outboundTag"
		if g.entries[at].kind == balancer {
			key = "balancerTag"
		}
		rules = append(rules, map[string]any{"type": "field", "inboundTag": []any{name}, key: inbound.Tag})
	}
	g.config["inbounds"] = listeners

	if target == model.TargetSingBox {
		err = replaceSingBox(g.config, rules)
	} else {
		err = replaceXray(g.config, rules)
	}
	if err != nil {
		return nil, err
	}
	return jsonobj.Encode(g.config)
}

// replaceSingBox sets the rules and removes what may occupy ports or download
// data.
func replaceSingBox(config map[string]any, rules []any) error {
	for _, key := range []string{"experimental", "services", "ntp", "http_clients"} {
		delete(config, key)
	}
	dns, err := objectField(config, "dns")
	if err != nil {
		return err
	}
	delete(dns, "rules")

	route, err := objectField(config, "route")
	if err != nil {
		return err
	}
	if route == nil {
		route = map[string]any{}
		config["route"] = route
	}
	if _, err := arrayField(route, "rules"); err != nil {
		return fmt.Errorf("route: %w", err)
	}
	delete(route, "default_http_client")
	delete(route, "rule_set")
	route["rules"] = rules
	return nil
}

// replaceXray sets the rules and removes what may occupy ports.
func replaceXray(config map[string]any, rules []any) error {
	for _, key := range []string{"api", "stats", "metrics"} {
		delete(config, key)
	}
	routing, err := objectField(config, "routing")
	if err != nil {
		return err
	}
	if routing == nil {
		routing = map[string]any{}
		config["routing"] = routing
	}
	if _, err := arrayField(routing, "rules"); err != nil {
		return fmt.Errorf("routing: %w", err)
	}
	routing["rules"] = rules
	return nil
}
