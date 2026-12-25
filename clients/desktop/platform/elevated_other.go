//go:build !windows

package platform

import (
	"errors"
	"runtime"
	"strings"
)

// Elevated reports whether the proxy core needs no further rights before it is
// started. Outside Windows the core is started as is.
func Elevated() bool { return true }

// RestartElevated is available on Windows only.
func RestartElevated() error {
	return errors.New("restarting as administrator is available on Windows only")
}

// TUNHint explains how to give the core at the path the rights for TUN.
func TUNHint(binary string) string {
	switch runtime.GOOS {
	case "linux":
		quoted := "'" + strings.ReplaceAll(binary, "'", `'\''`) + "'"
		return "TUN needs rights for the core binary. Run:\n" +
			"sudo setcap cap_net_admin,cap_net_bind_service+ep " + quoted
	case "darwin":
		return "TUN needs the application to be started with administrator rights from a terminal. " +
			"Alternatively, use a scenario of the local proxy starter."
	}
	return ""
}
