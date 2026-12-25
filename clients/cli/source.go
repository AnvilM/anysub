package main

import (
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"anysub/app"
)

func (c *cli) source(args []string) error {
	name, args, err := subcommand("source", args)
	if err != nil {
		return err
	}
	switch name {
	case "add":
		return c.sourceAdd(args)
	case "list":
		return c.sourceList(args)
	case "remove":
		return c.sourceRemove(args)
	case "update":
		return c.sourceUpdate(args)
	default:
		return errUnknownCommand
	}
}

func (c *cli) sourceAdd(args []string) error {
	var source app.Source
	var headers list
	flags := c.newFlags("source add")
	flags.StringVar(&source.UserAgent, "user-agent", "", "User-Agent of the downloads")
	flags.StringVar(&source.HWID, "hwid", "", "value of the X-HWID header")
	flags.Var(&headers, "header", "extra header \"K: V\", repeatable")
	positional, err := parseExactly(flags, args, 2)
	if err != nil {
		return err
	}
	source.URL = positional[1]
	if source.Headers, err = parseHeaders(headers); err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	warnings, err := a.AddSource(c.ctx, positional[0], source)
	c.printWarnings(warnings)
	return err
}

// parseHeaders splits each header at the first colon. An error does not repeat
// the header: its value is a secret.
func parseHeaders(headers []string) (map[string]string, error) {
	if len(headers) == 0 {
		return nil, nil
	}
	parsed := make(map[string]string, len(headers))
	for _, header := range headers {
		name, value, found := strings.Cut(header, ":")
		name = strings.TrimSpace(name)
		if !found || name == "" {
			return nil, errors.New("--header takes the form \"K: V\"")
		}
		parsed[name] = strings.TrimSpace(value)
	}
	return parsed, nil
}

func (c *cli) sourceList(args []string) error {
	if _, err := parseExactly(c.newFlags("source list"), args, 0); err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	sources, err := a.ListSources()
	if err != nil || len(sources) == 0 {
		return err
	}
	table := tabwriter.NewWriter(c.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "NAME\tUPDATED\tBUILDS")
	for _, source := range sources {
		updated := "-"
		if !source.Updated.IsZero() {
			updated = source.Updated.Format(time.RFC3339)
		}
		builds := "-"
		if len(source.Builds) > 0 {
			builds = strings.Join(source.Builds, ", ")
		}
		fmt.Fprintf(table, "%s\t%s\t%s\n", source.Name, updated, builds)
	}
	return table.Flush()
}

func (c *cli) sourceRemove(args []string) error {
	flags := c.newFlags("source remove")
	force := flags.Bool("force", false, "remove a source that builds use")
	positional, err := parseExactly(flags, args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	return a.RemoveSource(positional[0], *force)
}

func (c *cli) sourceUpdate(args []string) error {
	flags := c.newFlags("source update")
	all := flags.Bool("all", false, "update every source")
	names, err := parse(flags, args)
	if err != nil {
		return err
	}
	// Either one name or --all.
	if *all != (len(names) == 0) || len(names) > 1 {
		return usageError(flags.Name())
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	warnings, err := a.UpdateSources(c.ctx, names...)
	c.printWarnings(warnings)
	return err
}
