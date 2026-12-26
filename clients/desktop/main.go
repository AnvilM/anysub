package main

import (
	"embed"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"anysub/clients/internal/wiring"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

// instanceID identifies the application for the single instance lock.
const instanceID = "io.anysub.desktop"

func main() {
	configDir := flag.String("config-dir", "", "configuration directory")
	waitPID := flag.Int("wait-pid", 0, "wait for this process to exit before starting")
	flag.Parse()

	// INV DSK-5: never run as root on Linux (ADR-0013).
	if runtime.GOOS == "linux" && os.Geteuid() == 0 {
		log.Fatal("anysub does not run as root; see the setcap command shown after a failed start")
	}
	if *waitPID > 0 {
		waitForProcess(*waitPID)
	}
	dir, err := wiring.Dir(*configDir)
	if err != nil {
		log.Fatal(err)
	}
	if dir, err = filepath.Abs(dir); err != nil {
		log.Fatal(err)
	}
	prepareConsole()

	h := newHolder(dir)
	sessions := &SessionService{h: h}
	latency := &LatencyService{h: h}
	h.sessions, h.latency = sessions, latency
	shell := &shell{h: h}
	preferences := &PreferencesService{h: h, shell: shell}
	system := &SystemService{h: h, customDir: *configDir != ""}

	var window *application.WebviewWindow
	show := func() {
		if window == nil {
			return
		}
		window.UnMinimise()
		window.Show().Focus()
	}

	wails := application.New(application.Options{
		Name:        "anysub",
		Description: "anysub desktop client",
		Icon:        icon,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(&SourcesService{h: h}),
			application.NewService(&BuildsService{h: h}),
			application.NewService(&ScenariosService{h: h}),
			application.NewService(&SettingsService{h: h}),
			application.NewService(preferences),
			application.NewService(sessions),
			application.NewService(latency),
			application.NewService(system),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				show()
			},
		},
		// Closing the window quits by the hook below, so that hiding the last
		// window to the tray never terminates the application.
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
		// The signals are handled below, SIGHUP included.
		DisableDefaultSignalHandler: true,
		// INV DSK-2: no proxy core outlives the application.
		OnShutdown: h.shutdown,
	})
	h.emit = func(name string, data any) { wails.Event.Emit(name, data) }
	system.quit = wails.Quit
	shell.app, shell.show = wails, show

	window = wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "anysub",
		URL:       "/",
		Width:     1100,
		Height:    760,
		MinWidth:  640,
		MinHeight: 480,
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		if h.closeToTray.Load() {
			window.Hide()
			return
		}
		go wails.Quit()
	})
	wails.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		show()
	})

	if prefs, err := h.prefs(); err != nil {
		log.Print(err)
	} else {
		shell.setTray(prefs.CloseToTray)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-signals
		wails.Quit()
	}()

	err = wails.Run()
	h.shutdown()
	if err != nil {
		log.Fatal(err)
	}
}
