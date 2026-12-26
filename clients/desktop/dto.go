package main

import (
	"time"

	"anysub/core"
)

// Warning is a warning of a use case.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Source  string `json:"source"`
	Tag     string `json:"tag"`
}

func warningsOf(warnings []core.Warning) []Warning {
	result := []Warning{}
	for _, w := range warnings {
		result = append(result, Warning{Code: string(w.Code), Message: w.Message, Source: w.Source, Tag: w.Tag})
	}
	return result
}

// list keeps an empty slice from becoming null in JSON.
func list[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func timeText(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
