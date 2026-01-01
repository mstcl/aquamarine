// Package player runs a goroutine to execute MPV and queue songs
package player

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/blang/mpv"
)

const socketPath = "/tmp/aquamarine.sock"

var Logger *slog.Logger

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
	if info, err := os.Stat(socketPath); err == nil {
		mode := info.Sys().(*syscall.Stat_t).Mode

		if (mode & syscall.S_IFMT) == syscall.S_IFSOCK {
			if info.Mode()&0o777 == 0o600 {
				Logger.Debug(
					"mpv socket already exists with correct permissions",
					slog.String("path", socketPath),
				)

				return nil
			}
		}
	}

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
