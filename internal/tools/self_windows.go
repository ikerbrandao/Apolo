package tools

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
)

// relaunch starts the new program and stays behind it until it ends, so that
// the shell does not take the terminal back.
func relaunch(exe string, env []string) (int, error) {
	signal.Ignore(os.Interrupt) // ctrl+c is for the new one
	cmd := exec.Command(exe)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		return ended.ExitCode(), nil
	}
	return 0, err
}
