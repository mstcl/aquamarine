package subsonic

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	TableColWidth = 25
	Escape        = "\033["
	Regular       = "0;"
	Bold          = "1;"
	BoldYellow    = Escape + Bold + "33m"
	Red           = Escape + Regular + "31m"
	BoldBlue      = Escape + Bold + "34m"
	BrightWhite   = Escape + Regular + "97m"
	Reset         = Escape + Regular + "0m"
)

type FormatOptions struct {
	DisplayJSON bool
	Interactive bool
	Color       bool
}

func ProcessArtists(artists []Artist, opts *FormatOptions) (string, error) {
	text := []string{}
	rows := [][]string{
		{"ID", "Name", "# Albums"},
	}

	for _, i := range artists {
		s := []string{i.ID, i.Name, strconv.Itoa(i.AlbumCount)}
		rows = append(rows, s)
		text = append(text, strings.Join(s, "\t"))
	}

	// Non-interactive
	if !opts.Interactive {
		table := newTable()
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfInput := strings.Join(text, "\n")

	return fzfArtistsView(fzfInput)
}

func ProcessAlbums(albums []Album, opts *FormatOptions) (string, error) {
	text := []string{}
	rows := [][]string{
		{"ID", "Name", "Artist", "Year", "Genre", "# Songs", "Duration"},
	}

	for _, i := range albums {
		s := []string{
			i.ID, i.Name, i.ParentName, strconv.Itoa(i.Year), i.Genre,
			strconv.Itoa(i.SongCount), fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
		}
		rows = append(rows, s)
		text = append(text, strings.Join(s, "\t"))
	}

	// Non-interactive
	if !opts.Interactive {
		table := newTable()
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfInput := strings.Join(text, "\n")

	return fzfAlbumsView(fzfInput)
}

func ProcessSongs(songs []Song, opts *FormatOptions) (string, error) {
	text := []string{}
	rows := [][]string{
		{
			"ID",
			"Track",
			"Title",
			"Album",
			"Artist",
			"Disc",
			"Suffix",
			"Bitrate",
			"Duration",
			"Size",
		},
	}

	for _, i := range songs {
		track := strconv.Itoa(i.Track)
		title := i.Title

		if opts.Color && opts.Interactive {
			track = BrightWhite + track + Reset
		}

		s := []string{
			i.ID, track, title, i.ParentName, i.ArtistName,
			strconv.Itoa(i.DiscNumber),
			i.Suffix,
			strconv.Itoa(i.BitRate) + "Kbps",
			fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
			strconv.Itoa(i.Size%1024%1024) + "MB",
		}

		rows = append(rows, s)
		text = append(text, strings.Join(s, "\t"))
	}

	// Non-interactive
	if !opts.Interactive {
		table := newTable()
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfInput := strings.Join(text, "\n")

	return fzfSongsView(fzfInput)
}
