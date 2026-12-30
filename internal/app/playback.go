package app

import (
	"context"

	"github.com/mstcl/aquamarine/internal/player"
	"github.com/urfave/cli/v3"
)

// monitorSubCmd runs the scrobbling daemon, blocking until mpv exits.
func monitorSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.RunMonitor(Client)
}

// pauseSubCmd toggles pause on the headless mpv instance.
func pauseSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.TogglePause()
}

// nextSubCmd skips to the next track in the queue.
func nextSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.SkipForward()
}

// prevSubCmd skips to the previous track in the queue.
func prevSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.SkipBackward()
}

// stopSubCmd stops playback and clears the queue, keeping mpv alive.
func stopSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.Stop()
}

// killSubCmd kills the scrobbling daemon and the headless mpv instance.
func killSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.Kill()
}

// playbackCmds returns playback control commands for the CLI.
func playbackCmds() []*cli.Command {
	return []*cli.Command{
		{
			Name:   "monitor",
			Usage:  "run the scrobbling daemon (spawned automatically by queue)",
			Hidden: true,

			Before: initSubsonicClientBeforeHook,
			Action: monitorSubCmd,
		},
		{
			Name:    "pause",
			Aliases: []string{"t"},
			Usage:   "toggle play/pause on the headless mpv instance",

			Action: pauseSubCmd,
		},
		{
			Name:    "next",
			Aliases: []string{"n"},
			Usage:   "go to the next track",

			Action: nextSubCmd,
		},
		{
			Name:    "prev",
			Aliases: []string{"p"},
			Usage:   "go to the previous track",

			Action: prevSubCmd,
		},
		{
			Name:  "stop",
			Usage: "stop playback and clear the queue (mpv keeps running)",

			Action: stopSubCmd,
		},
		{
			Name:  "kill",
			Usage: "kill the scrobbling daemon and the headless mpv instance",

			Action: killSubCmd,
		},
	}
}
