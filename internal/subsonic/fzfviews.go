package subsonic

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

var topLabel string = "Subsonic music library"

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
	{Key: "ctrl-a", Action: "become(aquamarine queue {9})", Description: "Queue album"},
	{Key: "ctrl-s", Action: "become(aquamarine scrobble {1})", Description: "Scrobble track"},
	{Key: "enter", Action: "accept", Description: "Queue track"},
}

var fzfArtistsPreview string = "echo 'ID: {1}\nAlbum count: {3}'"

var fzfAlbumsPreview string = "echo 'ID: {1}\nYear: {4}\nGenre: {5}\nSong count: {6}\nDuration: {7}'"

var fzfTracksPreview string = "echo 'ID: {1}\nTrack: {2}/{4}\nType: {5}\nBit-rate: {6}\nDuration: {7}\nSize: {8}'"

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

func fzfWrapper(entries string, preview string, binds []Binding, args []string) (string, error) {
	args = append(
		args,
		"--preview", preview,
	)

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
	fmt.Println(stdout.String())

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
	return fzfWrapper(artists, fzfArtistsPreview, fzfArtistsBinds, fzfDefaultArgs())
}

func fzfAlbumsView(albums string) (string, error) {
	return fzfWrapper(albums, fzfAlbumsPreview, fzfAlbumsBinds, fzfDefaultArgs())
}

func fzfSongsView(songs string) (string, error) {
	args := fzfDefaultArgs()
	args = append(args, "--with-nth", "2,3")

	return fzfWrapper(songs, fzfTracksPreview, fzfTracksBinds, args)
}
