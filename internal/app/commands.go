package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/urfave/cli/v3"
)

var (
	errIDEmpty        = errors.New("id provided is empty")
	errNoArgsAccepted = errors.New("command does not accept arguments")
	errEmptyLibrary   = errors.New("library is empty")
)

func artistsSubCmd(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() > 0 {
		return errNoArgsAccepted
	}

	c, err := subsonic.NewCacheReader()
	if err != nil {
		return err
	}
	defer c.Conn.Close()

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	artists, err := c.GetArtists()
	if err != nil {
		return err
	}

	if _, err := subsonic.ProcessArtists(artists, opts); err != nil {
		return err
	}

	return nil
}

func albumsSubCmd(ctx context.Context, cmd *cli.Command) error {
	c, err := subsonic.NewCacheReader()
	if err != nil {
		return err
	}
	defer c.Conn.Close()

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	id := cmd.StringArg("id")
	if len(id) == 0 {
		albums, err := c.GetAlbums()
		if err != nil {
			return err
		}

		if _, err := subsonic.ProcessAlbums(albums, opts); err != nil {
			return err
		}

		return nil
	}

	return nil
}

func songsSubCmd(ctx context.Context, cmd *cli.Command) error {
	c, err := subsonic.NewCacheReader()
	if err != nil {
		return err
	}
	defer c.Conn.Close()

	opts := &subsonic.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
	}

	id := cmd.StringArg("id")
	if len(id) == 0 {
		songs, err := c.GetSongs()
		if err != nil {
			return err
		}

		if _, err := subsonic.ProcessSongs(songs, opts); err != nil {
			return err
		}

		return nil
	}

	return nil
}

// func interactiveSubCmd(ctx context.Context, cmd *cli.Command) error {
// 	c, err := subsonic.NewCacheReader()
// 	if err != nil {
// 		return err
// 	}
// 	defer c.Conn.Close()
//
// 	if cmd.Args().Len() > 0 {
// 		return errNoArgsAccepted
// 	}
//
// 	opts := &subsonic.FormatOptions{
// 		Color:       cmd.Bool("color"),
// 		Interactive: true,
// 	}
//
// 	artists, err := c.GetArtists()
// 	if err != nil {
// 		return err
// 	}
//
// 	artist, err := subsonic.ProcessArtists(artists, opts)
// 	if err != nil {
// 		return err
// 	}
//
// 	if len(artist) == 0 {
// 		return nil
// 	}
//
// 	albums, err := c.GetAlbumsByArtist(artist)
// 	if err != nil {
// 		return err
// 	}
//
// 	album, err := subsonic.ProcessAlbums(albums, opts)
// 	if err != nil {
// 		return err
// 	}
//
// 	if len(album) == 0 {
// 		return nil
// 	}
//
// 	songs, err := c.GetSongsByAlbum(album)
// 	if err != nil {
// 		return err
// 	}
//
// 	song, err := subsonic.ProcessSongs(songs, opts)
// 	if err != nil {
// 		return err
// 	}
//
// 	fmt.Println(song)
//
// 	return nil
// 	//
// 	// if len(track) == 0 {
// 	// 	return nil
// 	// }
// 	//
// 	// urls, err := Client.GetTrackURLs(track)
// 	// if err != nil {
// 	// 	return err
// 	// }
// 	//
// 	// return player.Queue(urls)
// }

// func queueSubCmd(ctx context.Context, cmd *cli.Command) error {
// 	id := cmd.StringArg("id")
// 	if len(id) == 0 {
// 		return errIDEmpty
// 	}
//
// 	urls, err := Client.GetTrackURLs(id)
// 	if err != nil {
// 		return err
// 	}
//
// 	Logger.Debug("track URLs found", slog.Any("urls", urls))
//
// 	return player.Queue(urls)
// }

// func scrobbleSubCmd(ctx context.Context, cmd *cli.Command) error {
// 	id := cmd.StringArg("id")
// 	if len(id) == 0 {
// 		return errIDEmpty
// 	}
//
// 	ids, err := Client.GetTrackIDs(id)
// 	if err != nil {
// 		return err
// 	}
//
// 	// Send off submissions, order doesn't matter
// 	var wg sync.WaitGroup
//
// 	wg.Add(len(ids))
// 	for _, i := range ids {
// 		go func(i string) {
// 			defer wg.Done()
// 			_ = Client.Scrobble(i)
// 		}(i)
// 	}
// 	wg.Wait()
//
// 	return nil
// }

// func monitorSubCmd(ctx context.Context, cmd *cli.Command) error {
// 	return player.Monitor()
// }

func pingSubCmd(ctx context.Context, cmd *cli.Command) error {
	resp, err := Client.Ping()
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Printf("· Status: %s\n", resp.SubsonicResponse.Status)
	fmt.Printf("· User: %s\n", Client.Username)
	fmt.Printf("· Server: %s\n", resp.SubsonicResponse.Type)
	fmt.Printf("· Server Version: %s\n", resp.SubsonicResponse.Version)
	fmt.Printf("· API Version: %s\n", resp.SubsonicResponse.ServerVersion)

	return nil
}

func syncSubCmd(ctx context.Context, cmd *cli.Command) error {
	ro, err := subsonic.NewCacheReader()
	if err != nil {
		return err
	}
	defer ro.Conn.Close()

	rw, err := subsonic.NewCacheWriter()
	if err != nil {
		return err
	}
	defer rw.Conn.Close()

	forceSync := cmd.Bool("force")

	artists, err := Client.GetLibraryArtists2()
	if err != nil {
		return err
	}

	if len(artists) == 0 {
		return errEmptyLibrary
	}

	totalArtists := len(artists)
	totalAlbums := 0
	totalSongs := 0

	start := time.Now() // start execution timer

	for _, a := range artists {
		fmt.Printf("\033[2K\rsyncing artist %s", a.Name)

		shouldSyncArtist, err := ro.ShouldSync(a.ID)
		if err != nil {
			return err
		}

		if shouldSyncArtist || forceSync {
			if err := rw.UpsertArtist(a); err != nil {
				return err
			}
		}

		albums, err := Client.GetArtistAlbums2(a.ID)
		if err != nil {
			return err
		}

		totalAlbums = totalAlbums + len(albums)

		for _, r := range albums {
			shouldSyncAlbum, err := ro.ShouldSync(r.ID)
			if err != nil {
				return err
			}

			if shouldSyncAlbum || forceSync {
				if err := rw.UpsertAlbum(r); err != nil {
					return err
				}
			}

			songs, err := Client.GetAlbumSongs2(r.ID)
			if err != nil {
				return err
			}

			totalSongs = totalSongs + len(songs)

			for _, s := range songs {
				shouldSyncSong, err := ro.ShouldSync(s.ID)
				if err != nil {
					return err
				}

				if shouldSyncSong || forceSync {
					if err := rw.UpsertSong(s); err != nil {
						return err
					}
				}
			}
		}
	}

	end := time.Since(start)

	fmt.Printf("\033[2K\r")
	fmt.Printf("\nSync complete. Took %s.\n\n", end.Round(100*time.Millisecond))
	fmt.Printf("# Artists: %d\n", totalArtists)
	fmt.Printf("# Albums: %d\n", totalAlbums)
	fmt.Printf("# Songs: %d\n", totalSongs)

	return nil
}
