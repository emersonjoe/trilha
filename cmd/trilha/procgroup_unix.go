//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// ownGroup gives cmd a process group of its own and ends all of it when the
// context is cancelled. A package manager runs the script in a shell and does
// not always pass the signal on, and a watcher left behind keeps writing to
// public/islands/ with no terminal to stop it from.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
}
