package export

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"anysub/core/model"
)

// Templates holds the decoded templates of one build. Numbers are json.Number.
type Templates struct {
	base     map[string]any
	outbound map[string]any
	group    map[string]any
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
	} {
		object, err := decodeObject(item.data)
		if err != nil {
			return nil, fmt.Errorf("%s template: %w", item.name, err)
		}
		*item.into = object
	}
	return &decoded, nil
}

func decodeObject(data []byte) (map[string]any, error) {
	if len(data) == 0 {
		return map[string]any{}, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("data after the JSON object")
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("not a JSON object")
	}
	return object, nil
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

// GroupTag returns the tag of the group template, or "" if it has none.
func (t *Templates) GroupTag() (string, error) {
	value, ok := t.group["tag"]
	if !ok {
		return "", nil
	}
	tag, ok := value.(string)
	if !ok {
		return "", errors.New("urltest template: tag is not a string")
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
