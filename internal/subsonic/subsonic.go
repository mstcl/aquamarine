package subsonic

import (
	"log/slog"
	"slices"
)

var Logger *slog.Logger

type Song struct {
	// Album    string `json:"album"`
	// AlbumID  string `json:"albumId"`
	// Artist   string `json:"artist"`
	// ArtistID string `json:"artistId"`
	// DisplayArtist string `json:"displayArtist"`
	// DisplayAlbumArtist string    `json:"displayAlbumArtist"`
	// CoverArt      string `json:"coverArt"`
	// Year          int       `json:"year"`
	// Created       time.Time `json:"created"`
	// MusicBrainzID string `json:"musicBrainzId"`
	// ContentType string `json:"contentType"`
	// Path       string `json:"path"`
	// IsVideo    bool   `json:"isVideo"`

	ID         string `json:"id"`     // Prefix should be `tr-`
	Suffix     string `json:"suffix"` // flac/mp3 etc.
	Title      string `json:"title"`  // Main song title
	Parent     string `json:"parent"` // Parent album
	ParentName string `json:"-"`      // Parent album name
	ArtistName string `json:"-"`      // Parent artist name
	Type       string `json:"type"`   // Should be music
	Track      int    `json:"track"`
	DiscNumber int    `json:"discNumber"`
	BitRate    int    `json:"bitRate"`
	Duration   int    `json:"duration"` // In seconds
	Size       int    `json:"size"`     // In bytes
	IsDir      bool   `json:"isDir"`    // Important to know we can stream this

	// Album metadata, only populated from the cache (not the API).
	Genre string `json:"-"`
	Year  int    `json:"-"`
}

type Album struct {
	// Artist        string    `json:"artist"`
	// CoverArt      string    `json:"coverArt"`
	// Title         string    `json:"title"`
	// PlayCount     int       `json:"playCount"`
	// Album         string    `json:"album"`
	// DisplayArtist string `json:"displayArtist"`
	// Created time.Time `json:"created"`

	ID         string `json:"id"`       // Prefix should be `al-`
	Parent     string `json:"artistId"` // Parent artist
	ParentName string `json:"-"`
	Name       string `json:"name"` // UTF-8 name
	Genre      string `json:"genre"`
	Songs      []Song `json:"song"`
	Year       int    `json:"year"`
	SongCount  int    `json:"songCount"`
	Duration   int    `json:"duration"` // In seconds
}

type Artist struct {
	// CoverArt string `json:"coverArt"`

	ID         string  `json:"id"`         // Prefix should be `ar-`
	Name       string  `json:"name"`       // UTF-8 name
	Albums     []Album `json:"album"`      // Albums
	AlbumCount int     `json:"albumCount"` // Number of albums
	SongCount  int     `json:"-"`
}

type Index struct {
	Name    string   `json:"name"`
	Artists []Artist `json:"artist"`
}

type Artists struct {
	IgnoredArticles string  `json:"ignoredArticles"`
	Index           []Index `json:"index"`
}

type SubsonicResponse struct {
	Status        string  `json:"status"`        // Should return "ok"
	Version       string  `json:"version"`       // Should return server version
	Type          string  `json:"type"`          // Should return server name, e.g. "gonic"
	ServerVersion string  `json:"serverVersion"` // Should return subsonic API version
	Artists       Artists `json:"artists"`       // Relevant for GetArtists()
	Artist        Artist  `json:"artist"`        // Relevant for GetArtist()
	Album         Album   `json:"album"`         // Relevant for GetAlbum()
	OpenSubsonic  bool    `json:"openSubsonic"`  // Should return true
}

type Response struct {
	SubsonicResponse SubsonicResponse `json:"subsonic-response"`
}

// ExtractArtists removes character indexing and get all artists.
func (indexes *Artists) ExtractArtists() []Artist {
	artists := []Artist{}
	for _, i := range indexes.Index {
		artists = slices.Concat(artists, i.Artists)
	}

	return artists
}
