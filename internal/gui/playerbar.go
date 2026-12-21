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

// playerBar is the MIDI player header: a stack of three right-aligned
// rows above the existing GUI parts —
//
//	row 1: display field (file / auto mode), open-file, auto-config,
//	       tempo -/value/+, tap
//	row 2: progress line with draggable position marker, timestamp right
//	       of it
//	row 3: back 10s, play/pause, stop, fwd 10s
//
// plus two modal dialogs (file selection, auto-play config) drawn as
// overlays on top of everything.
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
	fileList    layout.List

	// auto config dialog widgets
	ddRoot    *widget.Dropdown
	ddMode    *widget.Dropdown
	ddPattern *widget.Dropdown
	ddDir     *widget.Dropdown
	ddLow     *widget.Dropdown
	ddHigh    *widget.Dropdown

	// event tags
	tagOpenFile  barTag
	tagAutoCfg   barTag
	tagPlay      barTag
	tagStop      barTag
	tagBack      barTag
	tagFwd       barTag
	tagTempoDown barTag
	tagTempoUp   barTag
	tagTap       barTag
	tagBar       barTag // progress bar area (click/drag to seek)
	tagScrim     barTag // modal scrim
	tagDlgClose  barTag // modal close button
	tagDlgApply  barTag // auto config apply button

	// bar geometry of the last frame (for seek event positions)
	barX, barY, barW int
}

// barTag is an event tag of the player bar.
type barTag struct{}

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
)

// newPlayerBar returns the player header bound to p.
func newPlayerBar(p *player.Player, th *widget.Theme) *playerBar {
	b := &playerBar{player: p, th: th, source: "no file selected"}
	b.fileList = layout.List{Axis: layout.Vertical}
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

// Layout draws the three header rows (full width, content right
// aligned) and handles the control events.
func (b *playerBar) Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	b.handleButtons(gtx)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return b.layoutRow1(gtx, th)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return b.layoutRow2(gtx, th)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return b.layoutRow3(gtx, th)
		}),
	)
}

// rowRight lays out children right-aligned inside a full-width row of
// the given height.
func (b *playerBar) rowRight(gtx layout.Context, hDp int, children ...layout.FlexChild) layout.Dimensions {
	h := gtx.Dp(unit.Dp(hDp))
	all := make([]layout.FlexChild, 0, len(children)+1)
	all = append(all, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(0, h)}
	}))
	all = append(all, children...)
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, all...)
}

// layoutRow1: display field, open-file, auto-config, tempo -/value/+,
// tap — right aligned.
func (b *playerBar) layoutRow1(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	cell := gtx.Dp(widget.FontCellDp)
	dispW := gtx.Dp(unit.Dp(300))
	return b.rowRight(gtx, barRow1Dp,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			// display field
			h := gtx.Dp(unit.Dp(barBtnDp))
			s := b.source
			cellF := widget.FitCell(gtx, s, dispW-12)
			if cellF > cell {
				cellF = cell
			}
			widget.FillRect(gtx, 0, 0, float32(dispW), float32(h), th.PanelBot)
			widget.StrokeRect(gtx, 0, 0, float32(dispW), float32(h), gtx.Dp(unit.Dp(4)), th.PanelEdge)
			sz := widget.PixelTextSize(s, cellF)
			widget.Offset(gtx, 6, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cellF) })
			return layout.Dimensions{Size: image.Pt(dispW, h)}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagOpenFile, widget.IconFolder)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagAutoCfg, widget.IconGear)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagTempoDown, -1)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			// tempo display: effective BPM
			bpm := b.player.BPM()
			s := fmt.Sprintf("%d BPM", int(bpm+0.5))
			w := gtx.Dp(unit.Dp(64))
			h := gtx.Dp(unit.Dp(barBtnDp))
			cell := gtx.Dp(widget.FontCellDp)
			widget.FillRect(gtx, 0, 0, float32(w), float32(h), th.PanelBot)
			widget.StrokeRect(gtx, 0, 0, float32(w), float32(h), gtx.Dp(unit.Dp(4)), th.PanelEdge)
			sz := widget.PixelTextSize(s, cell)
			widget.Offset(gtx, (w-sz.X)/2, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cell) })
			return layout.Dimensions{Size: image.Pt(w, h)}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagTempoUp, +1)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.textButton(gtx, th, &b.tagTap, "TAP")
			})
		}),
	)
}

// layoutRow2: progress line with draggable marker (full remaining width)
// and the timestamp right of it.
func (b *playerBar) layoutRow2(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	h := gtx.Dp(unit.Dp(barRow2Dp))
	tsW := gtx.Dp(unit.Dp(110))
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			w := gtx.Constraints.Max.X
			b.barX, b.barY, b.barW = 0, h/2, w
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
			// hit area over the whole line (click/drag seeks)
			cs := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
			event.Op(gtx.Ops, &b.tagBar)
			cs.Pop()
			// seek events
			for {
				ev, ok := gtx.Event(pointer.Filter{Target: &b.tagBar, Kinds: pointer.Press | pointer.Drag})
				if !ok {
					break
				}
				if e, ok := ev.(pointer.Event); ok {
					f := float64(e.Position.X) / float64(w)
					if f < 0 {
						f = 0
					}
					if f > 1 {
						f = 1
					}
					b.player.SeekTo(time.Duration(f * float64(total)))
				}
			}
			// the line
			y := float32(h / 2)
			widget.FillRect(gtx, 0, y-1, float32(w), 2, th.ArcBase)
			// played part
			mx := float32(frac * float64(w))
			widget.FillRect(gtx, 0, y-1, mx, 2, th.Lit)
			// position marker: circle on top of the line
			r := float32(gtx.Dp(unit.Dp(4)))
			paint.FillShape(gtx.Ops, th.Lit, clip.Ellipse{
				Min: image.Pt(int(mx-r), int(y-r)), Max: image.Pt(int(mx+r), int(y+r)),
			}.Op(gtx.Ops))
			paint.FillShape(gtx.Ops, th.Marker, clip.Ellipse{
				Min: image.Pt(int(mx-r/2), int(y-r/2)), Max: image.Pt(int(mx+r/2), int(y+r/2)),
			}.Op(gtx.Ops))
			return layout.Dimensions{Size: image.Pt(w, h)}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				pos, total := b.player.Position()
				s := fmt.Sprintf("%s / %s", formatTime(pos), formatTime(total))
				cell := gtx.Dp(widget.FontCellDp)
				sz := widget.PixelTextSize(s, cell)
				widget.Offset(gtx, 0, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cell) })
				return layout.Dimensions{Size: image.Pt(tsW, h)}
			})
		}),
	)
}

// layoutRow3: back 10s, play/pause, stop, fwd 10s — right aligned.
func (b *playerBar) layoutRow3(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	playIcon := widget.IconPlay
	if b.player.State() == player.Playing {
		playIcon = widget.IconPause
	}
	return b.rowRight(gtx, barRow3Dp,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return b.iconButton(gtx, th, &b.tagBack, widget.IconBack10)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagPlay, playIcon)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagStop, widget.IconStop)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return b.iconButton(gtx, th, &b.tagFwd, widget.IconFwd10)
			})
		}),
	)
}

// iconButton draws a square bezel button with an icon (or a +/- glyph
// when icon is -1/+1) and registers its hit area.
func (b *playerBar) iconButton(gtx layout.Context, th *widget.Theme, tag *barTag, icon widget.Icon) layout.Dimensions {
	s := gtx.Dp(unit.Dp(barBtnDp))
	cs := clip.Rect{Max: image.Pt(s, s)}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	cs.Pop()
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

// textButton draws a square bezel button with a text label (e.g. TAP).
func (b *playerBar) textButton(gtx layout.Context, th *widget.Theme, tag *barTag, label string) layout.Dimensions {
	s := gtx.Dp(unit.Dp(barBtnDp))
	w := gtx.Dp(unit.Dp(34))
	cs := clip.Rect{Max: image.Pt(w, s)}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	cs.Pop()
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

// handleButtons dispatches the control button presses.
func (b *playerBar) handleButtons(gtx layout.Context) {
	pressed := func(tag *barTag) bool {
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
	if pressed(&b.tagPlay) {
		if b.player.State() == player.Playing {
			b.player.Pause()
		} else {
			b.player.Play()
		}
	}
	if pressed(&b.tagStop) {
		b.player.Stop()
	}
	if pressed(&b.tagBack) {
		b.player.Seek(-10 * time.Second)
	}
	if pressed(&b.tagFwd) {
		b.player.Seek(10 * time.Second)
	}
	if pressed(&b.tagTempoDown) {
		b.player.SetTempoFactor(b.player.TempoFactor() - 0.1)
	}
	if pressed(&b.tagTempoUp) {
		b.player.SetTempoFactor(b.player.TempoFactor() + 0.1)
	}
	if pressed(&b.tagTap) {
		b.player.Tap()
	}
	if pressed(&b.tagOpenFile) {
		b.showFileDlg = true
		b.refreshDir()
	}
	if pressed(&b.tagAutoCfg) {
		b.showAutoDlg = true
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
