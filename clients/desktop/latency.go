package main

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"anysub/adapters/storeyaml"
	"anysub/app"
)

const (
	testResultEvent = "test:result"
	testDoneEvent   = "test:done"
)

// LatencyService runs the one latency test.
type LatencyService struct {
	h      *holder
	mutex  sync.Mutex
	state  TestState
	cancel context.CancelFunc
	done   chan struct{} // closed when the running test is over
}

// TestResult is the latency of one outbound, or why there is none.
type TestResult struct {
	Build string `json:"build"`
	Tag   string `json:"tag"`
	MS    int64  `json:"ms"`
	Error string `json:"error"`
}

// TestState is the running or the last test.
type TestState struct {
	Build    string       `json:"build"`
	Running  bool         `json:"running"`
	Results  []TestResult `json:"results"`
	Warnings []Warning    `json:"warnings"`
	Error    string       `json:"error"`
}

// State returns the running or the last test.
func (s *LatencyService) State() TestState {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	state := s.state
	state.Results = slices.Clone(list(state.Results))
	state.Warnings = list(state.Warnings)
	return state
}

func (s *LatencyService) busy() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.state.Running
}

// Start begins a test of a build; results come as events.
func (s *LatencyService) Start(build string) error {
	var options app.TestOptions
	return s.h.mutate(func(a *app.App) error {
		if s.busy() {
			return errors.New("a latency test is already running")
		}
		if err := runnable(a, build); err != nil {
			return err
		}
		if err := s.h.editPrefs(func(p *storeyaml.DesktopPrefs) { p.Build = build }); err != nil {
			return err
		}
		prefs, err := s.h.prefs()
		if err != nil {
			return err
		}
		options = app.TestOptions{URL: prefs.TestURL, Timeout: prefs.TestTimeout}
		ctx, cancel := context.WithCancel(s.h.ctx)
		done := make(chan struct{})
		s.mutex.Lock()
		s.state = TestState{Build: build, Running: true}
		s.cancel, s.done = cancel, done
		s.mutex.Unlock()
		go s.run(ctx, a, build, options, done)
		return nil
	})
}

func (s *LatencyService) run(ctx context.Context, a *app.App, build string, options app.TestOptions, done chan struct{}) {
	defer close(done)
	options.OnResult = func(r app.TestResult) {
		result := TestResult{Build: build, Tag: r.Tag, MS: r.Latency.Milliseconds(), Error: errorText(r.Err)}
		s.mutex.Lock()
		s.state.Results = append(s.state.Results, result)
		s.mutex.Unlock()
		s.h.send(testResultEvent, result)
	}
	_, warnings, err := a.Test(ctx, build, options)
	if errors.Is(ctx.Err(), context.Canceled) {
		err = nil // the user cancelled
	}
	s.mutex.Lock()
	s.cancel()
	s.state.Running = false
	s.state.Warnings = warningsOf(warnings)
	s.state.Error = errorText(err)
	s.mutex.Unlock()
	s.h.send(testDoneEvent, s.State())
}

// Cancel ends the running test.
func (s *LatencyService) Cancel() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *LatencyService) shutdown() {
	s.Cancel()
	s.mutex.Lock()
	done := s.done
	s.mutex.Unlock()
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(15 * time.Second):
	}
}
