package service

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"anysub/app"
	"anysub/clients/desktop/platform"
	"anysub/clients/internal/wiring"
	"anysub/core"
)

// Values of SessionState.Status.
const (
	StatusStopped  = "stopped"
	StatusStarting = "starting"
	StatusRunning  = "running"
	StatusStopping = "stopping"
	StatusFailed   = "failed"
)

const (
	logLines    = 2000
	batchPause  = 100 * time.Millisecond
	stopTimeout = 10 * time.Second
)

var errClosing = errors.New("the application is closing")

// run is one running proxy core.
type run struct {
	session   app.Session
	binary    string // for the hint about TUN
	tun       bool
	requested atomic.Bool   // the exit was asked for
	done      chan struct{} // closed when the logs are drained and the exit is seen
}

// Session runs at most one proxy core and at most one latency test.
type Session struct {
	base *base

	op sync.Mutex // serializes start, stop and selection

	mu          sync.Mutex // guards all below
	state       SessionState
	dirty       bool // state is not published yet
	current     *run
	logs        []string
	pending     []string // lines not published yet
	listeners   []func(SessionState)
	cancelStart context.CancelFunc
	cancelTest  context.CancelFunc
	testDone    chan struct{}
	closed      bool

	wake chan struct{}
}

func newSession(b *base) *Session {
	s := &Session{
		base:  b,
		state: SessionState{Status: StatusStopped, Nodes: []Node{}, Warnings: []Warning{}},
		wake:  make(chan struct{}, 1),
	}
	go s.publish()
	return s
}

// OnSessionState calls f after every change of the state. It is a method of
// Services, so that it is not bound to the frontend.
func (s *Services) OnSessionState(f func(SessionState)) {
	s.Session.mu.Lock()
	defer s.Session.mu.Unlock()
	s.Session.listeners = append(s.Session.listeners, f)
}

// publish sends the state and the new log lines, at most once per batch pause.
// Nothing else emits them, so no lock is held while the window is busy.
func (s *Session) publish() {
	for range s.wake {
		s.mu.Lock()
		state, dirty, lines, listeners, closed := s.state, s.dirty, s.pending, s.listeners, s.closed
		s.dirty, s.pending = false, nil
		s.mu.Unlock()
		if closed {
			return
		}
		if len(lines) > 0 {
			emit(EventSessionLog, lines)
		}
		if dirty {
			emit(EventSessionState, state)
			for _, listener := range listeners {
				listener(state)
			}
		}
		time.Sleep(batchPause)
	}
}

func (s *Session) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// change edits the state and schedules its publication.
func (s *Session) change(edit func(*SessionState)) {
	s.mu.Lock()
	edit(&s.state)
	s.dirty = true
	s.mu.Unlock()
	s.signal()
}

func (s *Session) appendLog(line string) {
	s.mu.Lock()
	s.logs = append(s.logs, line)
	if extra := len(s.logs) - logLines; extra > 0 {
		s.logs = s.logs[extra:]
	}
	s.pending = append(s.pending, line)
	if extra := len(s.pending) - logLines; extra > 0 {
		s.pending = s.pending[extra:]
	}
	s.mu.Unlock()
	s.signal()
}

// State returns the current state.
func (s *Session) State() SessionState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Logs returns the kept lines of output.
func (s *Session) Logs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return notNil(slices.Clone(s.logs))
}

// ClearLogs drops the kept lines.
func (s *Session) ClearLogs() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs, s.pending = nil, nil
}

// Start builds and runs a build. A running session is stopped first.
func (s *Session) Start(ctx context.Context, build string) (Result, error) {
	s.op.Lock()
	defer s.op.Unlock()
	warnings, err := s.start(ctx, build, false, nil)
	return toResult(warnings, err), nil
}

// Stop ends the running session.
func (s *Session) Stop(ctx context.Context) error {
	s.op.Lock()
	defer s.op.Unlock()
	return s.stop(ctx)
}

// Select saves the selected outbound and restarts the build if it runs.
func (s *Session) Select(ctx context.Context, build, tag string) (Result, error) {
	s.op.Lock()
	defer s.op.Unlock()
	var outcome app.Outcome
	err := s.base.mutate(changedBuilds, func(a *app.App) (err error) {
		outcome, err = a.RunBuild(ctx, build, tag, false)
		return err
	})
	if err != nil || !s.running(build) {
		return toResult(outcome.Warnings, err), nil
	}
	// The written file is what the restarted core runs.
	_, err = s.start(ctx, build, true, &outcome)
	return toResult(outcome.Warnings, err), nil
}

// ClearSelection removes the saved selection and restarts the build if it runs.
func (s *Session) ClearSelection(ctx context.Context, build string) (Result, error) {
	s.op.Lock()
	defer s.op.Unlock()
	err := s.base.mutate(changedBuilds, func(a *app.App) error {
		return a.ClearSelection(build)
	})
	if err != nil || !s.running(build) {
		return toResult(nil, err), nil
	}
	warnings, err := s.start(ctx, build, false, nil)
	return toResult(warnings, err), nil
}

func (s *Session) running(build string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current != nil && s.state.Build == build
}

// start replaces the running session by one of the build. With noBuild the
// written result is started, and built describes it. op is held.
//
// INV DSK-2: the running session is stopped before another one starts.
func (s *Session) start(ctx context.Context, build string, noBuild bool, built *app.Outcome) ([]core.Warning, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, errClosing
	}
	s.cancelStart = cancel
	s.mu.Unlock()

	// A missing right is found before the running session is stopped.
	if !platform.Elevated() {
		needs, err := s.needsTUN(ctx, build, built)
		if err == nil && needs {
			err = errors.New("TUN needs administrator rights")
			s.change(func(state *SessionState) {
				state.NeedsElevation = true
				if s.current == nil {
					state.Status, state.Build, state.Error = StatusFailed, build, err.Error()
				}
			})
			return nil, err
		}
	}

	if err := s.stop(context.Background()); err != nil {
		return nil, err
	}
	s.change(func(state *SessionState) {
		*state = SessionState{Status: StatusStarting, Build: build, Nodes: []Node{}, Warnings: []Warning{}}
	})

	current, state, warnings, err := s.launch(ctx, build, noBuild, built)
	if err != nil {
		s.change(func(state *SessionState) {
			state.Status, state.Error, state.Warnings = StatusFailed, err.Error(), toWarnings(warnings)
		})
		return warnings, err
	}
	s.mu.Lock()
	s.current = current
	s.mu.Unlock()
	s.change(func(into *SessionState) { *into = state })
	go s.follow(current)
	return warnings, nil
}

// needsTUN reports whether the config about to run has a TUN inbound.
func (s *Session) needsTUN(ctx context.Context, build string, built *app.Outcome) (bool, error) {
	if built != nil {
		return app.HasTUN(built.Output), nil
	}
	a, err := s.base.open()
	if err != nil {
		return false, err
	}
	outcome, err := a.RunBuild(ctx, build, "", true)
	return app.HasTUN(outcome.Output), err
}

// launch starts the proxy core and describes the new session.
func (s *Session) launch(ctx context.Context, build string, noBuild bool, built *app.Outcome) (*run, SessionState, []core.Warning, error) {
	// Building writes the result file.
	s.base.mutex.Lock()
	defer s.base.mutex.Unlock()

	var state SessionState
	a, store, err := wiring.Open(s.base.dir)
	if err != nil {
		return nil, state, nil, err
	}
	builds, err := a.ListBuilds()
	if err != nil {
		return nil, state, nil, err
	}
	var target core.Target
	for _, item := range builds {
		if item.Name == build {
			if target, err = targetOf(a, item.Scenario); err != nil {
				return nil, state, nil, err
			}
		}
	}
	settings, err := store.Settings()
	if err != nil {
		return nil, state, nil, err
	}

	session, outcome, err := a.StartBuild(ctx, build, noBuild)
	if built != nil {
		outcome.Nodes, outcome.Warnings = built.Nodes, built.Warnings
	}
	if err != nil {
		return nil, state, outcome.Warnings, err
	}

	current := &run{session: session, tun: app.HasTUN(outcome.Output), done: make(chan struct{})}
	state = SessionState{
		Status: StatusRunning, Build: build, TUN: current.tun,
		Engine: string(target), StartedAt: formatTime(time.Now()),
		Nodes: toNodes(outcome.Nodes), Warnings: toWarnings(outcome.Warnings),
	}
	for _, node := range state.Nodes {
		if node.Selected {
			state.Selected = node.Tag
		}
	}
	current.binary = settings.Engines.SingBox
	if target == core.TargetXray {
		current.binary = settings.Engines.Xray
	}
	if path, err := exec.LookPath(current.binary); err == nil {
		current.binary = path
	}
	for _, info := range a.EngineInfo(ctx) {
		if info.Target == target {
			state.Version = info.Version
		}
	}
	// The build may have saved another selection.
	emit(EventDataChanged, changedBuilds)
	return current, state, outcome.Warnings, nil
}

// follow drains the output of a session and watches for its end.
func (s *Session) follow(current *run) {
	logs := current.session.Logs()
	for {
		select {
		case line, open := <-logs:
			if !open {
				logs = nil
				continue
			}
			s.appendLog(line)
		case exit := <-current.session.Done():
			if logs != nil {
				for line := range logs {
					s.appendLog(line)
				}
			}
			if !current.requested.Load() {
				s.failed(current, exit)
			}
			close(current.done)
			return
		}
	}
}

// failed records that the core exited by itself.
func (s *Session) failed(current *run, exit error) {
	message := "the proxy core exited"
	if exit != nil {
		message += ": " + exit.Error()
	}
	if current.tun {
		if hint := platform.TUNHint(current.binary); hint != "" {
			message += "\n" + hint
		}
	}
	s.mu.Lock()
	// Start may not have stored the session yet, or has already replaced it.
	stale := s.current != nil && s.current != current
	if !stale {
		s.current = nil
		s.state.Status, s.state.Error, s.dirty = StatusFailed, message, true
	}
	s.mu.Unlock()
	s.signal()
}

// stop ends the running session, if there is one. op is held.
func (s *Session) stop(ctx context.Context) error {
	s.mu.Lock()
	current := s.current
	s.mu.Unlock()
	if current == nil {
		s.change(func(state *SessionState) {
			*state = SessionState{Status: StatusStopped, Build: state.Build, Nodes: []Node{}, Warnings: []Warning{}}
		})
		return nil
	}
	s.change(func(state *SessionState) { state.Status = StatusStopping })
	current.requested.Store(true)
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	if err := current.session.Stop(ctx); err != nil {
		s.change(func(state *SessionState) { state.Status, state.Error = StatusRunning, err.Error() })
		current.requested.Store(false)
		return err
	}
	<-current.done
	s.mu.Lock()
	s.current = nil
	s.mu.Unlock()
	s.change(func(state *SessionState) {
		*state = SessionState{Status: StatusStopped, Build: state.Build, Nodes: []Node{}, Warnings: []Warning{}}
	})
	return nil
}

// ServiceShutdown cancels a test and a start and stops the session.
//
// INV DSK-2: no proxy core outlives the application.
func (s *Session) ServiceShutdown() error {
	s.mu.Lock()
	s.closed = true
	cancelStart, cancelTest, testDone := s.cancelStart, s.cancelTest, s.testDone
	s.mu.Unlock()
	if cancelStart != nil {
		cancelStart()
	}
	if cancelTest != nil {
		cancelTest()
		// The test stops its own core before it returns.
		select {
		case <-testDone:
		case <-time.After(stopTimeout):
		}
	}
	s.op.Lock()
	defer s.op.Unlock()
	return s.stop(context.Background())
}
