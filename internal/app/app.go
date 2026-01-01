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
		Usage:    "sync the cache",
		Aliases:  []string{"s"},
		Category: "general",
		Value:    false,
	}
}

func JSONFlag() *cli.BoolFlag {
	return &cli.BoolFlag{
		Name:     "json",
		Usage:    "print as JSON (default prints an ASCII table)",
		Aliases:  []string{"j"},
		Category: "output",
		Value:    false,
	}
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
		Name:     "config",
		Usage:    "path to config file",
		Aliases:  []string{"c"},
		Category: "general",
		Value:    DefaultConfigPath,
	}
}

func Start() error {
	cmd := &cli.Command{
		Name:  "aquamarine",
		Usage: "a tiny headless subsonic client",
		Flags: []cli.Flag{
			ConfigFlag(),
		},
		DefaultCommand: "interactive",
		Commands: []*cli.Command{
			{
				Name:    "interactive",
				Usage:   "interactive mode with fzf (requires fzf executable on PATH)",
				Aliases: []string{"i"},

				Before: initClientBeforeHook,
				Action: interactiveSubCmd,

				UseShortOptionHandling: true,
				Flags: []cli.Flag{
					ColorFlag(),
					SyncFlag(),
				},
			},
			{
				Name:     "artists",
				Usage:    "list all artists in the library",
				Aliases:  []string{"a"},
				Category: "list",

				Before: initClientBeforeHook,
				Action: artistsSubCmd,

				Flags: []cli.Flag{
					SyncFlag(),
					JSONFlag(),
				},
				UseShortOptionHandling: true,
			},
			{
				Name:     "albums",
				Usage:    "list all albums for an artist ID",
				Aliases:  []string{"r"},
				Category: "list",

				ArgsUsage: "<artist id>",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "id"},
				},

				Before: initClientBeforeHook,
				Action: albumsSubCmd,

				Flags: []cli.Flag{
					SyncFlag(),
					JSONFlag(),
				},
				UseShortOptionHandling: true,
			},
			{
				Name:     "tracks",
				Usage:    "list all tracks for an album ID",
				Aliases:  []string{"t"},
				Category: "list",

				ArgsUsage: "<album id>",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "id"},
				},

				Before: initClientBeforeHook,
				Action: tracksSubCmd,

				Flags: []cli.Flag{
					SyncFlag(),
					JSONFlag(),
				},
				UseShortOptionHandling: true,
			},
			{
				Name:    "queue",
				Usage:   "queue album or track ID", // TODO: add artist queue
				Aliases: []string{"q"},

				ArgsUsage: "<album/track id>",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "id"},
				},

				Before: initClientBeforeHook,
				Action: queueSubCmd,
			},
			{
				Name:      "scrobble",
				Aliases:   []string{"s"},
				ArgsUsage: "<album/track id>",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "id"},
				},
				Usage:  "scrobble album or track ID", // TODO: add artist scrobble
				Before: initClientBeforeHook,
				Action: scrobbleSubCmd,
			},
			{
				Name:    "monitor",
				Usage:   "Run monitor daemon to scrobble automatically",
				Aliases: []string{"s"},

				Before: initClientBeforeHook,
				Action: monitorSubCmd,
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
