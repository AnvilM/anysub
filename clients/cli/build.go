package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"anysub/app"
	"anysub/core"
)

func (c *cli) build(args []string) error {
	name, args, err := subcommand("build", args)
	if err != nil {
		return err
	}
	switch name {
	case "add":
		return c.buildAdd(args)
	case "list":
		return c.buildList(args)
	case "remove":
		return c.buildRemove(args)
	case "run":
		return c.buildRun(args)
	default:
		return errUnknownCommand
	}
}

func (c *cli) buildAdd(args []string) error {
	var build app.BuildSpec
	var sources list
	flags := c.newFlags("build add")
	flags.Var(&sources, "source", "source of the build, repeatable")
	flags.StringVar(&build.Scenario, "scenario", "", "scenario, the default one if absent")
	flags.StringVar(&build.Output, "output", "", "result file")
	noValidate := flags.Bool("no-validate", false, "write the result without validation")
	positional, err := parseExactly(flags, args, 1)
	if err != nil {
		return err
	}
	build.Sources = sources
	build.Validate = !*noValidate
	if build.Output, err = absolute(build.Output); err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	return a.AddBuild(positional[0], build)
}

// absolute resolves a path of the command line against the current directory.
// An empty path stays empty.
func absolute(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	return filepath.Abs(path)
}

func (c *cli) buildList(args []string) error {
	if _, err := parseExactly(c.newFlags("build list"), args, 0); err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	builds, err := a.ListBuilds()
	if err != nil || len(builds) == 0 {
		return err
	}
	table := tabwriter.NewWriter(c.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "NAME\tSOURCES\tSCENARIO\tVALIDATE\tOUTPUT")
	for _, build := range builds {
		scenario := build.Scenario
		if scenario == "" {
			scenario = "-"
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%t\t%s\n",
			build.Name, strings.Join(build.Sources, ", "), scenario, build.Validate, build.Output)
	}
	return table.Flush()
}

func (c *cli) buildRemove(args []string) error {
	positional, err := parseExactly(c.newFlags("build remove"), args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	return a.RemoveBuild(positional[0])
}

func (c *cli) buildRun(args []string) error {
	flags := c.newFlags("build run")
	use := flags.String("use", "", "tag of the outbound to select")
	dryRun := flags.Bool("dry-run", false, "print the result, write nothing")
	asJSON := flags.Bool("json", false, "print the outcome as JSON")
	positional, err := parseExactly(flags, args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	outcome, err := a.RunBuild(c.ctx, positional[0], *use, *dryRun)
	c.printWarnings(outcome.Warnings)
	switch {
	case err != nil:
		return err
	case *asJSON:
		return c.printOutcome(outcome, *dryRun)
	case *dryRun:
		_, err = c.stdout.Write(outcome.Output)
		return err
	}
	return nil
}

type jsonOutcome struct {
	Output   string        `json:"output"` // written file; empty = none
	Nodes    []jsonNode    `json:"nodes"`
	Warnings []jsonWarning `json:"warnings"`
	Config   *string       `json:"config,omitempty"` // dry run only
}

type jsonNode struct {
	Tag          string        `json:"tag"`
	Type         core.Protocol `json:"type"`
	Server       string        `json:"server,omitempty"`
	Port         uint16        `json:"port,omitempty"`
	Source       string        `json:"source,omitempty"`
	Members      []string      `json:"members,omitempty"`
	Selected     bool          `json:"selected"`
	OriginServer string        `json:"originServer,omitempty"`
	Name         string        `json:"name,omitempty"`
	Occurrence   int           `json:"occurrence,omitempty"`
	Security     string        `json:"security,omitempty"`
	Transport    string        `json:"transport,omitempty"`
}

type jsonWarning struct {
	Code    core.WarningCode `json:"code"`
	Message string           `json:"message"`
	Source  string           `json:"source,omitempty"`
	Tag     string           `json:"tag,omitempty"`
}

func (c *cli) printOutcome(outcome app.Outcome, dryRun bool) error {
	printed := jsonOutcome{
		Output:   outcome.Path,
		Nodes:    make([]jsonNode, 0, len(outcome.Nodes)),
		Warnings: make([]jsonWarning, 0, len(outcome.Warnings)),
	}
	for _, node := range outcome.Nodes {
		printed.Nodes = append(printed.Nodes, jsonNode(node))
	}
	for _, warning := range outcome.Warnings {
		printed.Warnings = append(printed.Warnings, jsonWarning(warning))
	}
	if dryRun {
		config := string(outcome.Output)
		printed.Config = &config
	}
	encoder := json.NewEncoder(c.stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(printed)
}
