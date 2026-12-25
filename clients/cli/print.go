package main

import (
	"fmt"
	"io"
	"strings"

	"anysub/core"
)

const usage = `usage: anysub [--config-dir DIR] <command>

  source add NAME URL [--user-agent UA] [--hwid ID] [--header "K: V"]...
  source list
  source remove NAME [--force]
  source update (NAME | --all)
  scenario list
  scenario check NAME
  build add NAME --source S [--source S]... [--scenario N] --output PATH [--no-validate]
  build list
  build remove NAME
  build run NAME [--use TAG] [--dry-run] [--json]
  generate --url URL [--url URL]... [--scenario N] [--output PATH] [--dry-run]
  nodes BUILD
  run BUILD [--no-build]                              # Ctrl+C stops
  test BUILD [--url URL] [--timeout 5s] [--json]      # latency of all outbounds
`

func (c *cli) printUsage() error {
	_, err := io.WriteString(c.stdout, usage)
	return err
}

// printWarnings writes one line per warning.
//
// INV CLI-1: results go to stdout, warnings and errors to stderr.
func (c *cli) printWarnings(warnings []core.Warning) {
	for _, warning := range warnings {
		var where []string
		if warning.Source != "" {
			where = append(where, fmt.Sprintf("source %q", warning.Source))
		}
		if warning.Tag != "" {
			where = append(where, fmt.Sprintf("tag %q", warning.Tag))
		}
		prefix := ""
		if len(where) > 0 {
			prefix = strings.Join(where, ", ") + ": "
		}
		fmt.Fprintf(c.stderr, "warning[%s]: %s%s\n", warning.Code, prefix, warning.Message)
	}
}

// printError writes an error, and each of joined errors on its own line.
func (c *cli) printError(err error) {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, one := range joined.Unwrap() {
			c.printError(one)
		}
		return
	}
	fmt.Fprintf(c.stderr, "error: %s\n", err)
}
