// Package renderer formats library data for the CLI tables and fzf views.
package renderer

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/mstcl/aquamarine/v2/internal/subsonic"
)

var topLabel string = "Subsonic music library"

// fzfHeadersMinVersion is the minimum fzf version supporting sticky header
// lines with an inline border and footers (0.72.0).
var fzfHeadersMinVersion = [2]int{0, 72}

// fzfSupportsFeature reports whether the installed fzf is at or above the
// given (major, minor) version.
func fzfSupportsFeature(minVersion [2]int) bool {
	v, ok := fzfVersion()
	if !ok {
		return false
	}

	if v[0] != minVersion[0] {
		return v[0] > minVersion[0]
	}

	return v[1] >= minVersion[1]
}

type Binding struct {
	Key         string
	Action      string
	Description string
}

var fzfArtistsBinds []Binding = []Binding{
	{Key: "enter", Action: "accept", Description: "List albums"},
}

var fzfAlbumsBinds []Binding = []Binding{
	{Key: "ctrl-a", Action: "become(aquamarine queue {1})", Description: "Queue album"},
	{Key: "ctrl-s", Action: "become(aquamarine scrobble {1})", Description: "Scrobble album"},
	{Key: "enter", Action: "accept", Description: "List songs"},
}

var fzfTracksBinds []Binding = []Binding{
	{Key: "ctrl-a", Action: "become(aquamarine queue {1})", Description: "Queue album"},
	{Key: "ctrl-s", Action: "become(aquamarine scrobble {1})", Description: "Scrobble track"},
	{Key: "enter", Action: "accept", Description: "Queue track"},
}

var fzfArtistsPreview string = "echo 'ID: {1}\nAlbum count: {3}'"

var fzfAlbumsPreview string = "echo 'ID: {1}\nYear: {3}\nGenre: {4}\nSong count: {5}\nDuration: {6}'"

var fzfTracksPreview string = "echo 'ID: {1}\nTrack: {3}\nDuration: {4}\nBit-rate: {5}\nType: {6}\nSize: {7}'"

func fzfDefaultArgs() []string {
	return []string{
		"--with-nth", "2",
		"--accept-nth", "1",
		"--preview-window", "nohidden:border-sharp:down:30%",
		"--height", "100%",
		"--min-height", "30",
		"--ansi",
		"--multi",
		"--delimiter", "\t",
		"--border", "top",
		"--border-label", topLabel,
	}
}

// fzfVersion returns the (major, minor) version of the installed fzf, or
// false when it cannot be determined.
func fzfVersion() ([2]int, bool) {
	out, err := exec.Command("fzf", "--version").Output()
	if err != nil {
		return [2]int{}, false
	}

	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return [2]int{}, false
	}

	parts := strings.SplitN(fields[0], ".", 3)

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return [2]int{}, false
	}

	minor := 0
	if len(parts) > 1 {
		minor, _ = strconv.Atoi(parts[1])
	}

	return [2]int{major, minor}, true
}

// fzfWrapper runs fzf over the entries.
//
// When columnHeaders is non-empty and the installed fzf supports it, the
// header rows are pinned to the top of the list via --header-lines and a
// footer with the total entry count is shown.
func fzfWrapper(
	entries string,
	columnHeaders string,
	preview string,
	binds []Binding,
	args []string,
) (string, error) {
	args = append(
		args,
		"--preview", preview,
	)

	if columnHeaders != "" && fzfSupportsFeature(fzfHeadersMinVersion) {
		total := strings.Count(entries, "\n")

		entries = columnHeaders + "\n" + entries

		args = append(
			args,
			"--header-lines", "1",
			"--header-lines-border", "inline",
			"--footer", BoldBlue+"Total"+Reset+": "+strconv.Itoa(total),
			"--footer-border", "line",
		)
	}

	headerStr := ""
	for _, b := range binds {
		headerStr = headerStr + BoldBlue + "<" + b.Key + ">" + Reset

		headerStr += " " + b.Description + "\n"
		if len(b.Action) > 0 {
			bind := []string{"--bind", b.Key + ":" + b.Action}
			args = append(args, bind...)
		}
	}

	headerStr += "\n"
	header := []string{"--header", headerStr}
	args = append(args, header...)

	return runFzf(entries, args)
}

// runFzf executes fzf with the given arguments and returns the accepted ids.
func runFzf(entries string, args []string) (string, error) {
	fzfPath, err := exec.LookPath("fzf")
	if err != nil {
		return "", err
	}

	cmd := exec.Command(fzfPath, args...)

	r := strings.NewReader(entries)

	stderr := new(bytes.Buffer)
	stdout := new(bytes.Buffer)

	cmd.Stdin = r
	cmd.Stderr = stderr
	cmd.Stdout = stdout

	if err := cmd.Run(); err != nil {
		exitError, _ := err.(*exec.ExitError)
		if exitError.ExitCode() != 130 {
			return "", fmt.Errorf("%s", stderr.String())
		}
	}

	trimmedStdout := strings.TrimSuffix(stdout.String(), "\n")

	return trimmedStdout, nil
}

func fzfArtistsView(artists string) (string, error) {
	return fzfWrapper(artists, "", fzfArtistsPreview, fzfArtistsBinds, fzfDefaultArgs())
}

func fzfAlbumsView(albums string) (string, error) {
	return fzfWrapper(
		albums, albumsColumnHeaders(),
		fzfAlbumsPreview, fzfAlbumsBinds, fzfDefaultArgs(),
	)
}

func fzfSongsView(songs string) (string, error) {
	return fzfWrapper(
		songs, songsColumnHeaders(),
		fzfTracksPreview, fzfTracksBinds, fzfDefaultArgs(),
	)
}

// FzfAlbumsView displays albums in fzf, returning selected ids.
func FzfAlbumsView(albums string) (string, error) {
	return fzfAlbumsView(albums)
}

// FzfSongsView displays songs in fzf, returning selected ids.
func FzfSongsView(songs string) (string, error) {
	return fzfSongsView(songs)
}

// formatDuration renders a duration in seconds as m:ss (e.g. 3:07).
func formatDuration(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

// padLeft right-aligns s in a field of the given width.
func padLeft(s string, width int) string {
	return fmt.Sprintf("%*s", width, s)
}

// padRight left-aligns s in a field of the given width, truncating with an
// ellipsis when it overflows.
func padRight(s string, width int) string {
	r := []rune(s)

	if len(r) > width {
		return string(r[:width-1]) + "…"
	}

	return s + strings.Repeat(" ", width-len(r))
}

// fzfColumn defines a visible column in an fzf list.
type fzfColumn struct {
	name  string
	width int
	right bool
}

// renderRow renders columns as fixed-width cells joined by a single space.
func renderRow(cols []fzfColumn, values []string, colorize int) string {
	cells := make([]string, 0, len(cols))

	for i, c := range cols {
		v := values[i]

		if c.right {
			v = padLeft(v, c.width)
		} else {
			v = padRight(v, c.width)
		}

		if i == colorize {
			v = BoldYellow + v + Reset
		}

		cells = append(cells, v)
	}

	return strings.Join(cells, " ")
}

// headerRow builds a pinned column header row (a single line — the inline
// header border draws the separator).
//
// The row starts with an ID entry because --with-nth also applies to
// --header-lines: when it drops field 1 the ID label disappears along with
// the id column, and when it doesn't the label documents the hidden column.
func headerRow(cols []fzfColumn) string {
	labels := make([]string, 0, len(cols))

	for _, c := range cols {
		if c.right {
			labels = append(labels, padLeft(c.name, c.width))
		} else {
			labels = append(labels, padRight(c.name, c.width))
		}
	}

	return BoldBlue + "ID" + Reset + "\t" + BoldBlue + strings.Join(labels, " ") + Reset
}

// albumColumns defines the visible columns of the albums view.
var albumColumns = []fzfColumn{
	{"Name", 32, false},
	{"Artist", 20, false},
	{"Year", 4, true},
	{"Genre", 16, false},
	{"Songs", 3, true},
	{"Time", 6, true},
}

// songColumns defines the visible columns of the songs view.
var songColumns = []fzfColumn{
	{"#", 5, true},
	{"Title", 32, false},
	{"Artist", 18, false},
	{"Album", 18, false},
	{"Time", 6, true},
	{"Bitrate", 8, true},
	{"Fmt", 4, false},
	{"Size", 8, true},
}

// albumsColumnHeaders returns the pinned header row for the albums view.
func albumsColumnHeaders() string {
	return headerRow(albumColumns)
}

// songsColumnHeaders returns the pinned header row for the songs view.
func songsColumnHeaders() string {
	return headerRow(songColumns)
}

// FormatAlbumsForFzf formats albums as tab-separated fzf entries, where the
// first field is the album id, the second is the visible row, and the rest
// are hidden fields used by the preview.
func FormatAlbumsForFzf(albums []subsonic.Album) string {
	var sb strings.Builder

	for _, a := range albums {
		values := []string{
			a.Name,
			a.ParentName,
			strconv.Itoa(a.Year),
			a.Genre,
			strconv.Itoa(a.SongCount),
			formatDuration(a.Duration),
		}

		line := fmt.Sprintf(
			"%s\t%s\t%d\t%s\t%d\t%s\n",
			a.ID,
			renderRow(albumColumns, values, 0),
			a.Year,
			a.Genre,
			a.SongCount,
			formatDuration(a.Duration),
		)

		sb.WriteString(line)
	}

	return sb.String()
}

// FormatSongsForFzf formats songs as tab-separated fzf entries, where the
// first field is the song id, the second is the visible row, and the rest
// are hidden fields used by the preview.
func FormatSongsForFzf(songs []subsonic.Song) string {
	var sb strings.Builder

	for _, s := range songs {
		track := fmt.Sprintf("%02d", s.Track)
		if s.DiscNumber > 1 {
			track = fmt.Sprintf("%02d-%d", s.Track, s.DiscNumber)
		}

		size := fmt.Sprintf("%.1fMB", float64(s.Size)/(1024*1024))

		values := []string{
			track,
			s.Title,
			s.ArtistName,
			s.ParentName,
			formatDuration(s.Duration),
			strconv.Itoa(s.BitRate) + "Kbps",
			s.Suffix,
			size,
		}

		line := fmt.Sprintf(
			"%s\t%s\t%s\t%s\t%d\t%s\t%s\n",
			s.ID,
			renderRow(songColumns, values, 1),
			track,
			formatDuration(s.Duration),
			s.BitRate,
			s.Suffix,
			size,
		)

		sb.WriteString(line)
	}

	return sb.String()
}
