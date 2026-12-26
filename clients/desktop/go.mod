module anysub/clients/desktop

go 1.27

require (
	anysub v0.0.0-00010101000000-000000000000
	github.com/wailsapp/wails/v3 v3.2.0
)

require (
	anysub/engines v0.0.0-00010101000000-000000000000 // indirect
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/term v0.46.0 // indirect
)

replace (
	anysub => ../..
	anysub/engines => ../../engines
)
