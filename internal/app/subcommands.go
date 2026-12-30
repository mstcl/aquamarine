package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mstcl/aquamarine/v2/internal/player"
	"github.com/mstcl/aquamarine/v2/internal/renderer"
	"github.com/mstcl/aquamarine/v2/internal/store"
	"github.com/mstcl/aquamarine/v2/internal/subsonic"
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

// artistsSubCmd returns artists or subset of artists by a search query.
func artistsSubCmd(ctx context.Context, cmd *cli.Command) error {
	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	opts := &renderer.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
		ShowID:      cmd.Bool("id"),
	}

	query := cmd.StringArg("query")

	var artists []subsonic.Artist

	if len(query) != 0 {
		artists, err = r.SearchArtists(query)
	} else {
		artists, err = r.GetArtists()
	}

	if err != nil {
		return err
	}

	if err := renderer.FormatArtistsForCLI(artists, opts); err != nil {
		return err
	}

	return nil
}

func albumsSubCmd(ctx context.Context, cmd *cli.Command) error {
	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	opts := &renderer.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
		ShowID:      cmd.Bool("id"),
	}

	query := cmd.StringArg("query")

	var albums []subsonic.Album

	if len(query) != 0 {
		if isArtistID(query) {
			albums, err = r.GetAlbumsByArtist(query)
		} else {
			albums, err = r.SearchAlbums(query)
		}
	} else {
		albums, err = r.GetAlbums()
	}

	if err != nil {
		return err
	}

	if err := renderer.FormatAlbumsForCLI(albums, opts); err != nil {
		return err
	}

	return nil
}

func songsSubCmd(ctx context.Context, cmd *cli.Command) error {
	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	opts := &renderer.FormatOptions{
		DisplayJSON: cmd.Bool("json"),
		Color:       false,
		Interactive: false,
		ShowID:      cmd.Bool("id"),
	}

	query := cmd.StringArg("query")

	var songs []subsonic.Song

	if len(query) != 0 {
		if isAlbumID(query) {
			songs, err = r.GetSongsByAlbum(query)
		} else {
			songs, err = r.SearchSongs(query)
		}
	} else {
		songs, err = r.GetSongs()
	}

	if err != nil {
		return err
	}

	if err := renderer.FormatSongsForCLI(songs, opts); err != nil {
		return err
	}

	return nil
}

// maxCacheAge is how old the library cache may get before status suggests
// a resync.
const maxCacheAge = 7 * 24 * time.Hour

func pingSubCmd(ctx context.Context, cmd *cli.Command) error {
	resp, err := Client.Ping()
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("Subsonic connection")
	fmt.Printf("· Status: %s\n", resp.SubsonicResponse.Status)
	fmt.Printf("· User: %s\n", Client.Username)
	fmt.Printf("· Server: %s\n", resp.SubsonicResponse.Type)
	fmt.Printf("· Server Version: %s\n", resp.SubsonicResponse.Version)
	fmt.Printf("· API Version: %s\n", resp.SubsonicResponse.ServerVersion)

	fmt.Println()
	fmt.Println("Process")

	mpvAlive := player.MPVRunning()
	fmt.Printf("· mpv: %s", aliveStr(mpvAlive))

	if mpvAlive {
		fmt.Printf(" (socket %s)\n", player.SocketPath())
	} else {
		fmt.Println()
	}

	fmt.Printf("· monitor: %s", aliveStr(player.MonitorRunning()))
	if pid := player.MonitorPID(); pid != 0 {
		fmt.Printf(" (pid %d)\n", pid)
	} else {
		fmt.Println()
	}

	fmt.Println()
	fmt.Println("Local cache")

	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	lastSync, err := r.GetLastSyncTime()
	if err != nil {
		return err
	}

	if lastSync.IsZero() {
		fmt.Println("· Status: empty (never synced)")
		fmt.Println("  Run `aquamarine sync` to build the library cache.")
	} else {
		age := time.Since(lastSync).Round(time.Second)
		fmt.Printf("· Status: %s old (last synced at %s)\n",
			age, lastSync.Format("2006-01-02 15:04"))

		if age > maxCacheAge {
			fmt.Println("  Cache is over a week old — consider running `aquamarine sync`.")
		}
	}

	return nil
}

// aliveStr renders a liveness state as "alive"/"down".
func aliveStr(alive bool) string {
	if alive {
		return "running"
	}

	return "not running"
}

func syncSubCmd(ctx context.Context, cmd *cli.Command) error {
	r, err := store.NewReader()
	if err != nil {
		return err
	}
	defer r.Conn.Close()

	w, err := store.NewWriter()
	if err != nil {
		return err
	}
	defer w.Conn.Close()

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

	syncID, err := w.IncrementSyncID()
	if err != nil {
		return err
	}

	for _, ar := range artists {
		fmt.Printf("\033[2K\rsyncing artist %s", ar.Name)

		if err := w.UpsertArtist(ar, syncID); err != nil {
			return err
		}

		albums, err := Client.GetArtistAlbums(ar.ID)
		if err != nil {
			return err
		}

		totalAlbums = totalAlbums + len(albums)

		for _, al := range albums {
			if err := w.UpsertAlbum(al, syncID); err != nil {
				return err
			}

			songs, err := Client.GetAlbumSongs(al.ID)
			if err != nil {
				return err
			}

			totalSongs = totalSongs + len(songs)

			for _, tr := range songs {
				if err := w.UpsertSong(tr, syncID); err != nil {
					return err
				}
			}
		}
	}

	if err := w.Prune(syncID); err != nil {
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
