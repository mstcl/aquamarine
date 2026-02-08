package subsonic

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mstcl/aquamarine/internal/db"
)

// Helper functions to convert Go types to sql.Null types
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullInt64(i int64) sql.NullInt64 {
	return sql.NullInt64{Int64: i, Valid: true}
}

func nullBool(b bool) sql.NullBool {
	return sql.NullBool{Bool: b, Valid: true}
}

// -- Global Metadata --

// IncrementSyncID increments sync ID by one and returns the value
func (c *CacheWriter) IncrementSyncID() (int64, error) {
	ctx := context.Background()

	syncID, err := c.Queries.IncrementSyncID(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to increment sync id: %w", err)
	}

	if !syncID.Valid {
		return 0, nil
	}

	return syncID.Int64, nil
}

// -- Artists --

// UpsertArtist stores an artist in the index
func (c *CacheWriter) UpsertArtist(artist Artist, syncID int64) error {
	ctx := context.Background()

	err := c.Queries.UpsertArtist(ctx, db.UpsertArtistParams{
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

// GetArtist retrieves an artist from the index with all its albums
func (c *CacheReader) GetArtist(id string) (Artist, error) {
	ctx := context.Background()

	dbArtist, err := c.Queries.GetArtist(ctx, id)
	if err != nil {
		return Artist{}, err
	}

	return Artist{
		ID:         dbArtist.ID,
		Name:       dbArtist.Name,
		AlbumCount: int(dbArtist.AlbumCount),
	}, nil
}

// GetArtists retrieves all artists from the index
func (c *CacheReader) GetArtists() ([]Artist, error) {
	ctx := context.Background()

	dbArtists, err := c.Queries.GetArtists(ctx)
	if err != nil {
		return nil, err
	}

	artists := make([]Artist, len(dbArtists))
	for i, dbArtist := range dbArtists {
		artists[i] = Artist{
			ID:         dbArtist.ID,
			Name:       dbArtist.Name,
			AlbumCount: int(dbArtist.AlbumCount),
		}
	}

	return artists, nil
}

// -- Albums --

func albumFromDB(dbAlbum db.GetAlbumRow) Album {
	year := 0
	if dbAlbum.Year.Valid {
		year = int(dbAlbum.Year.Int64)
	}

	songCount := 0
	if dbAlbum.SongCount.Valid {
		songCount = int(dbAlbum.SongCount.Int64)
	}

	duration := 0
	if dbAlbum.Duration.Valid {
		duration = int(dbAlbum.Duration.Int64)
	}

	genre := ""
	if dbAlbum.Genre.Valid {
		genre = dbAlbum.Genre.String
	}

	return Album{
		ID:         dbAlbum.ID,
		Parent:     dbAlbum.Parent,
		ParentName: dbAlbum.ParentName,
		Name:       dbAlbum.Name,
		Genre:      genre,
		Year:       year,
		SongCount:  songCount,
		Duration:   duration,
	}
}

func albumFromGetAlbumsRow(dbAlbum db.GetAlbumsRow) Album {
	year := 0
	if dbAlbum.Year.Valid {
		year = int(dbAlbum.Year.Int64)
	}

	songCount := 0
	if dbAlbum.SongCount.Valid {
		songCount = int(dbAlbum.SongCount.Int64)
	}

	duration := 0
	if dbAlbum.Duration.Valid {
		duration = int(dbAlbum.Duration.Int64)
	}

	genre := ""
	if dbAlbum.Genre.Valid {
		genre = dbAlbum.Genre.String
	}

	return Album{
		ID:         dbAlbum.ID,
		Parent:     dbAlbum.Parent,
		ParentName: dbAlbum.ParentName,
		Name:       dbAlbum.Name,
		Genre:      genre,
		Year:       year,
		SongCount:  songCount,
		Duration:   duration,
	}
}

func albumFromGetAlbumsByArtistRow(dbAlbum db.GetAlbumsByArtistRow) Album {
	year := 0
	if dbAlbum.Year.Valid {
		year = int(dbAlbum.Year.Int64)
	}

	songCount := 0
	if dbAlbum.SongCount.Valid {
		songCount = int(dbAlbum.SongCount.Int64)
	}

	duration := 0
	if dbAlbum.Duration.Valid {
		duration = int(dbAlbum.Duration.Int64)
	}

	genre := ""
	if dbAlbum.Genre.Valid {
		genre = dbAlbum.Genre.String
	}

	return Album{
		ID:         dbAlbum.ID,
		Parent:     dbAlbum.Parent,
		ParentName: dbAlbum.ParentName,
		Name:       dbAlbum.Name,
		Genre:      genre,
		Year:       year,
		SongCount:  songCount,
		Duration:   duration,
	}
}

// UpsertAlbum stores an album in the index
func (c *CacheWriter) UpsertAlbum(album Album, syncID int64) error {
	ctx := context.Background()

	err := c.Queries.UpsertAlbum(ctx, db.UpsertAlbumParams{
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

// GetAlbum retrieves an album from the index with all its songs
func (c *CacheReader) GetAlbum(id string) (Album, error) {
	ctx := context.Background()

	dbAlbum, err := c.Queries.GetAlbum(ctx, id)
	if err != nil {
		return Album{}, err
	}

	return albumFromDB(dbAlbum), nil
}

// GetAlbums retrieves all albums from the index
func (c *CacheReader) GetAlbums() ([]Album, error) {
	ctx := context.Background()

	dbAlbums, err := c.Queries.GetAlbums(ctx)
	if err != nil {
		return nil, err
	}

	albums := make([]Album, len(dbAlbums))
	for i, dbAlbum := range dbAlbums {
		albums[i] = albumFromGetAlbumsRow(dbAlbum)
	}

	return albums, nil
}

// GetAlbumsByArtist retrieves all albums from the index
func (c *CacheReader) GetAlbumsByArtist(id string) ([]Album, error) {
	ctx := context.Background()

	dbAlbums, err := c.Queries.GetAlbumsByArtist(ctx, id)
	if err != nil {
		return nil, err
	}

	albums := make([]Album, len(dbAlbums))
	for idx, a := range dbAlbums {
		albums[idx] = albumFromGetAlbumsByArtistRow(a)
	}

	return albums, nil
}

// -- Songs --

func songFromDB(dbSong db.GetSongRow) Song {
	track := 0
	if dbSong.Track.Valid {
		track = int(dbSong.Track.Int64)
	}

	discNumber := 0
	if dbSong.DiscNumber.Valid {
		discNumber = int(dbSong.DiscNumber.Int64)
	}

	bitRate := 0
	if dbSong.BitRate.Valid {
		bitRate = int(dbSong.BitRate.Int64)
	}

	duration := 0
	if dbSong.Duration.Valid {
		duration = int(dbSong.Duration.Int64)
	}

	size := 0
	if dbSong.Size.Valid {
		size = int(dbSong.Size.Int64)
	}

	isDir := false
	if dbSong.IsDir.Valid {
		isDir = dbSong.IsDir.Bool
	}

	suffix := ""
	if dbSong.Suffix.Valid {
		suffix = dbSong.Suffix.String
	}

	songType := "music"
	if dbSong.Type.Valid {
		songType = dbSong.Type.String
	}

	return Song{
		ID:         dbSong.ID,
		Parent:     dbSong.Parent,
		ParentName: dbSong.ParentName,
		ArtistName: dbSong.ArtistName,
		Suffix:     suffix,
		Title:      dbSong.Title,
		Type:       songType,
		Track:      track,
		DiscNumber: discNumber,
		BitRate:    bitRate,
		Duration:   duration,
		Size:       size,
		IsDir:      isDir,
	}
}

func songFromGetSongsRow(dbSong db.GetSongsRow) Song {
	track := 0
	if dbSong.Track.Valid {
		track = int(dbSong.Track.Int64)
	}

	discNumber := 0
	if dbSong.DiscNumber.Valid {
		discNumber = int(dbSong.DiscNumber.Int64)
	}

	bitRate := 0
	if dbSong.BitRate.Valid {
		bitRate = int(dbSong.BitRate.Int64)
	}

	duration := 0
	if dbSong.Duration.Valid {
		duration = int(dbSong.Duration.Int64)
	}

	size := 0
	if dbSong.Size.Valid {
		size = int(dbSong.Size.Int64)
	}

	isDir := false
	if dbSong.IsDir.Valid {
		isDir = dbSong.IsDir.Bool
	}

	suffix := ""
	if dbSong.Suffix.Valid {
		suffix = dbSong.Suffix.String
	}

	songType := "music"
	if dbSong.Type.Valid {
		songType = dbSong.Type.String
	}

	return Song{
		ID:         dbSong.ID,
		Parent:     dbSong.Parent,
		ParentName: dbSong.ParentName,
		ArtistName: dbSong.ArtistName,
		Suffix:     suffix,
		Title:      dbSong.Title,
		Type:       songType,
		Track:      track,
		DiscNumber: discNumber,
		BitRate:    bitRate,
		Duration:   duration,
		Size:       size,
		IsDir:      isDir,
	}
}

func songFromGetSongsByAlbumRow(dbSong db.GetSongsByAlbumRow) Song {
	track := 0
	if dbSong.Track.Valid {
		track = int(dbSong.Track.Int64)
	}

	discNumber := 0
	if dbSong.DiscNumber.Valid {
		discNumber = int(dbSong.DiscNumber.Int64)
	}

	bitRate := 0
	if dbSong.BitRate.Valid {
		bitRate = int(dbSong.BitRate.Int64)
	}

	duration := 0
	if dbSong.Duration.Valid {
		duration = int(dbSong.Duration.Int64)
	}

	size := 0
	if dbSong.Size.Valid {
		size = int(dbSong.Size.Int64)
	}

	isDir := false
	if dbSong.IsDir.Valid {
		isDir = dbSong.IsDir.Bool
	}

	suffix := ""
	if dbSong.Suffix.Valid {
		suffix = dbSong.Suffix.String
	}

	songType := "music"
	if dbSong.Type.Valid {
		songType = dbSong.Type.String
	}

	return Song{
		ID:         dbSong.ID,
		Parent:     dbSong.Parent,
		ParentName: dbSong.ParentName,
		ArtistName: dbSong.ArtistName,
		Suffix:     suffix,
		Title:      dbSong.Title,
		Type:       songType,
		Track:      track,
		DiscNumber: discNumber,
		BitRate:    bitRate,
		Duration:   duration,
		Size:       size,
		IsDir:      isDir,
	}
}

// UpsertSong stores a song in the index
func (c *CacheWriter) UpsertSong(song Song, syncID int64) error {
	ctx := context.Background()

	// First try to create, if fails due to constraint, update instead
	err := c.Queries.UpsertSong(ctx, db.UpsertSongParams{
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

// GetSong retrieves a song from the index
func (c *CacheReader) GetSong(id string) (Song, error) {
	ctx := context.Background()

	dbSong, err := c.Queries.GetSong(ctx, id)
	if err != nil {
		return Song{}, err
	}

	return songFromDB(dbSong), nil
}

// GetSongs retrieves all songs from the index
func (c *CacheReader) GetSongs() ([]Song, error) {
	ctx := context.Background()

	dbSongs, err := c.Queries.GetSongs(ctx)
	if err != nil {
		return nil, err
	}

	songs := make([]Song, len(dbSongs))
	for idx, a := range dbSongs {
		songs[idx] = songFromGetSongsRow(a)
	}

	return songs, nil
}

func (c *CacheReader) GetSongsByAlbum(id string) ([]Song, error) {
	ctx := context.Background()

	dbSongs, err := c.Queries.GetSongsByAlbum(ctx, id)
	if err != nil {
		return nil, err
	}

	songs := make([]Song, len(dbSongs))
	for idx, a := range dbSongs {
		songs[idx] = songFromGetSongsByAlbumRow(a)
	}

	return songs, nil
}

func (c *CacheWriter) PruneCache(syncID int64) error {
	ctx := context.Background()

	if err := c.Queries.PruneSongs(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune songs %w", err)
	}

	if err := c.Queries.PruneAlbums(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune albums %w", err)
	}

	if err := c.Queries.PruneArtists(ctx, nullInt64(syncID)); err != nil {
		return fmt.Errorf("failed to prune artists %w", err)
	}

	return nil
}
