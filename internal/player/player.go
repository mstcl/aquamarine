// Package player runs a goroutine to execute MPV and queue songs
package player

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/mstcl/mpv"
)

const socketPath = "/tmp/aquamarine.sock"

var Logger *slog.Logger

type Player struct {
	Client *mpv.Client
}

func (p *Player) SubmitSongsToMPV(urls []string) error {
	idle, err := p.Client.Idle()
	if err != nil {
		return err
	}

	Logger.Debug("mpv client created", slog.Bool("idle", idle))

	for _, url := range urls {
		p.Client.Loadfile(url, mpv.LoadFileModeAppendPlay)
	}

	return nil
}

func isMPVProcessRunning() bool {
	cmd := exec.Command("pgrep", "-f", "mpv.*--input-ipc-server="+socketPath)

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(output) > 0
}

var errMPVNotRunning = errors.New("mpv process not running, are you playing anything?")

func newMPVClient() (*Player, error) {
	ipcc, err := mpv.NewIPCClient(socketPath)
	if err != nil {
		return nil, err
	}

	client := mpv.NewClient(ipcc)

	return &Player{
		Client: client,
	}, nil
}

func startMPVServer() error {
	if isMPVProcessRunning() {
		Logger.Debug(
			"MPV process already running with our arguments",
			slog.String("socket", socketPath),
		)

		return nil
	}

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

func Queue(urls []string) error {
	if err := startMPVServer(); err != nil {
		return err
	}

	// Need this delay for socket to get created if it doesn't exist
	time.Sleep(500 * time.Millisecond)

	p, err := newMPVClient()
	if err != nil {
		return err
	}

	if err := p.SubmitSongsToMPV(urls); err != nil {
		return err
	}

	return nil
}
