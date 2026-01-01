package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/mstcl/aquamarine/internal/player"
	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/urfave/cli/v3"
)

func artistsSubCmd(ctx context.Context, cmd *cli.Command) error {
	if err := initClient(ctx, cmd); err != nil {
		return err
	}

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Quiet:       cmd.Bool("quiet"),
		Color:       false,
		Interactive: false,
	}

	if _, err := Client.GetLibraryArtists(cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func albumsSubCmd(ctx context.Context, cmd *cli.Command) error {
	if err := initClient(ctx, cmd); err != nil {
		return err
	}

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Quiet:       cmd.Bool("quiet"),
		Color:       false,
		Interactive: false,
	}

	artistID := cmd.Args().Get(0)

	if _, err := Client.GetArtistAlbums(artistID, cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func tracksSubCmd(ctx context.Context, cmd *cli.Command) error {
	if err := initClient(ctx, cmd); err != nil {
		return err
	}

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Quiet:       cmd.Bool("quiet"),
		Color:       false,
		Interactive: false,
	}

	albumID := cmd.Args().Get(0)

	if _, err := Client.GetAlbumTracks(albumID, cmd.Bool("sync"), opts); err != nil {
		return err
	}

	return nil
}

func queueSubCmd(ctx context.Context, cmd *cli.Command) error {
	if err := initClient(ctx, cmd); err != nil {
		return err
	}

	id := cmd.Args().Get(0)

	urls, err := Client.GetTrackURLs(id)
	if err != nil {
		return err
	}

	Logger.Debug("track URLs found", slog.Any("urls", urls))

	return player.Start(urls)
}

func scrobbleSubCmd(ctx context.Context, cmd *cli.Command) error {
	if err := initClient(ctx, cmd); err != nil {
		return err
	}

	id := cmd.Args().Get(0)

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
	if err := initClient(ctx, cmd); err != nil {
		return err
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

	player.Start(urls)

	return nil
}
