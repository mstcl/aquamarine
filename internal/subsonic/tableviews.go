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
		Header:    renderer.Tint{FG: renderer.Colors{color.FgGreen, color.Bold}},
		Column:    renderer.Tint{Columns: []renderer.Tint{{FG: renderer.Colors{color.FgRed}}}},
		Border:    renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
		Separator: renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
		Settings:  tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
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
				ColMaxWidths: tw.CellWidth{Global: TableColWidth},
			},
		}),
	)
}
