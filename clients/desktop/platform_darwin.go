package main

import "errors"

const tunNote = "TUN needs administrator rights on macOS: start anysub with sudo from a terminal."

func prepareConsole() {}

func needsElevation() bool { return false }

func relaunchElevated(string) error {
	return errors.New("the application does not elevate itself on this system")
}

func waitForProcess(int) {}

func setcapCommand(string) string { return "" }
