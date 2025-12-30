package ansi

import (
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter/renderer"
)

const Escape string = "\033["

const (
	Regular string = "0;"
	Bold    string = "1;"
)

const BoldYellow string = Escape + Bold + "33m"

const Red string = Escape + Regular + "31m"

const BoldBlue string = Escape + Bold + "34m"

const BrightWhite string = Escape + Regular + "97m"

const Reset string = Escape + Regular + "0m"

func TableColorConfig() *renderer.Colorized {
	return renderer.NewColorized(renderer.ColorizedConfig{
		Header:    renderer.Tint{FG: renderer.Colors{color.FgGreen, color.Bold}},
		Column:    renderer.Tint{Columns: []renderer.Tint{{FG: renderer.Colors{color.FgRed}}}},
		Border:    renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
		Separator: renderer.Tint{FG: renderer.Colors{color.FgHiBlack}},
	})
}
