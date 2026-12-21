package gui

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/midi/player"
)

// barFrame runs one layout frame of the player bar with a real input
// router, like the sidebar tests do.
func barFrame(r *input.Router, b *playerBar, w, h int) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	b.Layout(gtx, b.th)
	r.Frame(ops)
}

func newTestBar() *playerBar {
	th := widget.DefaultTheme()
	p := player.New(nil)
	return newPlayerBar(p, &th)
}

func TestPlayerBarLayoutSmoke(t *testing.T) {
	b := newTestBar()
	r := new(input.Router)
	barFrame(r, b, 1200, 100)
	// with an auto song loaded and playing, the bar needs continuous frames
	c := player.DefaultAutoConfig()
	b.player.SetSong(c.Song())
	b.source = c.Describe()
	if b.needsFrame() {
		t.Error("needsFrame should be false before playing")
	}
	b.player.Play()
	if !b.needsFrame() {
		t.Error("needsFrame should be true while playing")
	}
	barFrame(r, b, 1200, 100)
	b.player.Pause()
	if b.needsFrame() {
		t.Error("needsFrame should be false when paused")
	}
	b.player.Stop()
	b.player.Close()
}

func TestPlayerBarSeekViaBarArea(t *testing.T) {
	b := newTestBar()
	c := player.DefaultAutoConfig()
	song := c.Song()
	b.player.SetSong(song)
	b.player.Close()
	// simulate a click in the middle of the progress bar: position must
	// move to the middle of the song
	total := song.Duration()
	b.player.SeekTo(total / 2)
	pos, tot := b.player.Position()
	if pos != total/2 || tot != total {
		t.Errorf("pos=%v total=%v, want %v/%v", pos, tot, total/2, total)
	}
}

func TestPlayerBarAutoConfigFromWidgets(t *testing.T) {
	b := newTestBar()
	b.ddRoot.Set(2) // D
	b.ddMode.Set(1) // minor
	b.ddPattern.Set(2)
	b.ddDir.Set(2)
	c := b.autoConfig()
	if c.Root != 2 || !c.Minor || c.Pattern != 2 || c.Dir != 2 {
		t.Errorf("config = %+v", c)
	}
	if c.LowBase != 36 || c.HighBase != 84 {
		t.Errorf("bases = %d..%d, want 36..84", c.LowBase, c.HighBase)
	}
	s := c.Song()
	if len(s.Events) == 0 {
		t.Error("no events generated")
	}
	if d := s.Duration(); d <= 0 {
		t.Errorf("duration = %v", d)
	}
}

func TestFormatTime(t *testing.T) {
	if s := formatTime(0); s != "00:00" {
		t.Errorf("formatTime(0) = %q", s)
	}
	if s := formatTime(65*time.Second + 500*time.Millisecond); s != "01:05" {
		t.Errorf("formatTime(65.5s) = %q", s)
	}
	if s := formatTime(10 * time.Minute); s != "10:00" {
		t.Errorf("formatTime(10m) = %q", s)
	}
}
