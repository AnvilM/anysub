// Package execxray runs an external Xray binary.
package execxray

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

// Engine is the Xray binary as an engine.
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
		return nil, fmt.Errorf("xray binary: %w", err)
	}
	// The working directory of the core differs from that of the client.
	if found, err = filepath.Abs(found); err != nil {
		return nil, fmt.Errorf("xray binary: %w", err)
	}
	return &Engine{binary: proc.Binary{Path: found, WorkDir: workDir}}, nil
}

// Target implements app.Engine.
func (e *Engine) Target() core.Target { return core.TargetXray }

// Version implements app.Engine.
func (e *Engine) Version(ctx context.Context) (string, error) {
	output, err := e.binary.Version(ctx, "version")
	if err != nil {
		return "", fmt.Errorf("xray version: %w", err)
	}
	first, _, _ := strings.Cut(output, "\n")
	words := strings.Fields(first)
	if len(words) < 2 {
		return "", errors.New("xray version: unexpected output")
	}
	return words[1], nil
}

// Validate implements app.Engine.
func (e *Engine) Validate(ctx context.Context, config []byte) error {
	return e.binary.Validate(ctx, config, func(path string) []string {
		return []string{"run", "-test", "-c", path}
	})
}

// Start implements app.Engine.
func (e *Engine) Start(ctx context.Context, config []byte) (app.Session, error) {
	return e.binary.Start(ctx, config, func(path string) []string {
		return []string{"run", "-c", path}
	})
}
