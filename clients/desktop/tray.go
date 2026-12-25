package main

import (
	"context"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"anysub/clients/desktop/service"
)

// newTray adds the tray icon with its menu. Start and Stop act on the build of
// the session, or else on the build chosen last.
func newTray(desktop *application.App, services *service.Services, show func()) {
	menu := desktop.NewMenu()
	menu.Add("Show").OnClick(func(*application.Context) { show() })
	toggle := menu.Add("Start")
	toggle.OnClick(func(*application.Context) {
		// Starting and stopping take long; the menu must stay responsive.
		go func() {
			state := services.Session.State()
			if state.Status == service.StatusRunning {
				if err := services.Session.Stop(context.Background()); err != nil {
					show()
				}
				return
			}
			build := state.Build
			if build == "" {
				if prefs, err := services.Settings.Prefs(); err == nil {
					build = prefs.Build
				}
			}
			if build == "" {
				show()
				return
			}
			// The window shows why a start failed.
			if result, err := services.Session.Start(context.Background(), build); err != nil || result.Error != "" {
				show()
			}
		}()
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { desktop.Quit() })

	services.OnSessionState(func(state service.SessionState) {
		label := "Start"
		if state.Status == service.StatusRunning || state.Status == service.StatusStopping {
			label = "Stop"
		}
		toggle.SetLabel(label)
		toggle.SetEnabled(state.Status != service.StatusStarting && state.Status != service.StatusStopping)
		menu.Update()
	})

	tray := desktop.SystemTray.New()
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayTemplateIcon)
	} else {
		tray.SetIcon(trayIcon)
	}
	tray.SetTooltip("anysub")
	tray.SetMenu(menu)
	tray.OnClick(show)
}
