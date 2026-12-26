package main

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// shell is the part of the application outside the window: the tray.
type shell struct {
	h     *holder
	app   *application.App
	show  func()
	mutex sync.Mutex
	tray  *application.SystemTray
}

// setTray applies the setting "close to tray": the icon exists only with it.
func (s *shell) setTray(enabled bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.h.closeToTray.Store(enabled)
	switch {
	case enabled && s.tray == nil:
		menu := application.NewMenu()
		menu.Add("Open").OnClick(func(*application.Context) { s.show() })
		menu.Add("Quit").OnClick(func(*application.Context) { s.app.Quit() })
		tray := s.app.SystemTray.New()
		tray.SetIcon(icon)
		tray.SetTooltip("anysub")
		tray.SetMenu(menu)
		tray.OnClick(s.show)
		s.tray = tray
	case !enabled && s.tray != nil:
		s.tray.Destroy()
		s.tray = nil
	}
}
