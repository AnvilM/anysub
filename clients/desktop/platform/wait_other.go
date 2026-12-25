//go:build !windows

package platform

import (
	"syscall"
	"time"
)

// WaitExit waits for the process to exit, for at most 30 seconds.
func WaitExit(pid int) {
	deadline := time.Now().Add(30 * time.Second)
	for syscall.Kill(pid, 0) == nil && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
}
