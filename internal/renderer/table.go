package renderer

import (
	"fmt"
	"os"
	"strconv"
	"time"

	twrenderer "github.com/olekukonko/tablewriter/renderer"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"

	"github.com/mstcl/aquamarine/internal/subsonic"
)

func tableColorConfig() *twrenderer.Colorized {
	return twrenderer.NewColorized(twrenderer.ColorizedConfig{
		Header: twrenderer.Tint{FG: twrenderer.Colors{color.FgRed, color.Bold}},
		Column: twrenderer.Tint{
			FG: twrenderer.Colors{color.FgHiWhite},
			Columns: []twrenderer.Tint{
				{}, // this is always an ID
				{
					FG: twrenderer.Colors{color.FgWhite, color.Bold},
				}, // this is our album/artist/song name
			},
		},
		Separator: twrenderer.Tint{FG: twrenderer.Colors{color.FgHiBlack}},
		Border:    twrenderer.Tint{FG: twrenderer.Colors{color.FgHiBlack}},
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenColumns: tw.Off,
				BetweenRows:    tw.Off,
			},
			Lines: tw.Lines{
				ShowFooterLine: tw.On,
				ShowTop:        tw.Off,
			},
		},
		Borders: tw.BorderNone,
	})
}

func newTable() *tablewriter.Table {
	return tablewriter.NewTable(
		os.Stdout,
		tablewriter.WithRenderer(tableColorConfig()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
				Alignment:    tw.CellAlignment{Global: tw.AlignLeft},
				ColMaxWidths: tw.CellWidth{Global: 40},
			},
			Footer: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignRight},
			},
		}),
	)
}

const (
	TableColWidth = 25
)

type FormatOptions struct {
	DisplayJSON bool
	Interactive bool
	Color       bool
}

func FormatArtistsForCLI(artists []subsonic.Artist, opts *FormatOptions) error {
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

func FormatAlbumsForCLI(albums []subsonic.Album, opts *FormatOptions) error {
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

func FormatSongsForCLI(songs []subsonic.Song, opts *FormatOptions) error {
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
