// Command anysub generates sing-box and Xray configs from subscriptions.
package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/signal"
	"syscall"

	"anysub/app"
	"anysub/clients/internal/wiring"
)

// cli is one run of the command.
type cli struct {
	ctx            context.Context
	stdout, stderr io.Writer
	configDir      string // empty = the default directory
}

// INV CLI-2: exit code 0 on success and 1 on any error.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	c := &cli{ctx: ctx, stdout: os.Stdout, stderr: os.Stderr}
	err := c.run(os.Args[1:])
	stop()
	if err != nil {
		c.printError(err)
		os.Exit(1)
	}
}

func (c *cli) run(args []string) error {
	global := c.newFlags("anysub")
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return c.printUsage()
		}
		return flagError(err)
	}
	args = global.Args()
	if len(args) == 0 {
		return c.printUsage()
	}

	var err error
	switch command, rest := args[0], args[1:]; command {
	case "help":
		return c.printUsage()
	case "source":
		err = c.source(rest)
	case "scenario":
		err = c.scenario(rest)
	case "build":
		err = c.build(rest)
	case "generate":
		err = c.generate(rest)
	case "nodes":
		err = c.nodes(rest)
	case "run":
		err = c.runCommand(rest)
	case "test":
		err = c.test(rest)
	default:
		// The argument is not repeated: a URL given in its place is a secret.
		err = errUnknownCommand
	}
	if errors.Is(err, flag.ErrHelp) {
		return c.printUsage()
	}
	return err
}

var errUnknownCommand = errors.New("unknown command, see anysub help")

// open returns the use cases over the configuration directory.
func (c *cli) open() (*app.App, error) {
	dir, err := wiring.Dir(c.configDir)
	if err != nil {
		return nil, err
	}
	a, _, err := wiring.Open(dir)
	return a, err
}
