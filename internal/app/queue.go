package app

import (
	"context"
	"errors"
	"strings"

	"github.com/mstcl/aquamarine/v2/internal/player"
	"github.com/mstcl/aquamarine/v2/internal/renderer"
	"github.com/mstcl/aquamarine/v2/internal/store"

	"github.com/urfave/cli/v3"
)

var errInvalidQueueID = errors.New("id must be an album (`al-...`) or a track (`tr-...`)")

// resolveQueueURLs turns an album or track id into mpv-streamable urls.
func resolveQueueURLs(id string) ([]string, error) {
	switch {
	case isAlbumID(id), isSongID(id):
		return Client.GetTrackURLs(id)
	default:
		return nil, errInvalidQueueID
	}
}

// interactiveQueue runs an fzf cascade: albums first, then songs, and
// returns the selected track ids.
func interactiveQueue() ([]string, error) {
	r, err := store.NewReader()
	if err != nil {
		return nil, err
	}
	defer r.Conn.Close()

	albums, err := r.GetAlbums()
	if err != nil {
		return nil, err
	}

	albumOut, err := renderer.FzfAlbumsView(renderer.FormatAlbumsForFzf(albums))
	if err != nil {
		return nil, err
	}

	if len(albumOut) == 0 {
		return nil, nil
	}

	songs, err := r.GetSongsByAlbum(strings.Fields(albumOut)[0])
	if err != nil {
		return nil, err
	}

	songOut, err := renderer.FzfSongsView(renderer.FormatSongsForFzf(songs))
	if err != nil {
		return nil, err
	}

	return strings.Fields(songOut), nil
}

// queueSubCmd queues an album or track to the headless mpv instance. Without
// an argument an interactive fzf picker is shown.
func queueSubCmd(ctx context.Context, cmd *cli.Command) error {
	ids := []string{cmd.StringArg("id")}

	if len(ids[0]) == 0 {
		var err error

		ids, err = interactiveQueue()
		if err != nil {
			return err
		}

		if len(ids) == 0 {
			return nil
		}
	}

	var urls []string

	for _, id := range ids {
		u, err := resolveQueueURLs(id)
		if err != nil {
			return err
		}

		urls = append(urls, u...)
	}

	if err := player.Queue(urls); err != nil {
		return err
	}

	return player.EnsureMonitor()
}
