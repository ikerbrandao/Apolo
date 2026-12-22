//go:build !windows

package tools

import "syscall"

// relaunch turns this process into the new one.
func relaunch(exe string, env []string) (int, error) {
	return 1, syscall.Exec(exe, []string{exe}, env)
}
