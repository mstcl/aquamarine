package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/mstcl/aquamarine/v2/internal/db"
	"github.com/mstcl/aquamarine/v2/internal/subsonic"
)

// Helper functions to convert Go types to sql.Null types.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullInt64(i int64) sql.NullInt64 {
	return sql.NullInt64{Int64: i, Valid: true}
}

func nullBool(b bool) sql.NullBool {
	return sql.NullBool{Bool: b, Valid: true}
}

// IncrementSyncID increments sync ID by one and returns the value.
func (w *Writer) IncrementSyncID() (int64, error) {
	ctx := context.Background()

	syncID, err := w.Queries.IncrementSyncID(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to increment sync id: %w", err)
	}

	if !syncID.Valid {
		return 0, nil
	}

	return syncID.Int64, nil
}

// UpsertArtist stores an artist in the index.
func (w *Writer) UpsertArtist(artist subsonic.Artist, syncID int64) error {
	ctx := context.Background()

	err := w.Queries.UpsertArtist(ctx, db.UpsertArtistParams{
		ID:         artist.ID,
		Name:       artist.Name,
		SyncID:     nullInt64(syncID),
		AlbumCount: int64(artist.AlbumCount),
	})
	if err != nil {
		return fmt.Errorf("failed to upsert artist: %w", err)
	}

	return nil
}

// GetArtists retrieves all artists from the index.
func (r *Reader) GetArtists() ([]subsonic.Artist, error) {
	ctx := context.Background()

	rows, err := r.Queries.GetArtists(ctx)
	if err != nil {
		return nil, err
	}

	artists := make([]subsonic.Artist, len(rows))
	for i, row := range rows {
		artists[i] = subsonic.Artist{
			ID:         row.Artist.ID,
			Name:       row.Artist.Name,
			AlbumCount: int(row.Artist.AlbumCount),
			SongCount:  int(row.SongCount),
		}
	}

	return artists, nil
}

func (r *Reader) SearchArtists(query string) ([]subsonic.Artist, error) {
	ctx := context.Background()

	rows, err := r.Queries.SearchArtists(ctx, sql.NullString{
		String: query,
		Valid:  true,
	})
	if err != nil {
		return nil, err
	}

	artists := make([]subsonic.Artist, len(rows))
	for i, row := range rows {
		artists[i] = subsonic.Artist{
			ID:         row.Artist.ID,
			Name:       row.Artist.Name,
			AlbumCount: int(row.Artist.AlbumCount),
			SongCount:  int(row.SongCount),
		}
	}

	return artists, nil
}

// UpsertAlbum stores an album in the index.
func (w *Writer) UpsertAlbum(album subsonic.Album, syncID int64) error {
	ctx := context.Background()

	err := w.Queries.UpsertAlbum(ctx, db.UpsertAlbumParams{
		ID:        album.ID,
		Parent:    album.Parent, // Parent is the artist ID
		Name:      album.Name,
		Genre:     nullString(album.Genre),
		Year:      nullInt64(int64(album.Year)),
		SongCount: nullInt64(int64(album.SongCount)),
		Duration:  nullInt64(int64(album.Duration)),
		SyncID:    nullInt64(syncID),
	})
	if err != nil {
		return fmt.Errorf("failed to update album: %w", err)
	}

	return nil
}

// GetAlbums retrieves all albums from the index.
func (r *Reader) GetAlbums() ([]subsonic.Album, error) {
	ctx := context.Background()

	rows, err := r.Queries.GetAlbums(ctx)
	if err != nil {
		return nil, err
	}

	albums := make([]subsonic.Album, len(rows))
	for i, row := range rows {
		albums[i] = toAlbum(row.Album, row.Artist)
	}

	return albums, nil
}

// GetAlbumsByArtist retrieves all albums from the index.
func (r *Reader) GetAlbumsByArtist(id string) ([]subsonic.Album, error) {
	ctx := context.Background()

	rows, err := r.Queries.GetAlbumsByArtist(ctx, id)
	if err != nil {
		return nil, err
	}

	albums := make([]subsonic.Album, len(rows))
	for idx, row := range rows {
		albums[idx] = toAlbum(row.Album, row.Artist)
	}

	return albums, nil
}

// SearchAlbums retrieves all albums from the index based on query on artist name or album name.
func (r *Reader) SearchAlbums(query string) ([]subsonic.Album, error) {
	ctx := context.Background()

	rows, err := r.Queries.SearchAlbums(ctx, sql.NullString{
		String: query,
		Valid:  true,
	})
	if err != nil {
		return nil, err
	}

	albums := make([]subsonic.Album, len(rows))
	for idx, row := range rows {
		albums[idx] = toAlbum(row.Album, row.Artist)
	}

	return albums, nil
}

// UpsertSong stores a song in the index.
func (w *Writer) UpsertSong(song subsonic.Song, syncID int64) error {
	ctx := context.Background()

	// First try to create, if fails due to constraint, update instead
	err := w.Queries.UpsertSong(ctx, db.UpsertSongParams{
		ID:         song.ID,
		Parent:     song.Parent,
		Suffix:     nullString(song.Suffix),
		Title:      song.Title,
		Type:       nullString(song.Type),
		Track:      nullInt64(int64(song.Track)),
		DiscNumber: nullInt64(int64(song.DiscNumber)),
		BitRate:    nullInt64(int64(song.BitRate)),
		Duration:   nullInt64(int64(song.Duration)),
		Size:       nullInt64(int64(song.Size)),
		IsDir:      nullBool(song.IsDir),
		SyncID:     nullInt64(syncID),
	})
	if err != nil {
		return fmt.Errorf("failed to update song: %w", err)
	}

	return nil
}

// GetSongs retrieves all songs from the index.
func (r *Reader) GetSongs() ([]subsonic.Song, error) {
	ctx := context.Background()

	rows, err := r.Queries.GetSongs(ctx)
	if err != nil {
		return nil, err
	}

	songs := make([]subsonic.Song, len(rows))
	for idx, row := range rows {
		songs[idx] = toSong(row.Song, row.Album, row.Artist)
	}

	return songs, nil
}

func (r *Reader) GetSongsByAlbum(id string) ([]subsonic.Song, error) {
	ctx := context.Background()

	rows, err := r.Queries.GetSongsByAlbum(ctx, id)
	if err != nil {
		return nil, err
	}

	songs := make([]subsonic.Song, len(rows))
	for idx, row := range rows {
		songs[idx] = toSong(row.Song, row.Album, row.Artist)
	}

	return songs, nil
}

func (r *Reader) SearchSongs(query string) ([]subsonic.Song, error) {
	ctx := context.Background()

	rows, err := r.Queries.SearchSongs(ctx, sql.NullString{
		String: query,
		Valid:  true,
	})
	if err != nil {
		return nil, err
	}

	songs := make([]subsonic.Song, len(rows))
	for idx, row := range rows {
		songs[idx] = toSong(row.Song, row.Album, row.Artist)
	}

	return songs, nil
}

// GetSong retrieves a single song (with its album and artist names) from
// the index.
func (r *Reader) GetSong(id string) (subsonic.Song, error) {
	ctx := context.Background()

	row, err := r.Queries.GetSong(ctx, id)
	if err != nil {
		return subsonic.Song{}, fmt.Errorf("failed to get song %s: %w", id, err)
	}

	song := toSong(row.Song, row.Album, row.Artist)

	if row.Genre.Valid {
		song.Genre = row.Genre.String
	}

	if row.Year.Valid {
		song.Year = int(row.Year.Int64)
	}

	return song, nil
}

// GetLastSyncTime returns the time of the most recent library sync, or a
// zero time when the cache is empty.
func (r *Reader) GetLastSyncTime() (time.Time, error) {
	ctx := context.Background()

	row, err := r.Queries.GetLastSyncTime(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get last sync time: %w", err)
	}

	if !row.Valid {
		return time.Time{}, nil
	}

	return row.Time, nil
}

func (w *Writer) Prune(syncID int64) error {
	ctx := context.Background()

	if err := w.Queries.PruneSongs(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune songs %w", err)
	}

	if err := w.Queries.PruneAlbums(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune albums %w", err)
	}

	if err := w.Queries.PruneArtists(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune artists %w", err)
	}

	return nil
}
