package platform

import "syscall"

const (
	synchronize = 0x00100000
	waitLimitMs = 30_000
)

// WaitExit waits for the process to exit, for at most 30 seconds.
func WaitExit(pid int) {
	handle, err := syscall.OpenProcess(synchronize, false, uint32(pid))
	if err != nil {
		return // it is gone
	}
	defer syscall.CloseHandle(handle)
	_, _ = syscall.WaitForSingleObject(handle, waitLimitMs)
}
