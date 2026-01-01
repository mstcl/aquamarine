// Package subsonic contains logic for working with subsonic API data models
package subsonic

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/mstcl/aquamarine/internal/cache"
)

var Logger *slog.Logger

type Client struct {
	Username string
	Password string
	Host     string
}

// defaultQuery returns GET query params filled in with some values present in
// all queries
func defaultQuery(c *Client) url.Values {
	query := url.Values{}
	token, salt := authToken(c.Password)
	query.Set("t", token)
	query.Set("s", salt)
	query.Set("u", c.Username)
	query.Set("v", "1.15.0")
	query.Set("c", "aquamarine")
	query.Set("f", "json")

	return query
}

type Formatter[T any, O *FormatOptions] interface {
	func(T, O) (string, error)
}

// cacheThenPrint handles writing web results to cache and outputting results
func cacheThenPrint[T any, F Formatter[T, *FormatOptions]](
	cachePath string,
	data T,
	fn F,
	opts *FormatOptions,
) (string, error) {
	buf := new(bytes.Buffer)
	bufEncoder := json.NewEncoder(buf)
	bufEncoder.SetIndent("", "  ")

	if err := bufEncoder.Encode(data); err != nil {
		return "", err
	}

	if err := cache.Cache(buf.Bytes(), cachePath); err != nil {
		return "", err
	}

	if opts.Quiet {
		return "", nil
	}

	if opts.DisplayJSON {
		// sdtout := bufio.NewWriter(os.Stdout)
		// defer sdtout.Flush()
		// sdtout.Write(buf.Bytes())

		return "", nil
	}

	return fn(data, opts)
}

// printFromCache handles reading from cache and outputting decoded results
func printFromCache[T any, F Formatter[T, *FormatOptions]](
	cachePath string,
	data T,
	fn F,
	opts *FormatOptions,
) (string, error) {
	file, err := os.Open(cachePath)
	if err != nil {
		return "", err
	}

	defer file.Close()

	if opts.DisplayJSON {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(file)

		sdtout := bufio.NewWriter(os.Stdout)
		defer sdtout.Flush()
		sdtout.Write(buf.Bytes())

		return "", nil
	}

	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return "", err
	}

	return fn(data, opts)
}

// getTrackIDsFromCache
func getTrackIDsFromCache(
	id string,
) ([]Song, error) {
	cachePath := cache.GetPath(id)

	tracks := []Song{}

	file, err := os.Open(cachePath)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	if err := json.NewDecoder(file).Decode(&tracks); err != nil {
		return nil, err
	}

	return tracks, nil
}

// isAlbum Returns true if a Subsonic id is an album
func isAlbum(id string) bool {
	return strings.HasPrefix(id, "al")
}

// isArtist Returns true if a Subsonic id is an artist
func isArtist(id string) bool {
	return strings.HasPrefix(id, "ar")
}

// isTrack Returns true if a Subsonic id is a track
func isTrack(id string) bool {
	return strings.HasPrefix(id, "tr")
}

// Formats and constructs stream url, ignoring directories
//
// The id is prefixed with `tr`, e.g. something like `tr-1293`
// https://www.subsonic.org/pages/api.jsp#stream
func (c *Client) constructTrackURL(id string) string {
	query := defaultQuery(c)
	query.Set("id", id)

	url := c.Host + "/rest/stream" + "?" + query.Encode()

	return url
}

// Get and unmarshal http response
func (c *Client) sendGetRequest(requestURL string) (*Response, error) {
	res, err := http.Get(requestURL)
	if err != nil {
		return nil, err
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var decodedBody Response
	if err := json.Unmarshal(body, &decodedBody); err != nil {
		return nil, err
	}

	return &decodedBody, nil
}

// Ping the server
// func (c *SubsonicConnection) Ping() (*Response, error) {
// 	query := defaultQuery(c)
// 	requestUrl := c.Host + "/rest/ping" + "?" + query.Encode()
// 	return c.getResponse(requestUrl)
// }

// Scrobble sends a scrobble submission, where the id is a track id
// https://www.subsonic.org/pages/api.jsp#scrobble
func (c *Client) Scrobble(id string) (err error) {
	query := defaultQuery(c)
	query.Set("id", id)

	requestURL := c.Host + "/rest/scrobble" + "?" + query.Encode()
	_, err = c.sendGetRequest(requestURL)
	return err
}

// GetLibraryArtists fetches all artists of the index, similar to indexes
// https://www.subsonic.org/pages/api.jsp#getArtists
//
// Always cache, set TTL 1 week. Force refetch with --sync
func (c *Client) GetLibraryArtists(
	sync bool, opts *FormatOptions,
) (string, error) {
	cachePath := cache.IndexCacheLoc

	shouldSync, err := cache.ShouldSync(cachePath)
	if err != nil {
		return "", err
	}

	artists := []Artist{}

	if sync || shouldSync {
		query := defaultQuery(c)
		requestURL := c.Host + "/rest/getArtists" + "?" + query.Encode()

		res, err := c.sendGetRequest(requestURL)
		if err != nil {
			return "", err
		}

		indexes := res.SubsonicResponse.Artists
		artists = indexes.ExtractArtists()

		return cacheThenPrint(cachePath, artists, FormatArtists, opts)
	}

	return printFromCache(cachePath, artists, FormatArtists, opts)
}

// GetArtistAlbums fetches albums from an artist
// https://www.subsonic.org/pages/api.jsp#getArtist
//
// # The id string should have an `ar-` prefix
//
// Always cache, set TTL 1 week. Force refetch with --sync
func (c *Client) GetArtistAlbums(
	id string,
	sync bool,
	opts *FormatOptions,
) (string, error) {
	cachePath := cache.GetPath(id)

	shouldSync, err := cache.ShouldSync(cachePath)
	if err != nil {
		return "", err
	}

	albums := []Album{}

	if sync || shouldSync {
		query := defaultQuery(c)
		query.Set("id", id)
		requestURL := c.Host + "/rest/getArtist" + "?" + query.Encode()

		res, err := c.sendGetRequest(requestURL)
		if err != nil {
			return "", err
		}

		albums := res.SubsonicResponse.Artist.Albums

		return cacheThenPrint(cachePath, albums, FormatAlbums, opts)
	}

	return printFromCache(cachePath, albums, FormatAlbums, opts)
}

// GetAlbumTracks fetches tracks from an album
// https://www.subsonic.org/pages/api.jsp#getAlbum
//
// Note that the ID should have an `al-` prefix
func (c *Client) GetAlbumTracks(
	id string,
	sync bool,
	opts *FormatOptions,
) (string, error) {
	cachePath := cache.GetPath(id)

	shouldSync, err := cache.ShouldSync(cachePath)
	if err != nil {
		return "", err
	}

	tracks := []Song{}

	if sync || shouldSync {
		query := defaultQuery(c)
		query.Set("id", id)
		requestURL := c.Host + "/rest/getAlbum" + "?" + query.Encode()

		res, err := c.sendGetRequest(requestURL)
		if err != nil {
			return "", err
		}

		tracks = res.SubsonicResponse.Album.Songs

		return cacheThenPrint(cachePath, tracks, FormatTracks, opts)
	}

	return printFromCache(cachePath, tracks, FormatTracks, opts)
}

// GetTrackURLs return track URLs given track/album ID
var errArtistIDNotAccepted = errors.New("command doesn't accept artist IDs")

func (c *Client) GetTrackURLs(id string) ([]string, error) {
	if isArtist(id) {
		return nil, errArtistIDNotAccepted
	}

	if isTrack(id) {
		Logger.Debug("id is already a track", slog.String("id", id))

		return []string{c.constructTrackURL(id)}, nil
	}

	if _, err := c.GetAlbumTracks(id, false, &FormatOptions{Color: true}); err != nil {
		return nil, fmt.Errorf("GetTrackURLs: %w", err)
	}

	tracks, err := getTrackIDsFromCache(id)
	if err != nil {
		return nil, fmt.Errorf("GetTrackURLs: %w", err)
	}

	trackURLs := []string{}

	for _, t := range tracks {
		trackURLs = append(trackURLs, c.constructTrackURL(t.ID))
	}

	return trackURLs, nil
}

// GetTrackIDs returns track ID if it's a track If it's an album, return all
// track IDs of that album
func (c *Client) GetTrackIDs(id string) ([]string, error) {
	if !isAlbum(id) {
		return []string{id}, nil
	}

	// Fetch and cache if not done so
	if _, err := c.GetAlbumTracks(id, false, &FormatOptions{}); err != nil {
		return nil, err
	}

	tracks, err := getTrackIDsFromCache(id)
	if err != nil {
		return nil, fmt.Errorf("GetTrackURLs: %w", err)
	}

	trackIDs := []string{}
	for _, t := range tracks {
		trackIDs = append(trackIDs, t.ID)
	}

	return trackIDs, nil
}

// ExtractArtists removes character indexing and get all artists
func (indexes *Artists) ExtractArtists() []Artist {
	artists := []Artist{}
	for _, i := range indexes.Index {
		artists = slices.Concat(artists, i.Artists)
	}

	return artists
}
