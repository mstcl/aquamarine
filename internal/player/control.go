package player

// Playback controls over the mpv IPC socket.

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/mstcl/mpv"
)

// PlaybackSnapshot is a snapshot of what the headless mpv instance is
// doing.
type PlaybackSnapshot struct {
	SongID   string
	Path     string
	Paused   bool
	Idle     bool
	Position float64
	Duration float64
}

// GetPlaybackSnapshot returns a snapshot of the current playback state taken
// over the mpv IPC socket.
func GetPlaybackSnapshot() (*PlaybackSnapshot, error) {
	c, err := dialMPV()
	if err != nil {
		return nil, err
	}

	s := &PlaybackSnapshot{}

	if res, err := c.Exec("get_property", "path"); err == nil && res != nil {
		if path, ok := res.Data.(string); ok {
			// The IPC returns strings JSON-encoded; strip the quotes.
			path = strings.Trim(path, `"`)

			s.Path = path
			s.SongID = SongIDFromStreamURL(path)
		}
	}

	if paused, err := c.Pause(); err == nil {
		s.Paused = paused
	}

	if res, err := c.Exec("get_property", "idle-active"); err == nil && res != nil {
		if idle, ok := res.Data.(bool); ok {
			s.Idle = idle
		}
	}

	if pos, err := c.Position(); err == nil {
		s.Position = pos
	}

	if dur, err := c.Duration(); err == nil {
		s.Duration = dur
	}

	return s, nil
}

// MPVRunning reports whether the headless mpv instance is alive.
func MPVRunning() bool {
	return isMPVProcessRunning()
}

// MonitorRunning reports whether the scrobbling monitor daemon is alive,
// via its pidfile.
func MonitorRunning() bool {
	return isMonitorRunning()
}

// MonitorPID returns the pid of the running monitor, or 0.
func MonitorPID() int {
	return runningMonitorPID()
}

// SocketPath returns the path of the mpv IPC socket.
func SocketPath() string {
	return socketPath
}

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

// Stop stops playback and clears the queue. mpv keeps running with its
// IPC socket, ready for the next queue.
func Stop() error {
	c, err := dialMPV()
	if err != nil {
		return err
	}

	if _, err := c.Exec("stop"); err != nil {
		return err
	}

	return nil
}

// Kill terminates the scrobbling monitor and the headless mpv instance,
// removing the IPC socket along with the process.
func Kill() error {
	if pid := runningMonitorPID(); pid != 0 {
		if err := syscall.Kill(pid, syscall.SIGTERM); err == nil {
			Logger.Debug("terminated monitor", slog.Int("pid", pid))
		}
	}

	if isMPVProcessRunning() {
		// Ask mpv to quit gracefully; this also removes the socket.
		if c, err := dialMPV(); err == nil {
			_, _ = c.Exec("quit")
		}
	}

	// Anything still standing gets signalled directly.
	terminateMatching("mpv.*--input-ipc-server=" + socketPath)

	// mpv removes its socket on clean exit, but don't leave a stale file
	// behind if it didn't get the chance.
	_ = os.Remove(socketPath)

	clearPID()

	return nil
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
// running, via its pidfile.
func isMonitorRunning() bool {
	return runningMonitorPID() != 0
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

// pgrepPIDs returns the pids of processes matching the pgrep pattern.
func pgrepPIDs(pattern string) []int {
	if pattern == "" {
		return nil
	}

	cmd := exec.Command("pgrep", "-f", pattern)

	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var pids []int

	for _, field := range strings.Fields(string(output)) {
		pid, err := strconv.Atoi(field)
		if err == nil {
			pids = append(pids, pid)
		}
	}

	return pids
}

// terminateMatching sends SIGTERM to all processes matching the pattern.
func terminateMatching(pattern string) {
	for _, pid := range pgrepPIDs(pattern) {
		if err := syscall.Kill(pid, syscall.SIGTERM); err == nil {
			Logger.Debug("terminated process", slog.Int("pid", pid))
		}
	}
}
