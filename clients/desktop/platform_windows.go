package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const tunNote = ""

const (
	tokenElevation           = 20
	synchronize              = 0x00100000
	allocConsoleModeNoWindow = 2
	swHide                   = 0
	swShowNormal             = 1
	waitForExitMilliseconds  = 30_000
)

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procAllocConsole            = kernel32.NewProc("AllocConsole")
	procAllocConsoleWithOptions = kernel32.NewProc("AllocConsoleWithOptions")
	procGetConsoleWindow        = kernel32.NewProc("GetConsoleWindow")
	procShowWindow              = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
	procShellExecute            = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
)

// prepareConsole gives the application a console without a visible window. The
// proxy cores share it, which lets them be asked to exit with CTRL_BREAK.
func prepareConsole() {
	if window, _, _ := procGetConsoleWindow.Call(); window != 0 {
		return // started from a terminal
	}
	if procAllocConsoleWithOptions.Find() == nil {
		options := struct {
			mode       int32
			useShow    int32
			showWindow uint16
		}{mode: allocConsoleModeNoWindow}
		var allocation int32
		status, _, _ := procAllocConsoleWithOptions.Call(
			uintptr(unsafe.Pointer(&options)), uintptr(unsafe.Pointer(&allocation)))
		if status == 0 {
			return
		}
	}
	// Older Windows: a console window appears for a moment and is hidden.
	if ok, _, _ := procAllocConsole.Call(); ok != 0 {
		if window, _, _ := procGetConsoleWindow.Call(); window != 0 {
			procShowWindow.Call(window, swHide)
		}
	}
}

// needsElevation reports whether TUN needs a restart as administrator. If the
// token cannot be read, the start is left to fail with its own error.
func needsElevation() bool {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	var elevated, size uint32
	err = syscall.GetTokenInformation(token, tokenElevation,
		(*byte)(unsafe.Pointer(&elevated)), uint32(unsafe.Sizeof(elevated)), &size)
	return err == nil && elevated == 0
}

// relaunchElevated starts the application as administrator; the user confirms.
//
// Only Windows elevates the application (ADR-0013).
func relaunchElevated(configDir string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{fmt.Sprintf("--wait-pid=%d", os.Getpid())}
	if configDir != "" {
		args = append(args, syscall.EscapeArg("--config-dir="+configDir))
	}
	verb, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(executable)
	if err != nil {
		return err
	}
	parameters, err := syscall.UTF16PtrFromString(strings.Join(args, " "))
	if err != nil {
		return err
	}
	result, _, _ := procShellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(parameters)), 0, swShowNormal)
	// ShellExecute reports success with a value above 32.
	if result <= 32 {
		return errors.New("the application was not restarted as administrator")
	}
	return nil
}

func waitForProcess(pid int) {
	handle, err := syscall.OpenProcess(synchronize, false, uint32(pid))
	if err != nil {
		return // already gone
	}
	defer syscall.CloseHandle(handle)
	_, _ = syscall.WaitForSingleObject(handle, waitForExitMilliseconds)
}

func setcapCommand(string) string { return "" }
