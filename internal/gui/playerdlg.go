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

// Modal dialog actions (ids for dlgHits).
const (
	dlgActClose = iota + 1
	dlgActApply
	dlgActFileRow // id base; row index = id - dlgActFileRow - 1... use separate field
)

// dlgHit is a clickable rect of a modal dialog in window coordinates.
type dlgHit struct {
	rect image.Rectangle
	id   int
	row  int // file row index for file rows
}

// layoutModals draws the open modal dialogs (file selection / auto-play
// config) as overlays on top of everything (deferred to the end of the
// frame, like the app's warning dialog). While a modal is open it owns
// the single input tag (tagModal) of the frame; presses inside the panel
// are mapped to the recorded dialog hit rects, presses outside dismiss
// the dialog. It must be called at the end of the frame.
func (b *playerBar) layoutModals(gtx layout.Context) {
	if !b.showFileDlg && !b.showAutoDlg {
		return
	}
	// the single input tag for this frame: full window
	cs := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &b.tagModal)
	cs.Pop()
	b.dlgHits = b.dlgHits[:0]
	if b.showFileDlg {
		b.layoutFileDlg(gtx)
	}
	if b.showAutoDlg {
		b.layoutAutoDlg(gtx)
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &b.tagModal, Kinds: pointer.Press})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok || e.Kind != pointer.Press || e.Buttons != pointer.ButtonPrimary {
			continue
		}
		p := image.Pt(int(e.Position.X), int(e.Position.Y))
		if !p.In(b.dlgPanel) {
			// press outside the panel dismisses the dialog
			b.showFileDlg = false
			b.showAutoDlg = false
			continue
		}
		for _, h := range b.dlgHits {
			if p.In(h.rect) {
				b.runDlgAction(h)
				break
			}
		}
	}
}

// runDlgAction executes a dialog hit action.
func (b *playerBar) runDlgAction(h dlgHit) {
	switch {
	case h.id == dlgActClose:
		b.showFileDlg = false
		b.showAutoDlg = false
	case h.id == dlgActApply:
		c := b.autoConfig()
		song := c.Song()
		b.player.SetSong(song)
		b.source = c.Describe()
		b.showAutoDlg = false
		if b.onStatus != nil {
			b.onStatus("auto mode: " + c.Describe())
		}
	case h.id == dlgActFileRow:
		if h.row < len(b.entries) {
			e := b.entries[h.row]
			if e.isDir {
				b.dir = e.path
				b.refreshDir()
			} else {
				b.loadFile(e.path)
			}
		}
	}
}

// addDlgHit records a clickable rect in window coordinates.
func (b *playerBar) addDlgHit(id, x, y, w, h, row int) {
	b.dlgHits = append(b.dlgHits, dlgHit{rect: image.Rect(x, y, x+w, y+h), id: id, row: row})
}

// modalFrame draws the dialog panel (deferred, on top of everything) and
// runs content inside it. px, py is the panel origin in window coords.
func (b *playerBar) modalFrame(gtx layout.Context, wDp, hDp int, title string, content func(gtx layout.Context, px, py int)) {
	th := b.th
	m := op.Record(gtx.Ops)
	// dim the background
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
	b.dlgPanel = image.Rect(x, y, x+pw, y+ph)
	widget.Offset(gtx, x, y, func() {
		widget.FillRect(gtx, 0, 0, float32(pw), float32(ph), th.PanelTop)
		widget.StrokeRect(gtx, 0, 0, float32(pw), float32(ph), gtx.Dp(unit.Dp(6)), th.Border)
		cell := gtx.Dp(widget.FontCellDp)
		widget.Offset(gtx, 12, 10, func() { widget.DrawPixelText(gtx, title, cell) })
		content(gtx, x+12, y+30)
	})
	op.Defer(gtx.Ops, m.Stop())
}

// dlgButton draws one dialog button and records its hit rect (px, py =
// button origin in window coords).
func (b *playerBar) dlgButton(gtx layout.Context, id, px, py, w, h int, label string) {
	th := b.th
	widget.FillRect(gtx, float32(px), float32(py), float32(w), float32(h), th.PanelEdge)
	widget.FillRect(gtx, float32(px)+1, float32(py)+1, float32(w)-2, float32(h)-2, th.PanelBot)
	cell := widget.FitCell(gtx, label, w-12)
	sz := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, px+(w-sz.X)/2, py+(h-sz.Y)/2, func() { widget.DrawPixelText(gtx, label, cell) })
	b.addDlgHit(id, px, py, w, h, 0)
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
}

// layoutFileDlg draws the modal file selection dialog.
func (b *playerBar) layoutFileDlg(gtx layout.Context) {
	th := b.th
	b.modalFrame(gtx, 460, 320, "SELECT MIDI FILE", func(gtx layout.Context, px, py int) {
		pw := gtx.Dp(unit.Dp(460)) - 24
		ph := gtx.Dp(unit.Dp(320)) - 30 - 34
		cell := gtx.Dp(widget.FontCellDp)
		widget.Offset(gtx, px, py, func() { widget.DrawPixelText(gtx, b.dir, cell) })
		// entry list
		widget.Offset(gtx, px, py+16, func() {
			widget.FillRect(gtx, 0, 0, float32(pw), float32(ph), th.PanelBot)
			widget.StrokeRect(gtx, 0, 0, float32(pw), float32(ph), gtx.Dp(unit.Dp(4)), th.PanelEdge)
			listGtx := gtx
			listGtx.Constraints.Max = image.Pt(pw, ph)
			b.fileList.Layout(listGtx, len(b.entries), func(gtx layout.Context, i int) layout.Dimensions {
				rh := gtx.Dp(unit.Dp(18))
				b.addDlgHit(dlgActFileRow, px, py+16+i*rh, pw, rh, i)
				widget.Offset(gtx, 6, (rh-gtx.Dp(widget.FontCellDp)*2)/2, func() {
					widget.DrawPixelText(gtx, b.entries[i].name, gtx.Dp(widget.FontCellDp))
				})
				return layout.Dimensions{Size: image.Pt(pw, rh)}
			})
		})
		// close button
		b.dlgButton(gtx, dlgActClose, px, py+16+ph+8, gtx.Dp(unit.Dp(90)), gtx.Dp(unit.Dp(22)), "CLOSE")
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
	b.modalFrame(gtx, 480, 300, "AUTO PLAY CONFIG", func(gtx layout.Context, px, py int) {
		// two columns of dropdowns
		col := func(dx int, dds ...*widget.Dropdown) {
			for i, dd := range dds {
				widget.Offset(gtx, px+dx, py+i*gtx.Dp(unit.Dp(52)), func() {
					dd.Layout(gtx, b.th)
				})
			}
		}
		col(0, b.ddRoot, b.ddMode, b.ddPattern)
		col(gtx.Dp(unit.Dp(250)), b.ddDir, b.ddLow, b.ddHigh)
		// buttons: APPLY (generates and selects the auto mode), CLOSE
		by := py + gtx.Dp(unit.Dp(300)) - 30 - 26
		b.dlgButton(gtx, dlgActApply, px, by, gtx.Dp(unit.Dp(150)), gtx.Dp(unit.Dp(24)), "APPLY")
		b.dlgButton(gtx, dlgActClose, px+gtx.Dp(unit.Dp(480))-24-gtx.Dp(unit.Dp(90)), by, gtx.Dp(unit.Dp(90)), gtx.Dp(unit.Dp(24)), "CLOSE")
	})
}
