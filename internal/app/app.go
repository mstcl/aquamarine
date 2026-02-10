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

						Before: initClientBeforeHook,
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

						Before: initClientBeforeHook,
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

						Before: initClientBeforeHook,
						Action: songsSubCmd,
					},
				},
			},
			{
				Name: "sync",

				Before: initClientBeforeHook,
				Action: syncSubCmd,

				UseShortOptionHandling: true,
			},
			{
				Name:    "ping",
				Usage:   "print server info (used to test connection)",
				Aliases: []string{"p"},

				Before: initClientBeforeHook,
				Action: pingSubCmd,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return err
	}

	return nil
}

func initClientBeforeHook(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	if err := initClient(ctx, cmd); err != nil {
		return nil, err
	}

	return nil, nil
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
