package export

import (
	"fmt"

	"anysub/core/internal/jsonobj"
	"anysub/core/model"
)

// Templates holds the decoded templates of one build. Numbers are json.Number.
type Templates struct {
	base        map[string]any
	outbound    map[string]any
	group       map[string]any // sing-box urltest
	balancer    map[string]any // Xray
	observatory map[string]any // Xray
}

// DecodeTemplates decodes the templates. An empty one is {}.
func DecodeTemplates(t model.Templates) (*Templates, error) {
	var decoded Templates
	for _, item := range []struct {
		name string
		data []byte
		into *map[string]any
	}{
		{"base", t.Base, &decoded.base},
		{"outbound", t.Outbound, &decoded.outbound},
		{"urltest", t.URLTest, &decoded.group},
		{"balancer", t.Balancer, &decoded.balancer},
		{"observatory", t.Observatory, &decoded.observatory},
	} {
		object, err := jsonobj.Decode(item.data)
		if err != nil {
			return nil, fmt.Errorf("%s template: %w", item.name, err)
		}
		*item.into = object
	}
	return &decoded, nil
}

// BaseTags returns the tags of the outbounds of the base template.
func (t *Templates) BaseTags() ([]string, error) {
	outbounds, err := arrayField(t.base, "outbounds")
	if err != nil {
		return nil, fmt.Errorf("base template: %w", err)
	}
	var tags []string
	for _, item := range outbounds {
		if outbound, ok := item.(map[string]any); ok {
			if tag, ok := outbound["tag"].(string); ok {
				tags = append(tags, tag)
			}
		}
	}
	return tags, nil
}

// GroupTag returns the tag of the group template of the target, or "" if it has
// none. The group template is the balancer template for Xray and the urltest
// template for sing-box.
func (t *Templates) GroupTag(target model.Target) (string, error) {
	name, template := "urltest", t.group
	if target == model.TargetXray {
		name, template = "balancer", t.balancer
	}
	value, ok := template["tag"]
	if !ok {
		return "", nil
	}
	tag, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s template: tag is not a string", name)
	}
	return tag, nil
}

// arrayField returns the array under key; an absent one is empty.
func arrayField(object map[string]any, key string) ([]any, error) {
	value, ok := object[key]
	if !ok {
		return nil, nil
	}
	array, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s is not an array", key)
	}
	return array, nil
}
