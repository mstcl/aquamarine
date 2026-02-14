package subsonic

import (
	"os"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func tableColorConfig() *renderer.Colorized {
	return renderer.NewColorized(renderer.ColorizedConfig{
		Header: renderer.Tint{FG: renderer.Colors{color.FgRed, color.Bold}},
		Column: renderer.Tint{
			FG: renderer.Colors{color.FgHiWhite},
			Columns: []renderer.Tint{
				{}, // this is always an ID
				{
					FG: renderer.Colors{color.FgWhite, color.Bold},
				}, // this is our album/artist/song name
			},
		},
		Separator: renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
		Border:    renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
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
