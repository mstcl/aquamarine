// Package subsonic contains logic for working with subsonic API data models
package subsonic

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
)

type Client struct {
	Username string
	Password string
	Host     string
}

// used for generating salt.
var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func randSeq(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

// authToken handles salt+hash
// Taken from stmps https://github.com/spezifisch/stmps, thanks!!
func authToken(password string) (string, string) {
	salt := randSeq(8)
	token := fmt.Sprintf("%x", md5.Sum([]byte(password+salt)))

	return token, salt
}

// defaultQuery returns GET query params filled in with some values present in
// all queries.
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

// Get and unmarshal http response.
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

// Ping the server.
func (c *Client) Ping() (*Response, error) {
	query := defaultQuery(c)
	requestURL := c.Host + "/rest/ping" + "?" + query.Encode()

	return c.sendGetRequest(requestURL)
}

// Scrobble sends a scrobble, where the id is a track id, and whether to submit it
// or not (if not it's like a "now playing")
// ref: https://www.subsonic.org/pages/api.jsp#scrobble
func (c *Client) Scrobble(id string, submission bool) (err error) {
	query := defaultQuery(c)
	query.Set("id", id)
	query.Set("submission", strconv.FormatBool(submission))

	requestURL := c.Host + "/rest/scrobble" + "?" + query.Encode()
	_, err = c.sendGetRequest(requestURL)

	return err
}

// GetTrackURLs resolves an id into stream urls.
//
// The id is either an album (`al-...`) whose songs are all expanded, or a
// single track (`tr-...`).
func (c *Client) GetTrackURLs(id string) ([]string, error) {
	if len(id) > 3 && id[:3] == "al-" {
		songs, err := c.GetAlbumSongs(id)
		if err != nil {
			return nil, fmt.Errorf("getting album songs: %w", err)
		}

		urls := make([]string, 0, len(songs))
		for _, s := range songs {
			urls = append(urls, c.constructTrackURL(s.ID))
		}

		return urls, nil
	}

	return []string{c.constructTrackURL(id)}, nil
}

func (c *Client) GetLibraryArtists() ([]Artist, error) {
	query := defaultQuery(c)
	requestURL := c.Host + "/rest/getArtists" + "?" + query.Encode()

	res, err := c.sendGetRequest(requestURL)
	if err != nil {
		return nil, err
	}

	indexes := res.SubsonicResponse.Artists
	artists := indexes.ExtractArtists()

	return artists, nil
}

func (c *Client) GetArtistAlbums(
	id string,
) ([]Album, error) {
	query := defaultQuery(c)
	query.Set("id", id)
	requestURL := c.Host + "/rest/getArtist" + "?" + query.Encode()

	res, err := c.sendGetRequest(requestURL)
	if err != nil {
		return nil, err
	}

	albums := res.SubsonicResponse.Artist.Albums

	return albums, nil
}

func (c *Client) GetAlbumSongs(
	id string,
) ([]Song, error) {
	query := defaultQuery(c)
	query.Set("id", id)
	requestURL := c.Host + "/rest/getAlbum" + "?" + query.Encode()

	res, err := c.sendGetRequest(requestURL)
	if err != nil {
		return nil, err
	}

	songs := res.SubsonicResponse.Album.Songs

	return songs, nil
}
