// Package proc runs a proxy core binary: one-shot commands and sessions.
package proc

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	versionTimeout  = 10 * time.Second
	validateTimeout = 30 * time.Second
	// waitDelay bounds the wait for output after a process has ended or has
	// been killed, as a child of it may hold the pipe.
	waitDelay = 2 * time.Second
)

// Binary is a proxy core executable and the directory it works in.
type Binary struct {
	Path    string // absolute
	WorkDir string // empty = the current directory
}

// Args returns the arguments of a command that reads the config file at path.
type Args func(path string) []string

// Version runs a command and returns its output.
func (b Binary) Version(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()

	output := &tail{}
	err := b.oneShot(ctx, output, args)
	text := output.text(redactor{}, "")
	if err != nil {
		return "", outputError(err, text)
	}
	return text, nil
}

// Validate runs the check command of the core on a temporary copy of config.
// The error holds the redacted output of the core.
func (b Binary) Validate(ctx context.Context, config []byte, args Args) error {
	redactor, err := newRedactor(config)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, validateTimeout)
	defer cancel()

	path, cleanup, err := writeTempConfig(config)
	if err != nil {
		return err
	}
	defer cleanup()

	output := &tail{}
	if err := b.oneShot(ctx, output, args(path)); err != nil {
		return outputError(err, output.text(redactor, path))
	}
	return nil
}

// oneShot runs a command to its end with its output going to output.
func (b Binary) oneShot(ctx context.Context, output *tail, args []string) error {
	cmd := exec.CommandContext(ctx, b.Path, args...)
	cmd.Dir = b.WorkDir
	cmd.Stdout, cmd.Stderr = output, output
	cmd.WaitDelay = waitDelay
	cmd.Cancel = func() error { return kill(cmd.Process) }

	child, err := launch(cmd)
	if err != nil {
		return err
	}
	<-child.done
	if canceled := ctx.Err(); canceled != nil {
		return canceled
	}
	return child.err
}

// outputError joins the exit error of a command with its output. The first line
// of the message is the last line of the output, where the cores put the reason.
func outputError(err error, output string) error {
	if output == "" {
		return err
	}
	earlier, last := "", output
	if end := strings.LastIndexByte(output, '\n'); end >= 0 {
		earlier, last = output[:end+1], output[end+1:]
	}
	message := strings.TrimRight(earlier, "\r\n")
	if message != "" {
		message = "\n" + message
	}
	return fmt.Errorf("%s (%w)%s", last, err, message)
}

// child is a started process.
type child struct {
	done chan struct{} // closed when the process is reaped
	err  error         // of the process; set before done is closed
}

// exited reports whether the process is reaped.
func (c *child) exited() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// launch starts cmd bound to the client and reaps it.
//
// INV ENG-2: a child process does not outlive the client.
func launch(cmd *exec.Cmd) (*child, error) {
	c := &child{done: make(chan struct{})}
	started := make(chan error, 1)
	go func() {
		// On Linux the death signal is bound to the thread that creates the
		// process, so this thread lasts as long as the process.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		release, err := startBound(cmd)
		started <- err
		if err != nil {
			return
		}
		defer close(c.done)
		defer release()
		c.err = cmd.Wait()
		// The process succeeded, only its output was not closed in time.
		if errors.Is(c.err, exec.ErrWaitDelay) {
			c.err = nil
		}
	}()
	if err := <-started; err != nil {
		return nil, fmt.Errorf("start the proxy core: %w", err)
	}
	return c, nil
}
