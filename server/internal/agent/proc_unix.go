//go:build !windows

package agent

import (
	"os/exec"
	"syscall"
	"time"
)

func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil || pgid <= 0 {
		pgid = cmd.Process.Pid
	}
	// Try graceful SIGTERM to the whole process group first, then SIGKILL.
	_ = syscall.Kill(-pgid, syscall.SIGTERM)
	go func(id int) {
		time.Sleep(400 * time.Millisecond)
		_ = syscall.Kill(-id, syscall.SIGKILL)
	}(pgid)
}
