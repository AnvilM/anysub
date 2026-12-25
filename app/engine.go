package app

import (
	"context"

	"anysub/core"
)

// Engine validates and runs configs with one proxy core.
type Engine interface {
	Target() core.Target // sing-box | xray
	Version(ctx context.Context) (string, error)
	Validate(ctx context.Context, config []byte) error
	Start(ctx context.Context, config []byte) (Session, error)
}

// Session is a running proxy core.
type Session interface {
	Stop(ctx context.Context) error
	Done() <-chan error // the process ended by itself or with an error
	Logs() <-chan string
}
