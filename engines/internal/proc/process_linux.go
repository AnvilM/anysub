package proc

import (
	"os"
	"os/exec"
	"syscall"
)

// startBound starts cmd in its own process group. The kernel kills the process
// when the client dies. release is called after the process is reaped.
//
// INV ENG-2: the death signal binds the child to the client.
func startBound(cmd *exec.Cmd) (release func(), err error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return func() {}, cmd.Start()
}

// interrupt asks the process to exit.
func interrupt(process *os.Process) error {
	return process.Signal(os.Interrupt)
}

// kill ends the process and its group.
func kill(process *os.Process) error {
	// The group is gone if the process has ended; Kill below reports the state.
	syscall.Kill(-process.Pid, syscall.SIGKILL)
	return process.Kill()
}
