// Package execsingbox runs an external sing-box binary.
package execsingbox

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"anysub/app"
	"anysub/core"
	"anysub/engines/internal/proc"
)

// plain makes the output of sing-box plain text.
const plain = "--disable-color"

// Engine is the sing-box binary as an engine.
type Engine struct {
	binary proc.Binary
}

var _ app.Engine = (*Engine)(nil)

// New finds the binary at path, or looks a bare name up in PATH. The core works
// in workDir; empty means the current directory. An error means that the engine
// is unavailable.
func New(path, workDir string) (*Engine, error) {
	found, err := exec.LookPath(path)
	if err != nil {
		return nil, fmt.Errorf("sing-box binary: %w", err)
	}
	// The working directory of the core differs from that of the client.
	if found, err = filepath.Abs(found); err != nil {
		return nil, fmt.Errorf("sing-box binary: %w", err)
	}
	return &Engine{binary: proc.Binary{Path: found, WorkDir: workDir}}, nil
}

// Target implements app.Engine.
func (e *Engine) Target() core.Target { return core.TargetSingBox }

// Version implements app.Engine.
func (e *Engine) Version(ctx context.Context) (string, error) {
	output, err := e.binary.Version(ctx, plain, "version")
	if err != nil {
		return "", fmt.Errorf("sing-box version: %w", err)
	}
	for line := range strings.Lines(output) {
		if rest, ok := strings.CutPrefix(line, "sing-box version "); ok {
			if words := strings.Fields(rest); len(words) > 0 {
				return words[0], nil
			}
		}
	}
	return "", errors.New("sing-box version: unexpected output")
}

// Validate implements app.Engine.
func (e *Engine) Validate(ctx context.Context, config []byte) error {
	return e.binary.Validate(ctx, config, func(path string) []string {
		return []string{plain, "check", "-c", path}
	})
}

// Start implements app.Engine.
func (e *Engine) Start(ctx context.Context, config []byte) (app.Session, error) {
	return e.binary.Start(ctx, config, func(path string) []string {
		return []string{plain, "run", "-c", path}
	})
}
