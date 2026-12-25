// Command anysub generates sing-box and Xray configs from subscriptions.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"anysub/adapters/dns"
	"anysub/adapters/httpfetch"
	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/engines/execsingbox"
	"anysub/engines/execxray"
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

// open wires the use cases to the adapters and to the engines that are
// available.
func (c *cli) open() (*app.App, error) {
	dir := c.configDir
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return nil, fmt.Errorf("no configuration directory, set --config-dir: %w", err)
		}
		dir = filepath.Join(base, "anysub")
	}
	store := storeyaml.New(dir)
	settings, err := store.Settings()
	if err != nil {
		return nil, err
	}
	return &app.App{
		Store:    store,
		Fetcher:  httpfetch.New(settings.HTTP),
		Resolver: dns.New(settings.DNS),
		Engines:  engines(settings.Engines, dir),
	}, nil
}

// engines returns the engines whose binary exists. They work in the
// configuration directory, or in the current one if that does not exist.
func engines(settings app.EngineSettings, configDir string) []app.Engine {
	workDir := ""
	if info, err := os.Stat(configDir); err == nil && info.IsDir() {
		workDir = configDir
	}
	var found []app.Engine
	// A binary that cannot be found only makes its engine unavailable.
	if engine, err := execsingbox.New(settings.SingBox, workDir); err == nil {
		found = append(found, engine)
	}
	if engine, err := execxray.New(settings.Xray, workDir); err == nil {
		found = append(found, engine)
	}
	return found
}
