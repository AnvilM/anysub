package proc

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGenerateConsoleCtrlEvent = kernel32.NewProc("GenerateConsoleCtrlEvent")
	procCreateJobObject          = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = kernel32.NewProc("AssignProcessToJobObject")
)

const (
	ctrlBreakEvent                    = 1
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x2000
	processTerminate                  = 0x0001
	processSetQuota                   = 0x0100
)

// The layouts of JOBOBJECT_EXTENDED_LIMIT_INFORMATION and its parts.
type basicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type extendedLimitInformation struct {
	Basic basicLimitInformation
	// Windows aligns 64-bit fields to 8 bytes, Go on 32-bit systems to 4.
	_                     [(8 - unsafe.Sizeof(uintptr(0))) / 4]uint32
	IoCounters            [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// startBound starts cmd in its own process group, inside a job that Windows
// kills when the client dies. release is called after the process is reaped.
//
// INV ENG-2: closing the last handle of the job, also by the death of the
// client, kills the child.
func startBound(cmd *exec.Cmd) (release func(), err error) {
	job, err := newKillOnCloseJob()
	if err != nil {
		return nil, err
	}
	release = func() { syscall.CloseHandle(job) }

	// A client without a console must not get a window for every child. A
	// console it does have is shared, so CTRL_BREAK reaches the child.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		release()
		return nil, err
	}
	if err := assign(job, cmd.Process.Pid); err != nil {
		// Both fail only if the process has ended already.
		cmd.Process.Kill()
		cmd.Wait()
		release()
		return nil, err
	}
	return release, nil
}

func newKillOnCloseJob() (syscall.Handle, error) {
	handle, _, err := procCreateJobObject.Call(0, 0)
	if handle == 0 {
		return 0, fmt.Errorf("create a job object: %w", err)
	}
	job := syscall.Handle(handle)

	var info extendedLimitInformation
	info.Basic.LimitFlags = jobObjectLimitKillOnJobClose
	ok, _, err := procSetInformationJobObject.Call(handle, jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if ok == 0 {
		syscall.CloseHandle(job)
		return 0, fmt.Errorf("set up a job object: %w", err)
	}
	return job, nil
}

func assign(job syscall.Handle, pid int) error {
	process, err := syscall.OpenProcess(processSetQuota|processTerminate, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open the process: %w", err)
	}
	defer syscall.CloseHandle(process)

	ok, _, err := procAssignProcessToJobObject.Call(uintptr(job), uintptr(process))
	if ok == 0 {
		return fmt.Errorf("assign the process to the job object: %w", err)
	}
	return nil
}

// interrupt asks the process group to exit. It fails without a shared console.
func interrupt(process *os.Process) error {
	ok, _, err := procGenerateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(process.Pid))
	if ok == 0 {
		return err
	}
	return nil
}

// kill ends the process. Its own children end with the job.
func kill(process *os.Process) error {
	return process.Kill()
}
