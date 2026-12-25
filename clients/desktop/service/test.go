package service

import (
	"context"
	"errors"

	"anysub/app"
)

const tunNotice = "Measured while TUN is active; results may go through the current tunnel"

// Test measures the latency of every outbound of a build. Each result is sent
// as EventTestResult. Cancelling the call cancels the test; starting or
// selecting does not.
func (s *Session) Test(ctx context.Context, build string) (TestSummary, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	s.mu.Lock()
	switch {
	case s.closed:
		s.mu.Unlock()
		return TestSummary{}, errClosing
	case s.cancelTest != nil:
		s.mu.Unlock()
		return TestSummary{}, errors.New("a latency test is already running")
	}
	done := make(chan struct{})
	s.cancelTest, s.testDone = cancel, done
	notice := ""
	if s.current != nil && s.current.tun {
		notice = tunNotice
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.cancelTest, s.testDone = nil, nil
		s.mu.Unlock()
		close(done)
	}()

	prefs, err := s.base.store().Desktop()
	if err != nil {
		return TestSummary{Warnings: []Warning{}, Error: err.Error()}, nil
	}
	a, err := s.base.open()
	if err != nil {
		return TestSummary{Warnings: []Warning{}, Error: err.Error()}, nil
	}
	_, warnings, err := a.Test(ctx, build, app.TestOptions{
		URL:     prefs.TestURL,
		Timeout: prefs.TestTimeout,
		OnResult: func(result app.TestResult) {
			item := TestItem{Build: build, Tag: result.Tag, Error: errorText(result.Err)}
			if result.Err == nil {
				milliseconds := result.Latency.Milliseconds()
				item.LatencyMs = &milliseconds
			}
			emit(EventTestResult, item)
		},
	})
	return TestSummary{Notice: notice, Warnings: toWarnings(warnings), Error: errorText(err)}, nil
}
