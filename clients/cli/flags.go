package main

import (
	"errors"
	"flag"
	"io"
	"strings"
)

// newFlags returns a flag set with the flags of every command.
func (c *cli) newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard) // errors and usage are printed by the CLI
	flags.StringVar(&c.configDir, "config-dir", c.configDir, "configuration directory")
	return flags
}

// parse reads flags that stand before or after positional arguments and returns
// the positional ones.
func parse(flags *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, flagError(err)
		}
		rest := flags.Args()
		if len(rest) == 0 {
			return positional, nil
		}
		// After "--" every argument is positional.
		if used := len(args) - len(rest); used > 0 && args[used-1] == "--" {
			return append(positional, rest...), nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

// parseExactly parses the arguments and requires a number of positional ones.
func parseExactly(flags *flag.FlagSet, args []string, count int) ([]string, error) {
	positional, err := parse(flags, args)
	if err != nil {
		return nil, err
	}
	if len(positional) != count {
		return nil, usageError(flags.Name())
	}
	return positional, nil
}

// subcommand splits off the subcommand of a command. A help flag in its place
// is reported as flag.ErrHelp.
func subcommand(command string, args []string) (string, []string, error) {
	if len(args) == 0 {
		return "", nil, usageError(command)
	}
	switch args[0] {
	case "-h", "-help", "--help":
		return "", nil, flag.ErrHelp
	}
	return args[0], args[1:], nil
}

// usageError does not repeat the arguments: they may hold secrets.
func usageError(command string) error {
	return errors.New("wrong arguments for " + command + ", see anysub help")
}

// flagError keeps the name of an unknown or incomplete flag. Other errors of
// package flag quote the value, which may be a secret.
func flagError(err error) error {
	message := err.Error()
	for _, prefix := range []string{"flag provided but not defined:", "flag needs an argument:"} {
		if strings.HasPrefix(message, prefix) {
			return errors.New(message)
		}
	}
	return errors.New("invalid flag or flag value, see anysub help")
}

// list is a flag that may be repeated.
type list []string

func (l *list) String() string { return strings.Join(*l, ", ") }

// Set implements flag.Value.
func (l *list) Set(value string) error {
	*l = append(*l, value)
	return nil
}
