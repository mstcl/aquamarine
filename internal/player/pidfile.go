package player

// Pidfile tracking for the scrobbling monitor daemon.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/mstcl/aquamarine/v2/internal/paths"
)

// pidFileName is the pidfile of the monitor daemon, relative to the cache
// directory.
const pidFileName = "monitor.pid"

// pidFilepath returns the path of the monitor pidfile.
func pidFilepath() (string, error) {
	return paths.CachePath(pidFileName)
}

// writePID records the current process pid in the pidfile.
func writePID() error {
	path, err := pidFilepath()
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o644)
}

// clearPID removes the pidfile, e.g. when the monitor exits.
func clearPID() {
	if path, err := pidFilepath(); err == nil {
		_ = os.Remove(path)
	}
}

// readPID returns the pid recorded in the pidfile, or an error when it is
// missing or malformed.
func readPID() (int, error) {
	path, err := pidFilepath()
	if err != nil {
		return 0, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("parsing pidfile: %w", err)
	}

	return pid, nil
}

// pidAlive reports whether the given pid is our monitor process.
//
// It checks PID is real and the exact command line, guarding against a reused pid by
// an unrelated process.
func pidAlive(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil {
		return false
	}

	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return false
	}

	self, err := os.Executable()
	if err != nil {
		return false
	}

	argv := strings.Split(strings.TrimRight(string(data), "\x00"), "\x00")

	// check it containers our binary name + monitor
	return len(argv) >= 2 &&
		filepath.Base(argv[0]) == filepath.Base(self) &&
		argv[1] == "monitor"
}

// runningMonitorPID returns the pid of the running monitor, or 0.
func runningMonitorPID() int {
	pid, err := readPID()
	if err != nil || !pidAlive(pid) {
		return 0
	}

	return pid
}
