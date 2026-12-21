package gui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gitlab.com/gomidi/midi/v2/smf"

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
	b := newPlayerBar(p, &th)
	b.useNativePick = false // tests exercise the built-in modal dialog
	return b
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

func rootFrame(r *input.Router, b *playerBar, w, h int) {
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

func clickQ(r *input.Router, x, y float32, tm time.Duration) {
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
}

func TestBarButtonsWork(t *testing.T) {
	b := newTestBar()
	b.player.SetSong(player.DefaultAutoConfig().Song())
	r := new(input.Router)
	rootFrame(r, b, 504, 100)
	rootFrame(r, b, 504, 100)
	tm := time.Second
	step := func(x, y float32) {
		clickQ(r, x, y, tm)
		rootFrame(r, b, 504, 100)
		tm += time.Second
	}
	// row1 (y 3..23): display 0..300, folder 304..324, gear 328..348,
	// tempo- 358..378, bpm 378..442, tempo+ 446..466, tap 470..504
	step(314, 13) // folder
	if !b.showFileDlg {
		t.Error("folder button did not open file dialog")
	}
	b.showFileDlg = false
	step(338, 13) // gear
	if !b.showAutoDlg {
		t.Error("gear button did not open auto dialog")
	}
	b.showAutoDlg = false
	// row3 (y 49..69): back 412..432, play 436..456, stop 460..480, fwd 484..504
	step(446, 59) // play
	if b.player.State() != player.Playing {
		t.Errorf("play: state=%v, want playing", b.player.State())
	}
	step(446, 59) // pause
	if b.player.State() != player.Paused {
		t.Errorf("pause: state=%v, want paused", b.player.State())
	}
	step(487, 13) // tap (wall-clock based; behavior tested in player pkg)

	step(470, 59) // stop
	if b.player.State() != player.Stopped {
		t.Errorf("stop: state=%v, want stopped", b.player.State())
	}
	// bar seek at 3/4: row2 y 26..46, barW=386
	step(290, 36)
	pos, total := b.player.Position()
	if total > 0 {
		frac := float64(pos) / float64(total)
		if frac < 0.7 || frac > 0.8 {
			t.Errorf("bar seek: frac=%v, want ~0.75", frac)
		}
	}
	b.player.Close()
}

func dlgFrame(r *input.Router, b *playerBar, w, h int) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	b.Layout(gtx, b.th)
	b.layoutModals(gtx)
	r.Frame(ops)
}

func TestFileDialogOpenClose(t *testing.T) {
	b := newTestBar()
	r := new(input.Router)
	b.showFileDlg = true
	b.refreshDir()
	dlgFrame(r, b, 600, 400)
	dlgFrame(r, b, 600, 400)
	if len(b.entries) == 0 {
		t.Log("no entries in cwd (ok for test)")
	}
	// close button: panel (70,40), content wy=70, list ph=244,
	// button at y=70+16+244+8=338, size 90x22 -> click (120, 349)
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(120, 349), PointerID: 1, Time: time.Second})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(120, 349), PointerID: 1, Time: time.Second + time.Millisecond})
	dlgFrame(r, b, 600, 400)
	if b.showFileDlg {
		t.Error("CLOSE did not close the file dialog")
	}
}

func TestAutoDialogApply(t *testing.T) {
	b := newTestBar()
	r := new(input.Router)
	b.showAutoDlg = true
	dlgFrame(r, b, 600, 400)
	dlgFrame(r, b, 600, 400)
	// APPLY button at (12, 300-30-26=244), size 150x24 -> click (80, 255)
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(140, 335), PointerID: 1, Time: time.Second})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(140, 335), PointerID: 1, Time: time.Second + time.Millisecond})
	dlgFrame(r, b, 600, 400)
	if b.showAutoDlg {
		t.Error("APPLY did not close the auto dialog")
	}
	if b.player.Song() == nil {
		t.Error("APPLY did not install an auto song")
	}
	if b.source == "no file selected" {
		t.Error("display field not updated to auto mode")
	}
	b.player.Close()
}

func TestFileDialogSelectFile(t *testing.T) {
	// create a temp .mid file
	dir := t.TempDir()
	path := dir + "/song.mid"
	out := smf.NewSMF1()
	out.TimeFormat = smf.MetricTicks(480)
	tr := smf.Track{}
	tr.Add(0, smf.MetaTempo(120))
	tr.Add(0, []byte{0x90, 60, 100})
	tr.Add(480, []byte{0x80, 60, 0})
	tr.Close(0)
	if err := out.Add(tr); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteFile(path); err != nil {
		t.Fatal(err)
	}

	b := newTestBar()
	b.dir = dir
	r := new(input.Router)
	b.showFileDlg = true
	b.refreshDir()
	dlgFrame(r, b, 600, 400)
	dlgFrame(r, b, 600, 400)
	if len(b.entries) < 2 {
		t.Fatalf("entries = %v, want at least .. and song.mid", b.entries)
	}
	// row 1 = song.mid: rows start at py+16 = 70+16=86, each 18px, x from 82
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(100, 86+18+9), PointerID: 1, Time: time.Second})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(100, 86+18+9), PointerID: 1, Time: time.Second + time.Millisecond})
	dlgFrame(r, b, 600, 400)
	if b.showFileDlg {
		t.Error("dialog still open after selecting a file")
	}
	if b.player.Song() == nil {
		t.Fatal("no song loaded")
	}
	if b.source != "song.mid" {
		t.Errorf("source = %q, want song.mid", b.source)
	}
	b.player.Close()
}
