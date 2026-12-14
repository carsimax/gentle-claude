//go:build windows

package cli

import (
	"errors"

	"golang.org/x/sys/windows"
)

// reviewSessionGrantProcessAlive reports whether pid names a running process.
// Windows has no signal 0, so it opens the process and reads its exit code:
// STILL_ACTIVE means alive, and an access refusal still means the process
// exists. Any other open failure (including an unknown pid) means it is gone.
func reviewSessionGrantProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(handle)
	const stillActive = 259
	var code uint32
	if err := windows.GetExitCodeProcess(handle, &code); err != nil {
		return true
	}
	return code == stillActive
}
