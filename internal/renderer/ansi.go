package renderer

// ANSI escape sequences shared by the table and fzf views.
const (
	Escape      = "\033["
	Regular     = "0;"
	Bold        = "1;"
	BoldYellow  = Escape + Bold + "33m"
	Red         = Escape + Regular + "31m"
	BoldBlue    = Escape + Bold + "34m"
	BrightWhite = Escape + Regular + "97m"
	Reset       = Escape + Regular + "0m"
)
