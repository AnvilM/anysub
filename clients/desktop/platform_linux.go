//go:build !android

package main

import (
	"errors"
	"strings"
)

const tunNote = ""

func prepareConsole() {}

func needsElevation() bool { return false }

func relaunchElevated(string) error {
	return errors.New("the application does not elevate itself on this system")
}

func waitForProcess(int) {}

// setcapCommand is the command that lets the core at path create a TUN device.
func setcapCommand(path string) string {
	quoted := "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
	return "sudo setcap cap_net_admin,cap_net_bind_service+ep " + quoted
}
