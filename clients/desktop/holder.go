package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"anysub/adapters/dns"
	"anysub/adapters/storeyaml"
	"anysub/app"
	"anysub/clients/internal/wiring"
)

// holder owns the use cases and what the services share.
type holder struct {
	dir   string
	store *storeyaml.Store
	cache dns.Cache // kept across rebuilds of the App

	// INV DSK-4: every mutating operation holds this lock.
	mutation sync.Mutex

	appMutex sync.Mutex
	current  *app.App // nil = to be opened

	ctx         context.Context // ends when the application shuts down
	cancel      context.CancelFunc
	quitting    atomic.Bool
	stopOnce    sync.Once
	closeToTray atomic.Bool
	emit        func(name string, data any)

	sessions *SessionService
	latency  *LatencyService
}

func newHolder(dir string) *holder {
	h := &holder{dir: dir, store: storeyaml.New(dir), emit: func(string, any) {}}
	h.ctx, h.cancel = context.WithCancel(context.Background())
	return h
}

// use returns the use cases, wired with the stored settings.
func (h *holder) use() (*app.App, error) {
	h.appMutex.Lock()
	defer h.appMutex.Unlock()
	if h.current == nil {
		opened, _, err := wiring.Open(h.dir)
		if err != nil {
			return nil, err
		}
		if opened.Resolver != nil {
			opened.Resolver = h.cache.Wrap(opened.Resolver)
		}
		h.current = opened
	}
	return h.current, nil
}

// reset makes the next use read the settings again.
func (h *holder) reset() {
	h.appMutex.Lock()
	defer h.appMutex.Unlock()
	h.current = nil
}

// mutate runs a mutating operation.
func (h *holder) mutate(operation func(*app.App) error) error {
	h.mutation.Lock()
	defer h.mutation.Unlock()
	if h.quitting.Load() {
		return errors.New("the application is closing")
	}
	a, err := h.use()
	if err != nil {
		return err
	}
	return operation(a)
}

func (h *holder) prefs() (storeyaml.DesktopPrefs, error) {
	return h.store.Desktop()
}

// editPrefs changes desktop.yaml. The caller holds the mutation lock.
func (h *holder) editPrefs(edit func(*storeyaml.DesktopPrefs)) error {
	prefs, err := h.store.Desktop()
	if err != nil {
		return err
	}
	edit(&prefs)
	return h.store.SaveDesktop(prefs)
}

// send emits an event to the frontend, unless the application is closing.
func (h *holder) send(name string, data any) {
	if !h.quitting.Load() {
		h.emit(name, data)
	}
}

// shutdown stops the proxy session and the latency test. It may be called more
// than once.
//
// INV DSK-2: no proxy core outlives the application.
func (h *holder) shutdown() {
	h.stopOnce.Do(func() {
		h.quitting.Store(true)
		h.cancel()
		// Waits for the running operation, which the cancel above ends soon.
		h.mutation.Lock()
		defer h.mutation.Unlock()
		h.sessions.shutdown()
		h.latency.shutdown()
	})
}
