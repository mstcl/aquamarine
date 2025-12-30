package subsonic

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mstcl/aquamarine/internal/ansi"
	"github.com/mstcl/aquamarine/internal/fzf"
	"github.com/olekukonko/tablewriter"
)

type FormatOptions struct {
	DisplayJSON bool
	Interactive bool
	Color       bool
	Quiet       bool
}

func FormatTracks(tracks []Song, opts *FormatOptions) (string, error) {
	text := []string{}
	rows := [][]string{
		{
			"ID",
			"Track",
			"Title",
			"Disc",
			"Suffix",
			"Bitrate",
			"Duration",
			"Size",
			"Album ID",
		},
	}

	for _, i := range tracks {
		track := strconv.Itoa(i.Track)
		title := i.Title

		if opts.Color && opts.Interactive {
			track = ansi.BrightWhite + track + ansi.Reset
		}

		s := []string{
			i.ID, track, title,
			strconv.Itoa(i.DiscNumber),
			i.Suffix,
			strconv.Itoa(i.BitRate) + "Kbps",
			fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
			strconv.Itoa(i.Size%1024%1024) + "MB",
			i.Parent,
		}

		rows = append(rows, s)
		text = append(text, strings.Join(s, "\t"))
	}

	// Non-interactive
	if !opts.Interactive {
		table := tablewriter.NewTable(os.Stdout, tablewriter.WithRenderer(ansi.TableColorConfig()))
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfText := strings.Join(text, "\n")

	return fzf.TracksView(fzfText)
}

func FormatAlbums(albums []Album, opts *FormatOptions) (string, error) {
	text := []string{}
	rows := [][]string{
		{"ID", "Name", "Year", "Genre", "# Songs", "Duration", "Artist ID"},
	}

	for _, i := range albums {
		s := []string{
			i.ID, i.Name, strconv.Itoa(i.Year), i.Genre,
			strconv.Itoa(i.SongCount), fmt.Sprint(time.Duration(i.Duration * int(time.Second))),
			i.Parent,
		}
		rows = append(rows, s)
		text = append(text, strings.Join(s, "\t"))
	}

	// Non-interactive
	if !opts.Interactive {
		table := tablewriter.NewTable(os.Stdout, tablewriter.WithRenderer(ansi.TableColorConfig()))
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfText := strings.Join(text, "\n")

	return fzf.AlbumsView(fzfText)
}

func FormatArtists(artists []Artist, opts *FormatOptions) (string, error) {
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
		table := tablewriter.NewTable(os.Stdout, tablewriter.WithRenderer(ansi.TableColorConfig()))
		table.Header(rows[0])
		table.Bulk(rows[1:])
		table.Render()

		return "", nil
	}

	// Interactive
	fzfText := strings.Join(text, "\n")

	return fzf.ArtistsView(fzfText)
}
