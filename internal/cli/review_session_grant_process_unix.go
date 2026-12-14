//go:build !windows

package cli

import (
	"errors"
	"os"
	"syscall"
)

// reviewSessionGrantProcessAlive probes pid with signal 0. A permission error
// still means the process exists.
func reviewSessionGrantProcessAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = process.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}
