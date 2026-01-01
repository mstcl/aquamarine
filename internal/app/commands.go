package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/mstcl/aquamarine/internal/player"
	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/urfave/cli/v3"
)

var (
	errIDEmpty        = errors.New("id provided is empty")
	errNoArgsAccepted = errors.New("command does not accept arguments")
)

func artistsSubCmd(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() > 0 {
		return errNoArgsAccepted
	}

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	if _, err := Client.GetLibraryArtists(cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func albumsSubCmd(ctx context.Context, cmd *cli.Command) error {
	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	id := cmd.StringArg("id")
	if len(id) == 0 {
		return errIDEmpty
	}

	if _, err := Client.GetArtistAlbums(id, cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func tracksSubCmd(ctx context.Context, cmd *cli.Command) error {
	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	id := cmd.StringArg("id")
	if len(id) == 0 {
		return errIDEmpty
	}

	if _, err := Client.GetAlbumTracks(id, cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func queueSubCmd(ctx context.Context, cmd *cli.Command) error {
	id := cmd.StringArg("id")
	if len(id) == 0 {
		return errIDEmpty
	}

	urls, err := Client.GetTrackURLs(id)
	if err != nil {
		return err
	}

	Logger.Debug("track URLs found", slog.Any("urls", urls))

	return player.Queue(urls)
}

func scrobbleSubCmd(ctx context.Context, cmd *cli.Command) error {
	id := cmd.StringArg("id")
	if len(id) == 0 {
		return errIDEmpty
	}

	ids, err := Client.GetTrackIDs(id)
	if err != nil {
		return err
	}

	// Send off submissions, order doesn't matter
	var wg sync.WaitGroup

	wg.Add(len(ids))
	for _, i := range ids {
		go func(i string) {
			defer wg.Done()
			_ = Client.Scrobble(i)
		}(i)
	}
	wg.Wait()

	return nil
}

func interactiveSubCmd(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() > 0 {
		return errNoArgsAccepted
	}

	opts := &subsonic.FormatOptions{
		Color:       cmd.Bool("color"),
		Interactive: true,
	}

	artist, err := Client.GetLibraryArtists(cmd.Bool("sync"), opts)
	if err != nil {
		return err
	}

	if len(artist) == 0 {
		return nil
	}

	album, err := Client.GetArtistAlbums(artist, cmd.Bool("sync"), opts)
	if err != nil {
		return err
	}

	if len(album) == 0 {
		return nil
	}

	track, err := Client.GetAlbumTracks(album, cmd.Bool("sync"), opts)
	if err != nil {
		return err
	}

	if len(track) == 0 {
		return nil
	}

	urls, err := Client.GetTrackURLs(track)
	if err != nil {
		return err
	}

	return player.Queue(urls)
}

func monitorSubCmd(ctx context.Context, cmd *cli.Command) error {
	return player.Monitor()
}
