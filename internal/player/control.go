package player

// Playback controls over the mpv IPC socket.

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"

	"github.com/mstcl/mpv"
)

// TogglePause pauses playback if playing, and resumes if paused.
func TogglePause() error {
	c, err := dialMPV()
	if err != nil {
		return err
	}

	paused, err := c.Pause()
	if err != nil {
		return err
	}

	return c.SetPause(!paused)
}

// SkipForward jumps to the next track in the queue.
func SkipForward() error {
	c, err := dialMPV()
	if err != nil {
		return err
	}

	return c.PlaylistNext()
}

// SkipBackward jumps to the previous track in the queue.
func SkipBackward() error {
	c, err := dialMPV()
	if err != nil {
		return err
	}

	return c.PlaylistPrevious()
}

// dialMPV checks mpv is running and connects to its socket.
func dialMPV() (*mpv.Client, error) {
	if !isMPVProcessRunning() {
		return nil, errMPVNotRunning
	}

	if err := waitForSocket(socketPath); err != nil {
		return nil, err
	}

	ipc, err := mpv.NewIPCClient(socketPath)
	if err != nil {
		return nil, err
	}

	return mpv.NewClient(ipc), nil
}

// isMonitorRunning reports whether a scrobbling monitor process is already
// running for this binary.
func isMonitorRunning() bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}

	pattern := regexp.QuoteMeta(filepath.Base(self)) + " monitor$"

	return pgrepMatches(pattern)
}

// EnsureMonitor spawns the scrobbling monitor as a detached background
// process if it isn't already running.
func EnsureMonitor() error {
	if isMonitorRunning() {
		Logger.Debug("monitor already running")

		return nil
	}

	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolving executable: %w", err)
	}

	cmd := exec.Command(self, "monitor")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting monitor: %w", err)
	}

	if err := cmd.Process.Release(); err != nil {
		return err
	}

	Logger.Debug("monitor started", slog.Int("pid", cmd.Process.Pid))

	return nil
}

// pgrepMatches reports whether pgrep -f finds a process matching pattern.
func pgrepMatches(pattern string) bool {
	cmd := exec.Command("pgrep", "-f", pattern)

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(output) > 0
}
