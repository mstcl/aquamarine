# aquamarine

A tiny headless Subsonic CLI player.

## Features

- Browse a Subsonic library by artists / albums / tracks.
- Queue tracks to a detached headless [mpv](https://mpv.io/) instance.
- Run a background daemon to scrobble tracks as they are played.
- Easy integration with [fzf](https://github.com/junegunn/fzf) (see [Usage](#usage)).
- Expose simple playback controls if you don't have playerctl or mpris set up.

## Configuration

By default, configuration is expected to live under
`$XDG_CONFIG_HOME/aquamarine/config.json`. Override this with `aquamarine -c <path_to_config> ...`

Available fields:

```json
{
	"username": "user",
	"password": "password",
	"password_cmd": "echo password",
	"host": "https://example.org"
}
```

- `username`: subsonic username
- `password`: plain text subsonic password
- `password_cmd`: alternative a shell command that returns the password to stdout
- `host`: subsonic endpoint (without `/rest`)

## Usage

Show all subcommands and their flags:

`aquamarine [subcommand] -h`

### Queue

`aquamarine queue <album/track ID>`

### Interactive

`aquamarine queue`

This allows you to select an artist and display their albums, the latter you
can queue with `ctrl-a` and scrobble with `ctrl-s`. Alternative selecting an
album displays the tracks, which you can individually queue by accepting them
(`enter`) or scrobble with `ctrl-s`.

### Scrobble albums/tracks manually

`aquamarine scrobble <album/track ID>`

### Media controls

`aquamarine media [toggle|next|prev|stop|kill|now]`

## Integration with playerctl

With [mpv-mpris](https://github.com/hoyon/mpv-mpris), we can use
[playerctl](https://github.com/altdesktop/playerctl) to play/pause, go to next
track or previous track, stop the queue, query song metadata, etc.
