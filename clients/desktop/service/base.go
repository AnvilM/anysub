// Package service holds the services bound to the frontend and their DTOs.
//
// INV DSK-1: the services contain no generation logic; they call app.
package service

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/clients/internal/wiring"
	"anysub/core"
)

// Names of the events sent to the frontend.
const (
	EventSessionState = "session:state"
	EventSessionLog   = "session:log"
	EventTestResult   = "test:result"
	EventDataChanged  = "data:changed"
)

// Values of the data of EventDataChanged.
const (
	changedSources   = "sources"
	changedBuilds    = "builds"
	changedScenarios = "scenarios"
	changedSettings  = "settings"
)

// Services are the services of one configuration directory.
type Services struct {
	Sources   *Sources
	Builds    *Builds
	Scenarios *Scenarios
	Session   *Session
	Settings  *Settings
}

// New returns the services of the directory, which must be an absolute path.
func New(dir string) *Services {
	b := &base{dir: dir}
	return &Services{
		Sources:   &Sources{base: b},
		Builds:    &Builds{base: b},
		Scenarios: &Scenarios{base: b},
		Session:   newSession(b),
		Settings:  &Settings{base: b},
	}
}

// base is the state the services share.
type base struct {
	dir string
	// mutex serializes all mutations: app reads, changes and writes YAML files.
	//
	// INV DSK-4: every mutating operation holds it.
	mutex sync.Mutex
}

// open wires a new App, so that changed settings apply at once.
func (b *base) open() (*app.App, error) {
	a, _, err := wiring.Open(b.dir)
	return a, err
}

// store gives access to the preferences, also when settings.yaml is invalid.
func (b *base) store() *storeyaml.Store {
	return storeyaml.New(b.dir)
}

// mutate runs a mutation and announces the change if it succeeds.
func (b *base) mutate(what string, run func(*app.App) error) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	a, err := b.open()
	if err != nil {
		return err
	}
	if err := run(a); err != nil {
		return err
	}
	emit(EventDataChanged, what)
	return nil
}

func emit(name string, data any) {
	if running := application.Get(); running != nil {
		running.Event.Emit(name, data)
	}
}

// targetOf returns the target of a scenario; an empty name is the default one.
func targetOf(a *app.App, scenario string) (core.Target, error) {
	if scenario == "" {
		return core.TargetSingBox, nil
	}
	file, err := a.Store.Scenario(scenario)
	if err != nil {
		return "", err
	}
	return file.Scenario.Target, nil
}
