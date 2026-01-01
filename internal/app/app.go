// Package app handles CLI entrypoint
package app

import (
	"context"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"

	"github.com/mstcl/aquamarine/internal/config"
	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/urfave/cli/v3"
)

var (
	Client            *subsonic.Client
	Logger            *slog.Logger
	DefaultConfigPath string
)

func getDefaultConfigPath() string {
	u, _ := user.Current()
	configPath, _ := filepath.Abs(
		filepath.Join(u.HomeDir, ".config", "aquamarine", "config.json"),
	)

	return configPath
}

func init() {
	DefaultConfigPath = getDefaultConfigPath()
}

func SyncFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "sync",
		Value:    false,
		Aliases:  []string{"s"},
		Usage:    "sync the cache",
		Category: "general",
	}
}

func QuietFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "quiet",
		Value:    false,
		Aliases:  []string{"q"},
		Usage:    "suppress printing to stdout",
		Category: "output",
	}
}

func JSONFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "json",
		Value:    false,
		Aliases:  []string{"j"},
		Usage:    "print as JSON (default prints an ASCII table)",
		Category: "output",
	}
}

func ColorFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "color",
		Value:    true,
		Aliases:  []string{"p"},
		Usage:    "colorized output with ANSI escape codes",
		Category: "output",
	}
}

func ConfigFlag() *cli.StringFlag {
	return &cli.StringFlag{
		Name:     "config",
		Value:    DefaultConfigPath,
		Aliases:  []string{"c"},
		Usage:    "path to config file",
		Category: "general",
	}
}

func Start() error {
	cmd := &cli.Command{
		Name:  "aquamarine",
		Usage: "a tiny headless subsonic client",
		Flags: []cli.Flag{
			ConfigFlag(),
		},
		Commands: []*cli.Command{
			{
				Name:    "interactive",
				Aliases: []string{"i"},
				Usage:   "interactive mode with fzf (requires fzf executable on PATH)",
				Action:  interactiveSubCmd,
				Flags: []cli.Flag{
					ColorFlag(),
					SyncFlag(),
				},
			},
			{
				Name:    "artists",
				Aliases: []string{"a"},
				Usage:   "list all artists in the library",
				Action:  artistsSubCmd,
				Flags: []cli.Flag{
					SyncFlag(),
					QuietFlag(),
					JSONFlag(),
				},
			},
			{
				Name:    "albums",
				Aliases: []string{"r"},
				Usage:   "list all albums for an artist ID",
				Action:  albumsSubCmd,
				Flags: []cli.Flag{
					SyncFlag(),
					QuietFlag(),
					JSONFlag(),
				},
			},
			{
				Name:    "tracks",
				Aliases: []string{"t"},
				Usage:   "list all tracks for an album ID",
				Action:  tracksSubCmd,
				Flags: []cli.Flag{
					SyncFlag(),
					QuietFlag(),
					JSONFlag(),
				},
			},
			{
				Name:    "queue",
				Aliases: []string{"q"},
				Usage:   "queue album or track ID", // TODO: add artist queue
				Action:  queueSubCmd,
			},
			{
				Name:    "scrobble",
				Aliases: []string{"s"},
				Usage:   "scrobble album or track ID", // TODO: add artist scrobble
				Action:  scrobbleSubCmd,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return err
	}

	return nil
}

func initClient(_ context.Context, cmd *cli.Command) error {
	config, err := config.Parse(cmd.String("config"))
	if err != nil {
		return err
	}

	Logger.Debug("configuration parsed", slog.Any("config", config))

	Client = &subsonic.Client{
		Username: config.Username,
		Password: config.Password,
		Host:     config.Host,
	}

	return nil
}
