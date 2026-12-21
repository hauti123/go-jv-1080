package gui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/midi/player"
)

// layoutModals draws the open modal dialogs (file selection / auto-play
// config) as overlays on top of everything (deferred to the end of the
// frame, like the app's warning dialog). It must be called at the end of
// the frame.
func (b *playerBar) layoutModals(gtx layout.Context) {
	if b.showFileDlg {
		b.layoutFileDlg(gtx)
	}
	if b.showAutoDlg {
		b.layoutAutoDlg(gtx)
	}
}

// modalFrame handles the scrim and draws the dialog panel; content is
// drawn inside the panel at offset (pad, pad).
func (b *playerBar) modalFrame(gtx layout.Context, wDp, hDp int, title string, content func(gtx layout.Context, x, y int)) {
	th := b.th
	// scrim: consume all presses while a dialog is open
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &b.tagScrim, Kinds: pointer.Press}); !ok {
			break
		}
	}
	m := op.Record(gtx.Ops)
	cs := clip.Rect{Min: image.Pt(-1<<20, -1<<20), Max: image.Pt(1<<20, 1<<20)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &b.tagScrim)
	cs.Pop()
	scrim := th.Background
	scrim.A = 160
	paint.FillShape(gtx.Ops, scrim, clip.Rect{Min: image.Pt(-1 << 20, -1 << 20), Max: image.Pt(1 << 20, 1 << 20)}.Op())

	win := gtx.Constraints.Max
	pw := gtx.Dp(unit.Dp(wDp))
	ph := gtx.Dp(unit.Dp(hDp))
	x := (win.X - pw) / 2
	if x < 0 {
		x = 0
	}
	y := (win.Y - ph) / 2
	if y < 0 {
		y = 0
	}
	widget.Offset(gtx, x, y, func() {
		widget.FillRect(gtx, 0, 0, float32(pw), float32(ph), th.PanelTop)
		widget.StrokeRect(gtx, 0, 0, float32(pw), float32(ph), gtx.Dp(unit.Dp(6)), th.Border)
		cell := gtx.Dp(widget.FontCellDp)
		widget.Offset(gtx, 12, 10, func() { widget.DrawPixelText(gtx, title, cell) })
		content(gtx, 12, 30)
	})
	op.Defer(gtx.Ops, m.Stop())
}

// dlgButton draws one dialog button and reports presses.
func (b *playerBar) dlgButton(gtx layout.Context, tag *barTag, x, y, w, h int, label string) {
	th := b.th
	cs := clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	cs.Pop()
	widget.FillRect(gtx, float32(x), float32(y), float32(w), float32(h), th.PanelEdge)
	widget.FillRect(gtx, float32(x)+1, float32(y)+1, float32(w)-2, float32(h)-2, th.PanelBot)
	cell := widget.FitCell(gtx, label, w-12)
	sz := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, x+(w-sz.X)/2, y+(h-sz.Y)/2, func() { widget.DrawPixelText(gtx, label, cell) })
}

func pressedTag(gtx layout.Context, tag *barTag) bool {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			return false
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			return true
		}
	}
}

// refreshDir reloads the file dialog's directory listing.
func (b *playerBar) refreshDir() {
	if b.dir == "" {
		b.dir = "."
	}
	des, err := os.ReadDir(b.dir)
	b.entries = nil
	if err != nil {
		if b.onStatus != nil {
			b.onStatus(fmt.Sprintf("cannot read dir: %v", err))
		}
		return
	}
	if b.dir != "." && b.dir != string(filepath.Separator) {
		b.entries = append(b.entries, fileEntry{name: "..", isDir: true, path: filepath.Dir(b.dir)})
	}
	var dirs, files []fileEntry
	for _, de := range des {
		p := filepath.Join(b.dir, de.Name())
		if de.IsDir() {
			dirs = append(dirs, fileEntry{name: de.Name() + "/", isDir: true, path: p})
		} else if ext := strings.ToLower(filepath.Ext(de.Name())); ext == ".mid" || ext == ".midi" {
			files = append(files, fileEntry{name: de.Name(), path: p})
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].name < dirs[j].name })
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	b.entries = append(append(b.entries, dirs...), files...)
	b.fileTags = make([]barTag, len(b.entries))
}

// layoutFileDlg draws the modal file selection dialog.
func (b *playerBar) layoutFileDlg(gtx layout.Context) {
	th := b.th
	b.modalFrame(gtx, 460, 320, "SELECT MIDI FILE", func(gtx layout.Context, x, y int) {
		pw := gtx.Dp(unit.Dp(460)) - 24
		ph := gtx.Dp(unit.Dp(320)) - 30 - 34
		// current directory
		cell := gtx.Dp(widget.FontCellDp)
		widget.Offset(gtx, x, y, func() { widget.DrawPixelText(gtx, b.dir, cell) })
		// entry list
		widget.Offset(gtx, x, y+16, func() {
			widget.FillRect(gtx, 0, 0, float32(pw), float32(ph), th.PanelBot)
			widget.StrokeRect(gtx, 0, 0, float32(pw), float32(ph), gtx.Dp(unit.Dp(4)), th.PanelEdge)
			listGtx := gtx
			listGtx.Constraints.Max = image.Pt(pw, ph)
			b.fileList.Layout(listGtx, len(b.entries), func(gtx layout.Context, i int) layout.Dimensions {
				e := b.entries[i]
				rh := gtx.Dp(unit.Dp(18))
				cs := clip.Rect{Max: image.Pt(pw, rh)}.Push(gtx.Ops)
				event.Op(gtx.Ops, &b.fileTags[i])
				cs.Pop()
				if pressedTag(gtx, &b.fileTags[i]) {
					if e.isDir {
						b.dir = e.path
						b.refreshDir()
					} else {
						b.loadFile(e.path)
					}
				}
				widget.Offset(gtx, 6, (rh-gtx.Dp(widget.FontCellDp)*2)/2, func() {
					widget.DrawPixelText(gtx, e.name, gtx.Dp(widget.FontCellDp))
				})
				return layout.Dimensions{Size: image.Pt(pw, rh)}
			})
		})
		// close button
		b.dlgButton(gtx, &b.tagDlgClose, x, y+16+ph+8, gtx.Dp(unit.Dp(90)), gtx.Dp(unit.Dp(22)), "CLOSE")
		if pressedTag(gtx, &b.tagDlgClose) {
			b.showFileDlg = false
		}
	})
}

// loadFile loads a MIDI file into the player and updates the display.
func (b *playerBar) loadFile(path string) {
	song, err := player.LoadFile(path)
	if err != nil {
		if b.onStatus != nil {
			b.onStatus(err.Error())
		}
		return
	}
	song.Name = filepath.Base(path)
	b.player.SetSong(song)
	b.source = song.Name
	b.showFileDlg = false
	if b.onStatus != nil {
		b.onStatus(fmt.Sprintf("loaded %s (%s, %d events)", song.Name, formatTime(song.Duration()), len(song.Events)))
	}
}

// autoConfig builds the AutoConfig from the dialog widgets.
func (b *playerBar) autoConfig() player.AutoConfig {
	c := player.DefaultAutoConfig()
	c.Root = b.ddRoot.Value()
	c.Minor = b.ddMode.Value() == 1
	c.Pattern = b.ddPattern.Value()
	c.Dir = b.ddDir.Value()
	c.LowBase = uint8(36 + 12*b.ddLow.Value())
	c.HighBase = uint8(60 + 12*b.ddHigh.Value())
	return c
}

// layoutAutoDlg draws the modal auto-play configuration dialog.
func (b *playerBar) layoutAutoDlg(gtx layout.Context) {
	b.modalFrame(gtx, 480, 300, "AUTO PLAY CONFIG", func(gtx layout.Context, x, y int) {
		// two columns of dropdowns
		col := func(dx int, dds ...*widget.Dropdown) {
			for i, dd := range dds {
				widget.Offset(gtx, x+dx, y+i*gtx.Dp(unit.Dp(52)), func() {
					dd.Layout(gtx, b.th)
				})
			}
		}
		col(0, b.ddRoot, b.ddMode, b.ddPattern)
		col(gtx.Dp(unit.Dp(250)), b.ddDir, b.ddLow, b.ddHigh)
		// buttons: APPLY (generates and selects the auto mode), CLOSE
		by := gtx.Dp(unit.Dp(300)) - 30 - 26
		b.dlgButton(gtx, &b.tagDlgApply, x, by, gtx.Dp(unit.Dp(150)), gtx.Dp(unit.Dp(24)), "APPLY")
		b.dlgButton(gtx, &b.tagDlgClose, x+gtx.Dp(unit.Dp(456))-gtx.Dp(unit.Dp(90)), by, gtx.Dp(unit.Dp(90)), gtx.Dp(unit.Dp(24)), "CLOSE")
		if pressedTag(gtx, &b.tagDlgApply) {
			c := b.autoConfig()
			song := c.Song()
			b.player.SetSong(song)
			b.source = c.Describe()
			b.showAutoDlg = false
			if b.onStatus != nil {
				b.onStatus("auto mode: " + c.Describe())
			}
		}
		if pressedTag(gtx, &b.tagDlgClose) {
			b.showAutoDlg = false
		}
	})
}
