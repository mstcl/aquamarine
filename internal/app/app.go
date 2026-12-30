// Package app handles CLI entrypoint
package app

import (
	"context"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"

	"github.com/mstcl/aquamarine/v2/internal/config"
	"github.com/mstcl/aquamarine/v2/internal/subsonic"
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

func ColorFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "color",
		Usage:    "colorized output with ANSI escape codes",
		Aliases:  []string{"p"},
		Category: "output",
		Value:    true,
	}
}

func ConfigFlag() *cli.StringFlag {
	return &cli.StringFlag{
		Name:    "config",
		Usage:   "path to config file",
		Aliases: []string{"c"},
		Value:   DefaultConfigPath,
	}
}

func IDFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "id",
		Usage:    "prepend the artist/album/track id column",
		Category: "output",
	}
}

func Start() error {
	cmd := &cli.Command{
		Name:  "aquamarine",
		Usage: "a tiny headless subsonic client",
		Flags: []cli.Flag{
			ConfigFlag(),
		},
		// DefaultCommand: "interactive",
		Commands: []*cli.Command{
			{
				Name:    "list",
				Aliases: []string{"ls"},
				Commands: []*cli.Command{
					{
						Name:      "artists",
						Aliases:   []string{"ar"},
						Usage:     "list all artists in the library",
						ArgsUsage: "[search query]",

						Arguments: []cli.Argument{
							&cli.StringArg{Name: "query"},
						},

						Flags:  []cli.Flag{IDFlag()},
						Action: artistsSubCmd,
					},
					{
						Name:      "albums",
						Aliases:   []string{"al"},
						Usage:     "list all albums or search albums by name",
						ArgsUsage: "[ar-<artist id> | search query]",

						Arguments: []cli.Argument{
							&cli.StringArg{Name: "query"},
						},

						Flags:  []cli.Flag{IDFlag()},
						Action: albumsSubCmd,
					},
					{
						Name:      "songs",
						Aliases:   []string{"s", "tr"},
						Usage:     "list all songs or search songs by title",
						ArgsUsage: "[al-<album id> | search query]",

						Arguments: []cli.Argument{
							&cli.StringArg{Name: "query"},
						},

						Flags:  []cli.Flag{IDFlag()},
						Action: songsSubCmd,
					},
				},
			},
			{
				Name: "sync",

				Before: initSubsonicClientBeforeHook,
				Action: syncSubCmd,

				UseShortOptionHandling: true,
			},
			{
				Name:      "queue",
				Aliases:   []string{"q"},
				Usage:     "queue an album or track to mpv (interactive picker if no id)",
				ArgsUsage: "[al-<album id> | tr-<track id>]",

				Arguments: []cli.Argument{
					&cli.StringArg{Name: "id"},
				},

				Before: initSubsonicClientBeforeHook,
				Action: queueSubCmd,
			},
			{
				Name:    "status",
				Aliases: []string{"st"},
				Usage:   "server status, cache freshness, and player liveness",

				Before: initSubsonicClientBeforeHook,
				Action: pingSubCmd,
			},
		},
	}

	cmd.Commands = append(cmd.Commands, playbackCmds()...)

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return err
	}

	return nil
}

func initSubsonicClientBeforeHook(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	if err := initSubsonicClient(ctx, cmd); err != nil {
		return nil, err
	}

	return nil, nil
}

func initSubsonicClient(_ context.Context, cmd *cli.Command) error {
	config, err := config.Parse(cmd.String("config"))
	if err != nil {
		return err
	}

	Logger.Debug(
		"configuration parsed",
		slog.Group(
			"config",
			slog.String("username", config.Username),
			slog.String("password", "*****"),
			slog.String("host", config.Host),
		),
	)

	Client = &subsonic.Client{
		Username: config.Username,
		Password: config.Password,
		Host:     config.Host,
	}

	return nil
}
