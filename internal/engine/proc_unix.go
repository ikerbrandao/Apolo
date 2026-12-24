//go:build !windows

package engine

import (
	"os/exec"
	"syscall"
)

// start runs cmd in its own process group, so that canceling it also ends the
// ffmpeg it launched.
func start(cmd *exec.Cmd) (wait func() error, err error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Wait, nil
}

// hide does nothing, because the dot in front of the name is enough.
func hide(string) {}
