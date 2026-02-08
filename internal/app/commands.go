package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/urfave/cli/v3"
)

var (
	errIDEmpty        = errors.New("id provided is empty")
	errNoArgsAccepted = errors.New("command does not accept arguments")
	errEmptyLibrary   = errors.New("library is empty")
)

func isArtistID(s string) bool {
	return len(s) > 3 && s[:3] == "ar-"
}

func isAlbumID(s string) bool {
	return len(s) > 3 && s[:3] == "al-"
}

func isSongID(s string) bool {
	return len(s) > 3 && s[:3] == "tr-"
}

func artistsSubCmd(ctx context.Context, cmd *cli.Command) error {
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

	query := cmd.StringArg("query")
	var artists []subsonic.Artist

	if len(query) != 0 {
		Logger.Debug("searching for artist", slog.String("query", query))
		// artists, err = c.SearchArtists(query)
	} else {
		artists, err = c.GetArtists()
	}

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

	query := cmd.StringArg("query")
	var albums []subsonic.Album

	if len(query) != 0 {
		if isArtistID(query) {
			albums, err = c.GetAlbumsByArtist(query)
		} else {
			// albums, err = c.SearchAlbums(query)
		}
	} else {
		albums, err = c.GetAlbums()
	}

	if err != nil {
		return err
	}

	if _, err := subsonic.ProcessAlbums(albums, opts); err != nil {
		return err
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

	query := cmd.StringArg("query")
	var songs []subsonic.Song

	if len(query) != 0 {
		if isAlbumID(query) {
			songs, err = c.GetSongsByAlbum(query)
		} else {
			// songs, err = c.SearchSongs(query)
		}
	} else {
		songs, err = c.GetSongs()
	}

	if err != nil {
		return err
	}

	if _, err := subsonic.ProcessSongs(songs, opts); err != nil {
		return err
	}

	return nil
}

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

	artists, err := Client.GetLibraryArtists()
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

	syncID, err := rw.IncrementSyncID()
	if err != nil {
		return err
	}

	for _, ar := range artists {
		fmt.Printf("\033[2K\rsyncing artist %s", ar.Name)

		if err := rw.UpsertArtist(ar, syncID); err != nil {
			return err
		}

		albums, err := Client.GetArtistAlbums(ar.ID)
		if err != nil {
			return err
		}

		totalAlbums = totalAlbums + len(albums)

		for _, al := range albums {
			if err := rw.UpsertAlbum(al, syncID); err != nil {
				return err
			}

			songs, err := Client.GetAlbumSongs(al.ID)
			if err != nil {
				return err
			}

			totalSongs = totalSongs + len(songs)

			for _, tr := range songs {
				if err := rw.UpsertSong(tr, syncID); err != nil {
					return err
				}
			}
		}
	}

	if err := rw.PruneCache(syncID); err != nil {
		return err
	}

	end := time.Since(start)

	fmt.Printf("\033[2K\r")
	fmt.Printf("\nSync complete. Took %s.\n\n", end.Round(100*time.Millisecond))
	fmt.Printf("# Artists: %d\n", totalArtists)
	fmt.Printf("# Albums: %d\n", totalAlbums)
	fmt.Printf("# Songs: %d\n", totalSongs)

	return nil
}
