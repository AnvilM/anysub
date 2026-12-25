package proc

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"anysub/app"
)

const (
	stopGrace  = 5 * time.Second // before a process asked to exit is killed
	logBuffer  = 256             // lines
	errorLines = 20              // last lines kept for the error of a session
)

// session is a running proxy core.
type session struct {
	cmd   *exec.Cmd
	child *child
	logs  chan string
	done  chan error
	last  []string // written only by the output of cmd

	stop     sync.Once
	stopping chan struct{} // closed when Stop ends a running process
	ended    chan struct{} // closed when everything of the session is over
}

var _ app.Session = (*session)(nil)

// Start runs the core on a temporary copy of config. ctx does not limit the life
// of the session.
func (b Binary) Start(ctx context.Context, config []byte, args Args) (app.Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	redactor, err := newRedactor(config)
	if err != nil {
		return nil, err
	}
	path, cleanup, err := writeTempConfig(config)
	if err != nil {
		return nil, err
	}
	s := &session{
		logs:     make(chan string, logBuffer),
		done:     make(chan error, 1),
		stopping: make(chan struct{}),
		ended:    make(chan struct{}),
	}
	output := &lineSplitter{redactor: redactor, emit: s.emit}
	s.cmd = exec.Command(b.Path, args(path)...)
	s.cmd.Dir = b.WorkDir
	s.cmd.Stdout, s.cmd.Stderr = output, output
	s.cmd.WaitDelay = waitDelay
	if s.child, err = launch(s.cmd); err != nil {
		cleanup()
		return nil, err
	}
	go s.finish(output, cleanup)
	return s, nil
}

// emit records a line. It never blocks: a line nobody has room for is dropped.
func (s *session) emit(line string) {
	s.last = append(s.last, line)
	if len(s.last) > errorLines {
		s.last = s.last[1:]
	}
	select {
	case s.logs <- line:
	default:
	}
}

// finish releases the session once its process is over.
func (s *session) finish(output *lineSplitter, cleanup func()) {
	<-s.child.done
	output.flush()
	close(s.logs)
	cleanup()

	var result error
	select {
	case <-s.stopping:
	default:
		if err := s.child.err; err != nil {
			result = err
			if len(s.last) > 0 {
				result = fmt.Errorf("%w\n%s", err, strings.Join(s.last, "\n"))
			}
		}
	}
	s.done <- result
	close(s.done)
	close(s.ended)
}

// Stop implements app.Session. It returns after the process is reaped.
func (s *session) Stop(ctx context.Context) error {
	s.stop.Do(func() {
		if s.child.exited() {
			return
		}
		close(s.stopping)
		if err := interrupt(s.cmd.Process); err != nil {
			// The kill below covers a failure here.
			kill(s.cmd.Process)
		}
	})

	timer := time.NewTimer(stopGrace)
	defer timer.Stop()
	select {
	case <-s.ended:
		return nil
	case <-timer.C:
	case <-ctx.Done():
	}
	if !s.child.exited() {
		if err := kill(s.cmd.Process); err != nil && !s.child.exited() {
			return fmt.Errorf("kill the proxy core: %w", err)
		}
	}
	<-s.ended
	return nil
}

// Done implements app.Session.
func (s *session) Done() <-chan error { return s.done }

// Logs implements app.Session.
func (s *session) Logs() <-chan string { return s.logs }
