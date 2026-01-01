// Package player runs a goroutine to execute MPV and queue songs
package player

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/blang/mpv"
)

const socketPath = "/tmp/aquamarine.sock"

var Logger *slog.Logger

func isMPVProcessRunning() bool {
	cmd := exec.Command("pgrep", "-f", fmt.Sprintf("mpv.*--input-ipc-server=%s", socketPath))

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(output) > 0
}

func createClient(urls []string) error {
	ipcc := mpv.NewIPCClient(socketPath)
	c := mpv.NewClient(ipcc)

	idle, err := c.Idle()
	if err != nil {
		return err
	}

	Logger.Debug("mpv client created", slog.Bool("idle", idle))

	for _, url := range urls {
		c.Loadfile(url, mpv.LoadFileModeAppendPlay)
	}

	return nil
}

func startServer() error {
	// Check if an MPV process is already running with our specific arguments
	if isMPVProcessRunning() {
		Logger.Debug(
			"MPV process already running with our arguments",
			slog.String("socket", socketPath),
		)
		return nil
	}

	// Remove existing socket file if it exists (might be from a previous run)
	os.Remove(socketPath)

	app := "mpv"

	args := []string{
		"--no-audio-display",
		"--video=no",
		"--terminal=no",
		"--demuxer-max-bytes=30MiB",
		"--audio-client-name=subsonic",
		"--input-ipc-server=" + socketPath,
		"--idle",
	}

	cmd := exec.Command(app, args...)

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("error starting mpv server: %w", err)
	}

	Logger.Debug("server started", slog.Int("pid", cmd.Process.Pid))

	return nil
}

func Start(urls []string) error {
	if err := startServer(); err != nil {
		return err
	}

	time.Sleep(500 * time.Millisecond)

	return createClient(urls)
}
