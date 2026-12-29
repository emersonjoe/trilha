package main

import (
	"os/exec"
	"strconv"
)

// ownGroup ends cmd and everything it started when the context is cancelled:
// killing a parent on Windows leaves its children running.
func ownGroup(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
}
