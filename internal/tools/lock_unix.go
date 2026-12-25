//go:build !windows

package tools

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// share marks a file as in use. Others can do the same with it.
func share(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) }

// alone tells whether nobody uses a folder, and keeps it that way until free is
// called.
func alone(dir string) (free func(), ok bool) {
	f, err := os.OpenFile(filepath.Join(dir, lockName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return func() {}, true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); errors.Is(err, syscall.EWOULDBLOCK) {
		f.Close()
		return nil, false
	}
	return func() { f.Close() }, true
}
