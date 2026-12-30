package player

// Scrobbling daemon tracking playback state over the mpv IPC socket.

import (
	"log/slog"
	"net"
	"net/url"
	"sync"
	"time"

	"github.com/mstcl/aquamarine/internal/subsonic"
	"github.com/mstcl/mpv"
)

// Observed mpv properties and their event ids.
// ref: https://mpv.readthedocs.io/en/latest/api.html#mpv.Mpv.observe_property
const (
	propTimePos = iota + 1
	propDuration
	propPause
	propIdleActive
	propPath
)

// maxScrobbleThreshold caps the half-duration threshold, in seconds.
const maxScrobbleThreshold = 240.0

// TrackState is the in-memory state of the track mpv is currently playing.
type TrackState struct {
	SongID    string
	Duration  float64
	Elapsed   float64
	Paused    bool
	Scrobbled bool
}

// scrobbler holds playback state and submits scrobbles to Subsonic.
type scrobbler struct {
	mu     sync.Mutex
	client *subsonic.Client
	state  TrackState
}

// threshold returns the elapsed seconds after which the current track
// should be scrobbled. Tracks of unknown duration are scrobbled after
// maxScrobbleThreshold.
func (s *scrobbler) threshold() (float64, bool) {
	if s.state.Duration <= 0 {
		return maxScrobbleThreshold, true
	}

	return min(s.state.Duration/2, maxScrobbleThreshold), true
}

// scrobble submits the current track if the scrobble threshold has been
// reached, guarding against duplicate submissions.
func (s *scrobbler) scrobble() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state.Scrobbled || s.state.SongID == "" {
		return
	}

	threshold, ok := s.threshold()
	if !ok || s.state.Elapsed < threshold {
		return
	}

	if err := s.client.Scrobble(s.state.SongID, true); err != nil {
		Logger.Warn("scrobble failed", slog.String("error", err.Error()))
	} else {
		Logger.Info(
			"scrobbled track",
			slog.String("id", s.state.SongID),
			slog.Float64("elapsed", s.state.Elapsed),
		)
	}

	s.state.Scrobbled = true
}

// setElapsed updates the playback position and scrobbles once the
// threshold is crossed.
func (s *scrobbler) setElapsed(seconds float64) {
	s.mu.Lock()
	s.state.Elapsed = seconds
	s.mu.Unlock()

	s.scrobble()
}

// setDuration updates the track duration.
func (s *scrobbler) setDuration(seconds float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Duration = seconds
}

// setPaused updates the paused flag.
func (s *scrobbler) setPaused(paused bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Paused = paused
}

// setNowPlaying sends a "now playing" notification for the current track so
// scrobble services can display what is currently playing.
func (s *scrobbler) setNowPlaying() {
	if s.state.SongID == "" || s.state.Scrobbled {
		return
	}

	if err := s.client.Scrobble(s.state.SongID, false); err != nil {
		Logger.Warn("now playing failed", slog.String("error", err.Error()))
	} else {
		Logger.Info("now playing", slog.String("id", s.state.SongID))
	}
}

// setPath maps the stream url mpv is playing back to a song id, resetting
// the state when the track changes.
func (s *scrobbler) setPath(streamURL string) {
	id := songIDFromStreamURL(streamURL)
	if id == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if id == s.state.SongID {
		return
	}

	s.state = TrackState{SongID: id}

	Logger.Debug("now following track", slog.String("id", id))

	s.setNowPlaying()
}

// reset clears the state, e.g. when playback stops or the queue drains.
func (s *scrobbler) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = TrackState{}
}

// songIDFromStreamURL extracts the Subsonic song id from a stream url.
func songIDFromStreamURL(streamURL string) string {
	u, err := url.Parse(streamURL)
	if err != nil {
		return ""
	}

	return u.Query().Get("id")
}

// observedProperties maps property-change event ids to property names.
var observedProperties = map[int]string{
	propTimePos:    "time-pos",
	propDuration:   "duration",
	propPause:      "pause",
	propIdleActive: "idle-active",
	propPath:       "path",
}

// propertyHandlers maps observed property ids to their state updaters.
var propertyHandlers = map[int]func(*scrobbler, interface{}){
	propTimePos:    updateElapsed,
	propDuration:   updateDuration,
	propPause:      updatePaused,
	propIdleActive: updateIdle,
	propPath:       updatePath,
}

func updateElapsed(s *scrobbler, data interface{}) {
	if seconds, ok := data.(float64); ok {
		s.setElapsed(seconds)
	}
}

func updateDuration(s *scrobbler, data interface{}) {
	if seconds, ok := data.(float64); ok {
		s.setDuration(seconds)
	}
}

func updatePaused(s *scrobbler, data interface{}) {
	if paused, ok := data.(bool); ok {
		s.setPaused(paused)
	}
}

func updateIdle(s *scrobbler, data interface{}) {
	if idle, ok := data.(bool); ok && idle {
		s.reset()
	}
}

func updatePath(s *scrobbler, data interface{}) {
	if path, ok := data.(string); ok {
		s.setPath(path)
	}
}

// waitForSocket waits until the mpv IPC socket accepts connections.
func waitForSocket(path string) error {
	var lastErr error

	for range 10 {
		conn, err := net.Dial("unix", path)
		if err == nil {
			conn.Close()

			return nil
		}

		lastErr = err
		time.Sleep(300 * time.Millisecond)
	}

	return lastErr
}

// observeAll subscribes the monitor to the properties it needs.
func observeAll(c *mpv.Client) error {
	for id, property := range observedProperties {
		if err := c.ObserveProperty(id, property); err != nil {
			return err
		}
	}

	return nil
}

// syncInitialState primes the scrobbler state from current properties, in
// case their initial change events were dropped.
func syncInitialState(s *scrobbler, c *mpv.Client) {
	if path, err := c.Path(); err == nil {
		s.setPath(path)
	}

	if duration, err := c.Duration(); err == nil {
		s.setDuration(duration)
	}

	if paused, err := c.Pause(); err == nil {
		s.setPaused(paused)
	}

	if position, err := c.Position(); err == nil {
		s.mu.Lock()
		s.state.Elapsed = position
		s.mu.Unlock()
	}
}

// handleEvent applies an mpv event to the scrobbler.
func handleEvent(s *scrobbler, ev *mpv.Response) {
	switch ev.Event {
	case "property-change":
		if update, ok := propertyHandlers[ev.ID]; ok {
			update(s, ev.Data)
		}
	case "end-file":
		s.mu.Lock()
		elapsed, songID := s.state.Elapsed, s.state.SongID
		s.mu.Unlock()

		Logger.Debug(
			"track ended",
			slog.String("reason", ev.Reason),
			slog.String("id", songID),
			slog.Float64("elapsed", elapsed),
		)

		if ev.Reason == "eof" {
			s.scrobble()
		}

		s.reset()
	}
}

// RunMonitor runs the scrobbling daemon: it tracks the playback state of
// the headless mpv instance over its IPC socket and submits scrobbles to
// Subsonic. It blocks until mpv goes away.
func RunMonitor(client *subsonic.Client) error {
	if !isMPVProcessRunning() {
		return errMPVNotRunning
	}

	if err := writePID(); err != nil {
		return err
	}

	defer clearPID()

	if err := waitForSocket(socketPath); err != nil {
		return err
	}

	ipc, err := mpv.NewIPCClient(socketPath)
	if err != nil {
		return err
	}

	c := mpv.NewClient(ipc)

	s := &scrobbler{client: client}

	if err := observeAll(c); err != nil {
		return err
	}

	syncInitialState(s, c)

	Logger.Debug("monitoring mpv", slog.String("socket", socketPath))

	for {
		select {
		case <-ipc.Done():
			// The connection is gone: mpv has exited, so do the same.
			Logger.Debug("mpv went away, goodbye cruel world")

			return nil
		case ev, ok := <-ipc.Events():
			if !ok {
				return nil
			}

			handleEvent(s, ev)
		}
	}
}
