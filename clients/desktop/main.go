package main

import (
	"embed"
	"flag"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"anysub/clients/desktop/platform"
	"anysub/clients/desktop/service"
	"anysub/clients/internal/wiring"
)

//go:embed all:frontend/dist
var assets embed.FS

var (
	//go:embed build/appicon.png
	appIcon []byte
	//go:embed build/trayicon.png
	trayIcon []byte
	//go:embed build/trayicon-template.png
	trayTemplateIcon []byte
)

func init() {
	application.RegisterEvent[service.SessionState](service.EventSessionState)
	application.RegisterEvent[[]string](service.EventSessionLog)
	application.RegisterEvent[service.TestItem](service.EventTestResult)
	application.RegisterEvent[string](service.EventDataChanged)
}

func main() {
	configDir := flag.String("config-dir", "", "configuration directory")
	waitPID := flag.Int("wait-pid", 0, "wait for this process to exit before starting")
	flag.Parse()
	// The process that restarted the application still holds the instance lock.
	if *waitPID > 0 {
		platform.WaitExit(*waitPID)
	}

	dir, err := wiring.Dir(*configDir)
	if err != nil {
		log.Fatal(err)
	}
	// Stored output paths are absolute.
	if dir, err = filepath.Abs(dir); err != nil {
		log.Fatal(err)
	}

	services := service.New(dir)
	closeToTray := services.CloseToTray()

	var window *application.WebviewWindow
	show := func() {
		if window == nil {
			return
		}
		window.Show()
		window.UnMinimise()
		window.Focus()
	}

	desktop := application.New(application.Options{
		Name: "anysub",
		Icon: appIcon,
		// INV DSK-3: at debug level Wails logs the arguments and results of
		// calls, which hold secrets.
		LogLevel: slog.LevelWarn,
		Services: []application.Service{
			application.NewService(services.Sources),
			application.NewService(services.Builds),
			application.NewService(services.Scenarios),
			application.NewService(services.Session),
			application.NewService(services.Settings),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "anysub.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() },
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: !closeToTray,
		},
		DisableDefaultSignalHandler: true,
	})

	// Quit shuts the services down, which stops the proxy core.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-signals
		desktop.Quit()
	}()

	window = desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "anysub",
		Width:     1040,
		Height:    700,
		MinWidth:  860,
		MinHeight: 560,
		URL:       "/",
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		switch {
		case services.CloseToTray():
			window.Hide()
			event.Cancel()
		case runtime.GOOS == "darwin" && closeToTray:
			// The application was started to outlive its window.
			go desktop.Quit()
		}
	})

	newTray(desktop, services, show)

	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}
