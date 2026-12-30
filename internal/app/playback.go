package app

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/mstcl/aquamarine/v2/internal/player"
	"github.com/mstcl/aquamarine/v2/internal/store"
	"github.com/urfave/cli/v3"
)

// monitorSubCmd runs the scrobbling daemon, blocking until mpv exits.
func monitorSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.RunMonitor(Client)
}

// formatPosition renders a playback position in seconds as m:ss.
func formatPosition(seconds float64) string {
	const secsPerMin = 60

	total := int(seconds)

	return fmt.Sprintf("%d:%02d", total/secsPerMin, total%secsPerMin)
}

// toggleSubCmd toggles pause on the headless mpv instance.
func toggleSubCmd(ctx context.Context, cmd *cli.Command) error {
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

// nowSubCmd prints what mpv is currently playing.
func nowSubCmd(ctx context.Context, cmd *cli.Command) error {
	state, err := player.GetPlaybackSnapshot()
	if err != nil {
		return err
	}

	if state.Idle || state.SongID == "" {
		fmt.Println("Nothing playing.")

		return nil
	}

	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	song, err := r.GetSong(state.SongID)
	if err != nil {
		return err
	}

	status := "playing"
	if state.Paused {
		status = "paused"
	}

	track := strconv.Itoa(song.Track)
	if song.DiscNumber > 1 {
		track = fmt.Sprintf("%d-%d", song.Track, song.DiscNumber)
	}

	rows := [][]string{
		{"Track", track},
		{"Title", song.Title},
		{"Album", song.ParentName},
		{"Artist", song.ArtistName},
		{"Genre", song.Genre},
		{"Year", strconv.Itoa(song.Year)},
		{
			"Duration",
			fmt.Sprint(time.Duration(song.Duration * int(time.Second))),
		},
		{"Bitrate", strconv.Itoa(song.BitRate) + "Kbps"},
		{"Format", song.Suffix},
		{"Position", formatPosition(state.Position) + " / " + status},
	}

	width := 0
	for _, row := range rows {
		if len(row[0]) > width {
			width = len(row[0])
		}
	}

	fmt.Println()

	for _, row := range rows {
		fmt.Printf("%*s  %s\n", width, row[0], row[1])
	}

	fmt.Println()

	return nil
}

// mediaCmd returns the media playback parent command with its controls.
func mediaCmd() *cli.Command {
	return &cli.Command{
		Name:  "media",
		Usage: "control playback on the headless mpv instance",
		Commands: []*cli.Command{
			{
				Name:    "toggle",
				Aliases: []string{"t", "pp"},
				Usage:   "toggle play/pause",

				Action: toggleSubCmd,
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
			{
				Name:    "now",
				Aliases: []string{"np"},
				Usage:   "show what is currently playing",

				Action: nowSubCmd,
			},
		},
	}
}

// playbackCmds returns top-level playback commands.
func playbackCmds() []*cli.Command {
	return []*cli.Command{
		{
			Name:   "monitor",
			Usage:  "run the scrobbling daemon (spawned automatically by queue)",
			Hidden: true,

			Before: initSubsonicClientBeforeHook,
			Action: monitorSubCmd,
		},
		mediaCmd(),
	}
}
