package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"anysub/app"
	"anysub/core"
)

func (c *cli) test(args []string) error {
	flags := c.newFlags("test")
	url := flags.String("url", "", "URL to request, a generate_204 one if absent")
	timeout := flags.Duration("timeout", 5*time.Second, "time limit of one request")
	asJSON := flags.Bool("json", false, "print the results as JSON")
	positional, err := parseExactly(flags, args, 1)
	if err != nil {
		return err
	}
	if *timeout <= 0 {
		return usageError(flags.Name())
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	results, warnings, err := a.Test(c.ctx, positional[0], app.TestOptions{URL: *url, Timeout: *timeout})
	c.printWarnings(warnings)
	switch {
	case err != nil:
		return err
	case *asJSON:
		return c.printResultsJSON(results, warnings)
	}
	return c.printResults(results)
}

func (c *cli) printResults(results []app.TestResult) error {
	table := tabwriter.NewWriter(c.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "TAG\tLATENCY\tERROR")
	for _, result := range results {
		latency, reason := "-", ""
		if result.Err == nil {
			latency = strconv.FormatInt(result.Latency.Milliseconds(), 10)
		} else {
			reason, _, _ = strings.Cut(result.Err.Error(), "\n")
		}
		fmt.Fprintf(table, "%s\t%s\t%s\n", cell.Replace(result.Tag), latency, cell.Replace(reason))
	}
	return table.Flush()
}

type jsonResult struct {
	Tag       string `json:"tag"`
	LatencyMs *int64 `json:"latencyMs,omitempty"`
	Error     string `json:"error,omitempty"`
}

func (c *cli) printResultsJSON(results []app.TestResult, warnings []core.Warning) error {
	printed := struct {
		Results  []jsonResult  `json:"results"`
		Warnings []jsonWarning `json:"warnings"`
	}{
		Results:  make([]jsonResult, 0, len(results)),
		Warnings: make([]jsonWarning, 0, len(warnings)),
	}
	for _, result := range results {
		item := jsonResult{Tag: result.Tag}
		if result.Err != nil {
			item.Error = result.Err.Error()
		} else {
			milliseconds := result.Latency.Milliseconds()
			item.LatencyMs = &milliseconds
		}
		printed.Results = append(printed.Results, item)
	}
	for _, warning := range warnings {
		printed.Warnings = append(printed.Warnings, jsonWarning(warning))
	}
	encoder := json.NewEncoder(c.stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(printed)
}
