package subsonic

import (
	"fmt"
	"strconv"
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

func ProcessArtists(artists []Artist, opts *FormatOptions) error {
	if len(artists) == 0 {
		fmt.Println("No results!")

		return nil
	}

	rows := [][]string{
		{"Name", "Albums", "Tracks"},
	}

	for _, i := range artists {
		s := []string{i.Name, strconv.Itoa(i.AlbumCount), strconv.Itoa(i.SongCount)}
		rows = append(rows, s)
	}

	table := newTable()
	table.Header(rows[0])
	table.Bulk(rows[1:])
	table.Footer([]string{"", "Total", strconv.Itoa(len(rows) - 1)})

	table.Render()

	return nil
}

func ProcessAlbums(albums []Album, opts *FormatOptions) error {
	if len(albums) == 0 {
		fmt.Println("No results!")

		return nil
	}

	rows := [][]string{
		{"Year", "Name", "Artist", "Genre", "Duration"},
	}

	for _, i := range albums {
		s := []string{
			strconv.Itoa(i.Year), i.Name, i.ParentName, i.Genre,
			fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
		}
		rows = append(rows, s)
	}

	table := newTable()
	table.Header(rows[0])
	table.Bulk(rows[1:])
	table.Footer([]string{
		"", "", "", "", "", "Total", strconv.Itoa(len(rows) - 1),
	})

	table.Render()

	return nil
}

func ProcessSongs(songs []Song, opts *FormatOptions) error {
	if len(songs) == 0 {
		fmt.Println("No results!")

		return nil
	}

	rows := [][]string{
		{
			"#",
			"Title",
			"Artist",
			"Album",
			"Duration",
			"Bitrate",
			"Format",
		},
	}

	for _, i := range songs {
		var track string

		if i.DiscNumber > 1 {
			track = fmt.Sprintf("%d-%d", i.Track, i.DiscNumber)
		} else {
			track = strconv.Itoa(i.Track)
		}

		title := i.Title

		if opts.Color && opts.Interactive {
			track = BrightWhite + track + Reset
		}

		s := []string{
			track, title, i.ArtistName, i.ParentName,
			fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
			strconv.Itoa(i.BitRate) + "Kbps",
			i.Suffix,
		}

		rows = append(rows, s)
	}

	table := newTable()
	table.Header(rows[0])
	table.Bulk(rows[1:])
	table.Footer([]string{
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"Total",
		strconv.Itoa(len(rows) - 1),
	})

	table.Render()

	return nil
}
