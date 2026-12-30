package store

import (
	"github.com/mstcl/aquamarine/v2/internal/db"
	"github.com/mstcl/aquamarine/v2/internal/subsonic"
)

func toAlbum(album db.Album, artist string) subsonic.Album {
	year := 0
	if album.Year.Valid {
		year = int(album.Year.Int64)
	}

	songCount := 0
	if album.SongCount.Valid {
		songCount = int(album.SongCount.Int64)
	}

	duration := 0
	if album.Duration.Valid {
		duration = int(album.Duration.Int64)
	}

	genre := ""
	if album.Genre.Valid {
		genre = album.Genre.String
	}

	return subsonic.Album{
		ID:         album.ID,
		Parent:     album.Parent,
		ParentName: artist,
		Name:       album.Name,
		Genre:      genre,
		Year:       year,
		SongCount:  songCount,
		Duration:   duration,
	}
}

func toSong(song db.Song, album string, artist string) subsonic.Song {
	track := 0
	if song.Track.Valid {
		track = int(song.Track.Int64)
	}

	discNumber := 0
	if song.DiscNumber.Valid {
		discNumber = int(song.DiscNumber.Int64)
	}

	bitRate := 0
	if song.BitRate.Valid {
		bitRate = int(song.BitRate.Int64)
	}

	duration := 0
	if song.Duration.Valid {
		duration = int(song.Duration.Int64)
	}

	size := 0
	if song.Size.Valid {
		size = int(song.Size.Int64)
	}

	isDir := false
	if song.IsDir.Valid {
		isDir = song.IsDir.Bool
	}

	suffix := ""
	if song.Suffix.Valid {
		suffix = song.Suffix.String
	}

	songType := "music"
	if song.Type.Valid {
		songType = song.Type.String
	}

	return subsonic.Song{
		ID:         song.ID,
		Parent:     song.Parent,
		ParentName: album,
		ArtistName: artist,
		Suffix:     suffix,
		Title:      song.Title,
		Type:       songType,
		Track:      track,
		DiscNumber: discNumber,
		BitRate:    bitRate,
		Duration:   duration,
		Size:       size,
		IsDir:      isDir,
	}
}
