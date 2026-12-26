package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/core"
)

const (
	sessionEvent = "session"
	stopTimeout  = 10 * time.Second
)

// SessionService owns the one proxy session.
//
// INV DSK-2: at most one proxy session exists.
type SessionService struct {
	h       *holder
	mutex   sync.Mutex
	build   string      // of the running or starting session
	session app.Session // nil while starting or stopped
	last    SessionState
}

// SessionState is the state of the proxy session, also sent as an event.
type SessionState struct {
	Build   string `json:"build"`
	Running bool   `json:"running"`
	Error   string `json:"error"`   // why the session ended by itself
	Command string `json:"command"` // Linux: gives the core the rights for TUN
}

// Preparation is the outcome of the build made before a start.
type Preparation struct {
	Error    string    `json:"error"`
	Warnings []Warning `json:"warnings"`
	// Bypass: traffic will not go through the proxy.
	Bypass bool `json:"bypass"`
	TUN    bool `json:"tun"`
	// TUNNotice: the notice about TUN has not been accepted yet.
	TUNNotice bool `json:"tunNotice"`
	// Elevate: Windows, TUN without administrator rights.
	Elevate bool   `json:"elevate"`
	Note    string `json:"note"` // macOS: how TUN gets its rights
}

// State returns the current state.
func (s *SessionService) State() SessionState {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.session != nil {
		return SessionState{Build: s.build, Running: true}
	}
	return s.last
}

func (s *SessionService) busy() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.build != ""
}

// requireStopped refuses a change of the running build.
func (s *SessionService) requireStopped(build string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.build == build {
		return fmt.Errorf("stop build %q first", build)
	}
	return nil
}

func (s *SessionService) requireIdle() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.build != "" {
		return fmt.Errorf("build %q is running: stop it first", s.build)
	}
	return nil
}

// runnable requires a build of a target that has an engine.
func runnable(a *app.App, build string) error {
	builds, err := a.ListBuilds()
	if err != nil {
		return err
	}
	for _, b := range builds {
		if b.Name != build || b.Target == "" {
			continue
		}
		if b.Target == core.TargetLinks {
			return errors.New("links cannot be run or tested")
		}
		if !slices.ContainsFunc(a.Engines, func(e app.Engine) bool { return e.Target() == b.Target }) {
			return fmt.Errorf("no engine for %s: set the path of its binary in Settings", b.Target)
		}
	}
	return nil
}

// Prepare builds the config of a build and says what to ask before the start.
func (s *SessionService) Prepare(ctx context.Context, build string) Preparation {
	result := Preparation{Warnings: []Warning{}}
	err := s.h.mutate(func(a *app.App) error {
		if err := s.requireIdle(); err != nil {
			return err
		}
		if err := runnable(a, build); err != nil {
			return err
		}
		if err := s.h.editPrefs(func(p *storeyaml.DesktopPrefs) { p.Build = build }); err != nil {
			return err
		}
		outcome, err := a.RunBuild(ctx, build, "", false)
		result.Warnings = warningsOf(outcome.Warnings)
		if err != nil {
			return err
		}
		result.TUN = app.HasTUN(outcome.Output)
		result.Bypass = !result.TUN && slices.ContainsFunc(outcome.Warnings, func(w core.Warning) bool {
			return w.Code == core.WarningUseNotFound || w.Code == core.WarningSelectionLost
		})
		if result.TUN {
			prefs, err := s.h.prefs()
			if err != nil {
				return err
			}
			result.TUNNotice = !prefs.TUNConfirmed
			result.Elevate = needsElevation()
			result.Note = tunNote
		}
		return nil
	})
	result.Error = errorText(err)
	return result
}

// Start starts the proxy core with the prepared config.
func (s *SessionService) Start(build string) SessionState {
	var started app.Session
	var tun bool
	var command string
	err := s.h.mutate(func(a *app.App) error {
		if err := s.requireIdle(); err != nil {
			return err
		}
		s.mutex.Lock()
		s.build = build
		s.mutex.Unlock()
		session, outcome, err := a.StartBuild(s.h.ctx, build, true)
		tun = app.HasTUN(outcome.Output)
		if tun {
			command = s.rightsCommand(build)
		}
		if err != nil {
			s.mutex.Lock()
			s.build = ""
			s.mutex.Unlock()
			return err
		}
		started = session
		s.mutex.Lock()
		s.session, s.last = session, SessionState{}
		s.mutex.Unlock()
		return nil
	})
	if err != nil {
		state := SessionState{Build: build, Error: err.Error(), Command: command}
		return state
	}
	go func() {
		for range started.Logs() {
		}
	}()
	go s.watch(started, build, command)
	state := SessionState{Build: build, Running: true}
	s.h.send(sessionEvent, state)
	return state
}

// watch reports a core that ends by itself.
func (s *SessionService) watch(session app.Session, build, command string) {
	err := <-session.Done()
	s.mutex.Lock()
	if s.session != session {
		s.mutex.Unlock()
		return
	}
	state := SessionState{Build: build, Error: errorText(err)}
	if err != nil {
		state.Command = command
	}
	s.session, s.build, s.last = nil, "", state
	s.mutex.Unlock()
	s.h.send(sessionEvent, state)
}

// rightsCommand is the command that gives the core of a build the rights for
// TUN; empty where rights come another way.
func (s *SessionService) rightsCommand(build string) string {
	if runtime.GOOS != "linux" {
		return ""
	}
	a, err := s.h.use()
	if err != nil {
		return ""
	}
	builds, err := a.ListBuilds()
	if err != nil {
		return ""
	}
	settings, err := s.h.store.Settings()
	if err != nil {
		return ""
	}
	for _, b := range builds {
		if b.Name != build {
			continue
		}
		binary := settings.Engines.SingBox
		if b.Target == core.TargetXray {
			binary = settings.Engines.Xray
		}
		path, err := exec.LookPath(binary)
		if err != nil {
			return ""
		}
		if path, err = filepath.Abs(path); err != nil {
			return ""
		}
		return setcapCommand(path)
	}
	return ""
}

// Stop stops the running session.
func (s *SessionService) Stop() error {
	s.mutex.Lock()
	session, build := s.session, s.build
	s.session = nil // the watcher stays silent
	s.mutex.Unlock()
	if session == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
	defer cancel()
	err := session.Stop(ctx)
	s.mutex.Lock()
	state := SessionState{Build: build}
	if err != nil {
		// The core may still run, so the session is kept.
		s.session = session
		state.Running, state.Error = true, err.Error()
	} else {
		s.build, s.last = "", state
	}
	s.mutex.Unlock()
	s.h.send(sessionEvent, state)
	return err
}

func (s *SessionService) shutdown() {
	// An error cannot be shown any more; the engine kills on its timeout.
	_ = s.Stop()
}
