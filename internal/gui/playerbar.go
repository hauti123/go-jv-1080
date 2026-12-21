package gui

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/midi/player"
)

// playerBar is the MIDI player header: a fixed-width block on the right
// side above the existing GUI parts, with three rows —
//
//	row 1: display field (file / auto mode), open-file, auto-config,
//	       tempo -/value/+, tap
//	row 2: progress line with draggable position marker, timestamp right
//	       of it
//	row 3: back 10s, play/pause, stop, fwd 10s
//
// plus two modal dialogs (file selection, auto-play config) drawn as
// overlays on top of everything.
//
// Input handling: a single event tag covers the whole block (multiple
// input ops in one frame misroute in Gio v0.10), and presses are mapped
// to buttons via the rects recorded during layout.
type playerBar struct {
	player *player.Player
	th     *widget.Theme

	// onStatus reports a message to the app status line.
	onStatus func(string)

	// source is the text of the display field (file base name or the
	// auto mode description).
	source string

	// modal dialog state
	showFileDlg bool
	showAutoDlg bool
	dir         string
	entries     []fileEntry
	fileTags    []barTag
	// useNativePick: on Windows the folder button opens the native
	// file dialog; otherwise (and in tests) the built-in modal dialog
	// is used.
	useNativePick bool

	// auto config dialog widgets
	ddRoot    *widget.Dropdown
	ddMode    *widget.Dropdown
	ddPattern *widget.Dropdown
	ddDir     *widget.Dropdown
	ddLow     *widget.Dropdown
	ddHigh    *widget.Dropdown

	// tagBlock is the single input tag of the bar (active when no modal is
	// open); tagModal is the single input tag while a modal dialog is open.
	// Gio v0.10 misroutes presses when several input ops are registered in
	// one frame, so exactly one of them is registered per frame.
	tagBlock barTag
	tagModal barTag

	// hit rects of the current frame (block-local for tagBlock,
	// window-local for tagModal)
	hits    []barHit
	dlgHits []dlgHit
	// bar geometry of the current frame (block-local)
	barRect image.Rectangle
	// panel rect of the open modal (window-local)
	dlgPanel image.Rectangle
}

// barTag is an event tag of the player bar.
type barTag struct{}

// barHit associates a clickable rect (block-local) with an action id.
type barHit struct {
	rect image.Rectangle
	id   int
}

// button action ids
const (
	actOpenFile = iota + 1
	actAutoCfg
	actTempoDown
	actTempoUp
	actTap
	actBack
	actPlay
	actStop
	actFwd
	actBar // progress bar seek
)

// fileEntry is one row of the file selection dialog.
type fileEntry struct {
	name  string
	isDir bool
	path  string
}

const (
	barRow1Dp = 26 // display / tempo row
	barRow2Dp = 20 // progress row
	barRow3Dp = 26 // transport row
	barBtnDp  = 20 // square control buttons
	// barWidthDp is the fixed width of the player block: exactly what
	// row 1 requires (display 300 + folder 24 + gear 24 + tempo- 30 +
	// BPM 64 + tempo+ 24 + TAP 38).
	barWidthDp = 504
)

// newPlayerBar returns the player header bound to p.
func newPlayerBar(p *player.Player, th *widget.Theme) *playerBar {
	b := &playerBar{player: p, th: th, source: "no file selected", useNativePick: true}
	roots := make([]string, 12)
	for i := range roots {
		roots[i] = player.NoteNames[i]
	}
	b.ddRoot = widget.NewDropdown("SCALE", "", roots)
	b.ddMode = widget.NewDropdown("MODE", "", []string{"major", "minor"})
	b.ddPattern = widget.NewDropdown("PATTERN", "", []string{"chord full", "chord arp", "scale"})
	b.ddDir = widget.NewDropdown("DIRECTION", "", []string{"up", "down", "up/down"})
	b.ddLow = widget.NewDropdown("LOW BASE", "", baseNoteOptions(36, 60))
	b.ddHigh = widget.NewDropdown("HIGH BASE", "", baseNoteOptions(60, 84))
	b.ddHigh.Set(2) // default C5 when options start at C4(60)
	return b
}

// baseNoteOptions returns note-name options for MIDI notes from..to in
// octave steps (C2, C3, ...).
func baseNoteOptions(from, to int) []string {
	var out []string
	for n := from; n <= to; n += 12 {
		out = append(out, fmt.Sprintf("%s (%d)", player.NoteName(uint8(n)), n))
	}
	return out
}

// needsFrame reports whether the bar needs continuous frames (while
// playing, so the progress marker and timestamp advance).
func (b *playerBar) needsFrame() bool {
	return b.player.State() == player.Playing
}

// Layout draws the three header rows as a fixed-width block (the app
// places the block right-aligned) and handles the control events.
func (b *playerBar) Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	w := gtx.Dp(unit.Dp(barWidthDp))
	h1 := gtx.Dp(unit.Dp(barRow1Dp))
	h2 := gtx.Dp(unit.Dp(barRow2Dp))
	h3 := gtx.Dp(unit.Dp(barRow3Dp))
	b.hits = b.hits[:0]
	b.barRect = image.Rectangle{}
	widget.Offset(gtx, 0, 0, func() { b.layoutRow1(gtx, th, w, h1) })
	widget.Offset(gtx, 0, h1, func() { b.layoutRow2(gtx, th, w, h2, h1) })
	widget.Offset(gtx, 0, h1+h2, func() { b.layoutRow3(gtx, th, w, h3, h1+h2) })
	// one input area over the whole block (only when no modal is open,
	// so that exactly one input tag is registered per frame); events are
	// mapped to the recorded hit rects below
	totalH := h1 + h2 + h3
	if !b.showFileDlg && !b.showAutoDlg {
		cs := clip.Rect{Max: image.Pt(w, totalH)}.Push(gtx.Ops)
		event.Op(gtx.Ops, &b.tagBlock)
		cs.Pop()
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &b.tagBlock, Kinds: pointer.Press | pointer.Drag})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok {
				b.handlePress(e)
			}
		}
	}
	return layout.Dimensions{Size: image.Pt(w, totalH)}
}

// handlePress maps a press/drag position (block-local) to a hit rect and
// runs the action.
func (b *playerBar) handlePress(e pointer.Event) {
	p := image.Pt(int(e.Position.X), int(e.Position.Y))
	for _, h := range b.hits {
		if p.In(h.rect) {
			b.runAction(h.id, p)
			return
		}
	}
}

// runAction executes the action of a hit rect.
func (b *playerBar) runAction(id int, p image.Point) {
	switch id {
	case actOpenFile:
		if b.useNativePick {
			if path, handled := pickMIDIFile(b.dir); handled {
				if path != "" {
					b.loadFile(path)
				}
				break
			}
		}
		b.showFileDlg = true
		b.refreshDir()
	case actAutoCfg:
		b.showAutoDlg = true
	case actTempoDown:
		b.player.SetTempoFactor(b.player.TempoFactor() - 0.1)
	case actTempoUp:
		b.player.SetTempoFactor(b.player.TempoFactor() + 0.1)
	case actTap:
		b.player.Tap()
	case actBack:
		b.player.Seek(-10 * time.Second)
	case actPlay:
		if b.player.State() == player.Playing {
			b.player.Pause()
		} else {
			b.player.Play()
		}
	case actStop:
		b.player.Stop()
	case actFwd:
		b.player.Seek(10 * time.Second)
	case actBar:
		_, total := b.player.Position()
		if r := b.barRect; r.Dx() > 0 {
			f := float64(p.X-r.Min.X) / float64(r.Dx())
			if f < 0 {
				f = 0
			}
			if f > 1 {
				f = 1
			}
			b.player.SeekTo(time.Duration(f * float64(total)))
		}
	}
}

// addHit records a clickable rect in block-local coordinates (x, y are
// the row offsets passed to the row layout functions).
func (b *playerBar) addHit(id, x, y, w, h int) {
	b.hits = append(b.hits, barHit{rect: image.Rect(x, y, x+w, y+h), id: id})
}

// layoutRow1: display field, open-file, auto-config, tempo -/value/+,
// tap — right aligned inside the bar's fixed width.
func (b *playerBar) layoutRow1(gtx layout.Context, th *widget.Theme, w, h int) layout.Dimensions {
	cell := gtx.Dp(widget.FontCellDp)
	dispW := gtx.Dp(unit.Dp(300))
	btn := gtx.Dp(unit.Dp(barBtnDp))
	bpmW := gtx.Dp(unit.Dp(64))
	tapW := gtx.Dp(unit.Dp(34))
	// content widths + gaps, right aligned
	cw := dispW + 4 + btn + 4 + btn + 10 + btn + bpmW + 4 + btn + 4 + tapW
	x := w - cw
	// display field
	widget.Offset(gtx, x, (h-btn)/2, func() {
		s := b.source
		cellF := widget.FitCell(gtx, s, dispW-12)
		if cellF > cell {
			cellF = cell
		}
		widget.FillRect(gtx, 0, 0, float32(dispW), float32(btn), th.PanelBot)
		widget.StrokeRect(gtx, 0, 0, float32(dispW), float32(btn), gtx.Dp(unit.Dp(4)), th.PanelEdge)
		sz := widget.PixelTextSize(s, cellF)
		widget.Offset(gtx, 6, (btn-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cellF) })
	})
	x += dispW + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actOpenFile, x, (h-btn)/2, btn, btn)
		b.iconButton(gtx, th, widget.IconFolder)
	})
	x += btn + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actAutoCfg, x, (h-btn)/2, btn, btn)
		b.iconButton(gtx, th, widget.IconGear)
	})
	x += btn + 10
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actTempoDown, x, (h-btn)/2, btn, btn)
		b.iconButton(gtx, th, -1)
	})
	x += btn
	// tempo display: effective BPM
	widget.Offset(gtx, x, (h-btn)/2, func() {
		bpm := b.player.BPM()
		txt := fmt.Sprintf("%d BPM", int(bpm+0.5))
		widget.FillRect(gtx, 0, 0, float32(bpmW), float32(btn), th.PanelBot)
		widget.StrokeRect(gtx, 0, 0, float32(bpmW), float32(btn), gtx.Dp(unit.Dp(4)), th.PanelEdge)
		sz := widget.PixelTextSize(txt, cell)
		widget.Offset(gtx, (bpmW-sz.X)/2, (btn-sz.Y)/2, func() { widget.DrawPixelText(gtx, txt, cell) })
	})
	x += bpmW + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actTempoUp, x, (h-btn)/2, btn, btn)
		b.iconButton(gtx, th, +1)
	})
	x += btn + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actTap, x, (h-btn)/2, tapW, btn)
		b.textButton(gtx, th, "TAP")
	})
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// layoutRow2: progress line with draggable marker and the timestamp
// right of it. yOff is the row's offset inside the block.
func (b *playerBar) layoutRow2(gtx layout.Context, th *widget.Theme, w, h, yOff int) layout.Dimensions {
	tsW := gtx.Dp(unit.Dp(110))
	barW := w - tsW - gtx.Dp(unit.Dp(8))
	if barW < 20 {
		barW = 20
	}
	b.barRect = image.Rect(0, yOff, barW, yOff+h) // block-local
	b.addHit(actBar, 0, yOff, barW, h)
	pos, total := b.player.Position()
	frac := 0.0
	if total > 0 {
		frac = float64(pos) / float64(total)
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	// the line
	y := float32(h / 2)
	widget.FillRect(gtx, 0, y-1, float32(barW), 2, th.ArcBase)
	// played part
	mx := float32(frac * float64(barW))
	widget.FillRect(gtx, 0, y-1, mx, 2, th.Lit)
	// position marker: circle on top of the line
	r := float32(gtx.Dp(unit.Dp(4)))
	paint.FillShape(gtx.Ops, th.Lit, clip.Ellipse{
		Min: image.Pt(int(mx-r), int(y-r)), Max: image.Pt(int(mx+r), int(y+r)),
	}.Op(gtx.Ops))
	paint.FillShape(gtx.Ops, th.Marker, clip.Ellipse{
		Min: image.Pt(int(mx-r/2), int(y-r/2)), Max: image.Pt(int(mx+r/2), int(y+r/2)),
	}.Op(gtx.Ops))
	// timestamp right of the bar
	s := fmt.Sprintf("%s / %s", formatTime(pos), formatTime(total))
	cell := gtx.Dp(widget.FontCellDp)
	sz := widget.PixelTextSize(s, cell)
	widget.Offset(gtx, barW+gtx.Dp(unit.Dp(8)), (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cell) })
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// layoutRow3: back 10s, play/pause, stop, fwd 10s — right aligned.
// yOff is the row's offset inside the block.
func (b *playerBar) layoutRow3(gtx layout.Context, th *widget.Theme, w, h, yOff int) layout.Dimensions {
	btn := gtx.Dp(unit.Dp(barBtnDp))
	playIcon := widget.IconPlay
	if b.player.State() == player.Playing {
		playIcon = widget.IconPause
	}
	cw := 4*btn + 3*4
	x := w - cw
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actBack, x, yOff+(h-btn)/2, btn, btn)
		b.iconButton(gtx, th, widget.IconBack10)
	})
	x += btn + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actPlay, x, yOff+(h-btn)/2, btn, btn)
		b.iconButton(gtx, th, playIcon)
	})
	x += btn + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actStop, x, yOff+(h-btn)/2, btn, btn)
		b.iconButton(gtx, th, widget.IconStop)
	})
	x += btn + 4
	widget.Offset(gtx, x, (h-btn)/2, func() {
		b.addHit(actFwd, x, yOff+(h-btn)/2, btn, btn)
		b.iconButton(gtx, th, widget.IconFwd10)
	})
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// iconButton draws a square bezel button with an icon (or a +/- glyph
// when icon is -1/+1).
func (b *playerBar) iconButton(gtx layout.Context, th *widget.Theme, icon widget.Icon) layout.Dimensions {
	s := gtx.Dp(unit.Dp(barBtnDp))
	widget.FillRect(gtx, 0, 0, float32(s), float32(s), th.PanelEdge)
	widget.FillRect(gtx, 1, 1, float32(s)-2, float32(s)-2, th.PanelBot)
	switch icon {
	case widget.Icon(-1):
		b.drawPlusMinus(gtx, s, false, th.Title)
	case widget.Icon(1):
		b.drawPlusMinus(gtx, s, true, th.Title)
	default:
		widget.DrawIcon(gtx, icon, 2, 2, s-4, th.Title)
	}
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// textButton draws a bezel button with a text label (e.g. TAP).
func (b *playerBar) textButton(gtx layout.Context, th *widget.Theme, label string) layout.Dimensions {
	s := gtx.Dp(unit.Dp(barBtnDp))
	w := gtx.Dp(unit.Dp(34))
	widget.FillRect(gtx, 0, 0, float32(w), float32(s), th.PanelEdge)
	widget.FillRect(gtx, 1, 1, float32(w)-2, float32(s)-2, th.PanelBot)
	cell := widget.FitCell(gtx, label, w-8)
	sz := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, (w-sz.X)/2, (s-sz.Y)/2, func() { widget.DrawPixelText(gtx, label, cell) })
	return layout.Dimensions{Size: image.Pt(w, s)}
}

func (b *playerBar) drawPlusMinus(gtx layout.Context, s int, plus bool, col color.NRGBA) {
	m := float32(s) * 0.3
	w := float32(s) - 2*m
	mid := float32(s) / 2
	widget.FillRect(gtx, m, mid-1, w, 2, col)
	if plus {
		widget.FillRect(gtx, mid-1, m, 2, w, col)
	}
}

// formatTime formats a duration as mm:ss.
func formatTime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}
