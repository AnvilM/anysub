package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"anysub/app"
)

// stopTimeout bounds the stop of a proxy core.
const stopTimeout = 10 * time.Second

func (c *cli) runCommand(args []string) error {
	flags := c.newFlags("run")
	noBuild := flags.Bool("no-build", false, "start the existing result file")
	positional, err := parseExactly(flags, args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	session, outcome, err := a.StartBuild(c.ctx, positional[0], *noBuild)
	c.printWarnings(outcome.Warnings)
	if err != nil {
		return err
	}
	return c.follow(session)
}

// follow copies the logs of a session to stderr until the command is
// interrupted or the proxy core exits. The session is stopped on return.
func (c *cli) follow(session app.Session) (err error) {
	stop := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		return session.Stop(ctx)
	}
	defer func() {
		// Stop may be called again; after a successful stop it does nothing.
		err = errors.Join(err, stop())
	}()

	logs := session.Logs()
	// drain copies the lines left in a closed channel.
	drain := func() {
		if logs == nil {
			return
		}
		for line := range logs {
			fmt.Fprintln(c.stderr, line)
		}
	}
	for {
		select {
		case line, open := <-logs:
			if !open {
				logs = nil
				continue
			}
			fmt.Fprintln(c.stderr, line)
		case <-c.ctx.Done():
			if err := stop(); err != nil {
				return err
			}
			drain()
			return nil
		case exit := <-session.Done():
			drain()
			switch {
			case c.ctx.Err() != nil:
				return nil
			case exit != nil:
				return fmt.Errorf("the proxy core exited: %w", exit)
			}
			return errors.New("the proxy core exited")
		}
	}
}
