package platform

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// tokenElevation is the information class TokenElevation of a process token.
const tokenElevation = 20

var shellExecute = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// Elevated reports whether the proxy core needs no further rights: on Windows,
// whether the process runs as administrator.
func Elevated() bool {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	var elevation, length uint32
	err = syscall.GetTokenInformation(token, tokenElevation,
		(*byte)(unsafe.Pointer(&elevation)), uint32(unsafe.Sizeof(elevation)), &length)
	return err == nil && elevation != 0
}

// RestartElevated starts the application as administrator. The new process
// waits for this one to exit, so the caller quits.
func RestartElevated() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the application: %w", err)
	}
	var args []string
	for i := 1; i < len(os.Args); i++ {
		name, _, joined := strings.Cut(strings.TrimLeft(os.Args[i], "-"), "=")
		if name == "wait-pid" {
			if !joined {
				i++
			}
			continue
		}
		args = append(args, syscall.EscapeArg(os.Args[i]))
	}
	args = append(args, "--wait-pid", fmt.Sprint(os.Getpid()))

	// A relative --config-dir must mean the same directory.
	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the working directory: %w", err)
	}
	var pointers [4]*uint16
	for i, text := range []string{"runas", executable, strings.Join(args, " "), directory} {
		if pointers[i], err = syscall.UTF16PtrFromString(text); err != nil {
			return err
		}
	}
	result, _, _ := shellExecute.Call(0,
		uintptr(unsafe.Pointer(pointers[0])), uintptr(unsafe.Pointer(pointers[1])),
		uintptr(unsafe.Pointer(pointers[2])), uintptr(unsafe.Pointer(pointers[3])),
		syscall.SW_SHOWNORMAL)
	// Values up to 32 are error codes.
	if result <= 32 {
		return fmt.Errorf("restart as administrator: refused or failed (code %d)", result)
	}
	return nil
}

// TUNHint explains how to give the core the rights for TUN. Windows asks for
// them before the start, so there is nothing to add.
func TUNHint(string) string { return "" }
