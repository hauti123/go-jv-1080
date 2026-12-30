package widget

import (
	"image"
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"go-jv-1080/internal/util"
)

// FaderStyle selects the orientation of a Fader.
type FaderStyle int

const (
	// FaderVertical is a mixer-style vertical fader: minimum at the
	// bottom, maximum at the top.
	FaderVertical FaderStyle = iota
	// FaderHorizontal is a small horizontal fader: minimum at the
	// left, maximum at the right (e.g. for pan).
	FaderHorizontal
)

// Fader is a linear slider in the MK-II look of the other widgets: a
// groove with a lit portion from the minimum end up to the cap, and a
// metal cap with a marker line. The cap position maps absolutely onto
// the dragged position (like a real mixer fader). Mouse wheel steps the
// value, Ctrl+mouse wheel steps by ten. A click without drag opens an
// inline editor to type a value directly (Enter commits, Esc cancels)
// — this replaces the former click-to-jump (issue #46).
//
// A fader is bound to a device parameter through Key, a path-like string
// (e.g. "patch/temp/common/level") that is resolved solely by the device
// layer. Values passed to OnChange are the UI values.
type Fader struct {
	Style FaderStyle
	Title string // optional, drawn below (vertical) / right of (horizontal) the fader
	Key   string // device parameter key this fader is bound to

	Min, Max int // value range in UI units

	value int

	dragging  bool
	dragged   bool // drag moved beyond clickSlopPx (else it is a click)
	pointerID pointer.ID
	start     f32.Point

	// edit is the inline value editor (issue #46): a click without drag
	// opens it as an overlay at the cap position.
	edit valueEditor

	// OnChange is called with the new value whenever the user changes it
	// by dragging, scrolling or inline value entry. It is not called for
	// programmatic Set calls.
	OnChange func(v int)
}

// NewFader returns a fader with the given style, title, device parameter
// key and value range in UI units.
func NewFader(style FaderStyle, title, key string, min, max int) *Fader {
	if max < min {
		min, max = max, min
	}
	return &Fader{Style: style, Title: title, Key: key, Min: min, Max: max, value: min}
}

// Value returns the current value.
func (f *Fader) Value() int { return f.value }

// Set sets the value programmatically (clamped to the range). It does not
// call OnChange.
func (f *Fader) Set(v int) {
	f.value = util.Clamp(v, f.Min, f.Max)
}

// frac returns the position of the value as a fraction 0..1 (0 = minimum
// end, 1 = maximum end).
func (f *Fader) frac() float64 {
	span := f.Max - f.Min
	if span <= 0 {
		return 0
	}
	return float64(util.Clamp(f.value, f.Min, f.Max)-f.Min) / float64(span)
}

// valueAt maps a pointer position (widget-local, w x h the widget size)
// onto a value. For vertical faders the top is the maximum; for
// horizontal faders the right end is the maximum.
func (f *Fader) valueAt(pos f32.Point, w, h int) int {
	const m = 3 // groove margin in px
	span := f.Max - f.Min
	if span <= 0 {
		return f.Min
	}
	var frac float64
	if f.Style == FaderVertical {
		d := h - 2*m
		if d <= 0 {
			return f.Min
		}
		frac = 1 - float64(pos.Y-m)/float64(d)
	} else {
		d := w - 2*m
		if d <= 0 {
			return f.Min
		}
		frac = float64(pos.X-m) / float64(d)
	}
	frac = util.Clamp(frac, 0.0, 1.0)
	return f.Min + int(math.Round(frac*float64(span)))
}

// Layout lays out the fader at the given size in dp and handles its
// input.
func (f *Fader) Layout(gtx layout.Context, th *Theme, wDp, hDp int) layout.Dimensions {
	w := gtx.Dp(unit.Dp(wDp))
	h := gtx.Dp(unit.Dp(hDp))
	if max := gtx.Constraints.Max.X; w > max && max > 0 {
		w = max
	}
	if max := gtx.Constraints.Max.Y; h > max && max > 0 {
		h = max
	}
	gtx.Constraints = layout.Exact(image.Pt(w, h))

	f.processEvents(gtx, w, h)

	f.draw(gtx, th, w, h)

	// inline value editor overlay at the cap position (issue #46)
	if f.edit.active {
		ew, eh := f.edit.boxWidth(gtx), gtx.Dp(14)
		var x0, y0 int
		if f.Style == FaderVertical {
			const m = 3
			capY := float32(h-m) - float32(f.frac())*float32(h-2*m)
			x0 = (w - ew) / 2
			y0 = int(capY) - eh/2
			if y0 < 0 {
				y0 = 0
			}
			if y0 > h-eh {
				y0 = h - eh
			}
		} else {
			const m = 3
			capX := float32(m) + float32(f.frac())*float32(w-2*m)
			x0 = int(capX) - ew/2
			if x0 < 0 {
				x0 = 0
			}
			if x0 > w-ew {
				x0 = w - ew
			}
			y0 = (h - eh) / 2
		}
		f.edit.layout(gtx, th, image.Rect(x0, y0, x0+ew, y0+eh))
	}

	// Declare the fader's tag after drawing so it stays on top of its
	// inline value editor: clicks anywhere on the fader reach the fader
	// (cancel/drag), not the editor.
	cs := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, f)
	cs.Pop()

	// while the inline editor is open, a deferred window-wide catcher
	// above all other widgets closes the editor on outside clicks
	if f.edit.active {
		deferOutsideClickCatcher(gtx, f)
	}

	return layout.Dimensions{Size: image.Pt(w, h)}
}

// processEvents handles press/drag (absolute position), click to enter a
// value and scroll steps (Ctrl = ten steps, issue #46).
func (f *Fader) processEvents(gtx layout.Context, w, h int) {
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  f,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Scroll,
			ScrollX: scrollAll,
			ScrollY: scrollAll,
		})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			if e.Buttons != pointer.ButtonPrimary {
				continue
			}
			if f.edit.active && !inWidgetRect(e.Position, w, h) {
				// outside click via the deferred catcher: close the
				// editor and discard the entered text
				f.edit.cancel()
				continue
			}
			if f.edit.active {
				f.edit.cancel() // press on the fader ends editing
			}
			f.dragging = true
			f.dragged = false
			f.pointerID = e.PointerID
			f.start = e.Position
			gtx.Execute(pointer.GrabCmd{Tag: f, ID: e.PointerID})
			// The value no longer jumps on press: a click without drag
			// opens the inline editor on release (issue #46).
		case pointer.Drag:
			if !f.dragging || e.PointerID != f.pointerID {
				continue
			}
			dx := e.Position.X - f.start.X
			dy := e.Position.Y - f.start.Y
			if !f.dragged {
				// dead zone: small movements still count as a click
				if math.Abs(float64(dx)) < clickSlopPx && math.Abs(float64(dy)) < clickSlopPx {
					continue
				}
				f.dragged = true
			}
			f.set(f.valueAt(e.Position, w, h))
		case pointer.Release:
			if f.dragging && e.PointerID == f.pointerID && !f.dragged {
				f.openEditor(gtx) // click without drag: enter value
			}
			f.dragging = false
			f.dragged = false
		case pointer.Cancel:
			f.dragging = false
			f.dragged = false
		case pointer.Scroll:
			if f.edit.active {
				continue // the wheel does not change the value while entering
			}
			n := scrollDelta(e.Scroll.Y, e.Modifiers)
			if f.Style == FaderHorizontal {
				n = -n // wheel up moves right for horizontal faders
			}
			f.set(f.value + n)
		}
	}
	// inline value editor (issue #46): drains key events every frame
	// while active and applies committed values
	if val, committed, _ := f.edit.update(gtx); committed {
		f.set(val)
	}
}

// openEditor opens the inline value editor with the current value
// pre-filled and selected (issue #46: click to enter value).
func (f *Fader) openEditor(gtx layout.Context) {
	f.edit.begin(gtx, strconv.Itoa(f.value), "0123456789+-", parseIntValue)
}

// set clamps and applies a new value and reports it through OnChange.
func (f *Fader) set(v int) {
	nv := util.Clamp(v, f.Min, f.Max)
	if nv == f.value {
		return
	}
	f.value = nv
	if f.OnChange != nil {
		f.OnChange(nv)
	}
}

// draw renders the groove, the lit portion up to the value and the cap.
func (f *Fader) draw(gtx layout.Context, th *Theme, w, h int) {
	const m = 3 // groove margin in px
	if f.Style == FaderVertical {
		cx := float32(w) / 2
		gw := float32(w) / 6 // groove width scales with the fader
		if gw < 4 {
			gw = 4
		}
		top, bot := float32(m), float32(h-m)
		// groove
		fillRect(gtx, cx-gw/2, top, gw, bot-top, th.ArcBase)
		// lit portion from the bottom (minimum) up to the cap
		cy := bot - float32(f.frac())*(bot-top)
		if cy < bot {
			fillRect(gtx, cx-gw/2, cy, gw, bot-cy, th.Lit)
		}
		// cap: metal with a marker line, about a third of the fader width
		cw := float32(w) / 3
		if cw < 7 {
			cw = 7
		}
		ch := float32(h) / 10
		if ch < 7 {
			ch = 7
		}
		mw := float32(1)
		if ch >= 10 {
			mw = 2
		}
		x0, y0 := cx-cw/2, cy-ch/2
		fillRect(gtx, x0-1, y0-1, cw+2, ch+2, th.PanelEdge)
		fillRect(gtx, x0, y0, cw, ch, th.CapTop)
		fillRect(gtx, x0, cy-mw/2, cw, mw, th.Marker)
	} else {
		cy := float32(h) / 2
		gh := float32(h) / 6 // groove height scales with the fader
		if gh < 4 {
			gh = 4
		}
		left, right := float32(m), float32(w-m)
		// groove
		fillRect(gtx, left, cy-gh/2, right-left, gh, th.ArcBase)
		// lit portion from the left (minimum) up to the cap
		cx := left + float32(f.frac())*(right-left)
		if cx > left {
			fillRect(gtx, left, cy-gh/2, cx-left, gh, th.Lit)
		}
		// cap: metal with a marker line, sized relative to the fader
		cw := float32(w) / 10
		if cw < 7 {
			cw = 7
		}
		ch := float32(h) - 4
		mw := float32(1)
		if cw >= 10 {
			mw = 2
		}
		x0, y0 := cx-cw/2, cy-ch/2
		fillRect(gtx, x0-1, y0-1, cw+2, ch+2, th.PanelEdge)
		fillRect(gtx, x0, y0, cw, ch, th.CapTop)
		fillRect(gtx, cx-mw/2, y0, mw, ch, th.Marker)
	}
	// optional title below (vertical) / right of (horizontal) the fader
	if f.Title != "" {
		cell := gtx.Dp(FontCellDp)
		sz := PixelTextSize(f.Title, cell)
		if f.Style == FaderVertical {
			Offset(gtx, (w-sz.X)/2, h+1, func() { DrawPixelText(gtx, f.Title, cell) })
		} else {
			Offset(gtx, w+2, (h-sz.Y)/2, func() { DrawPixelText(gtx, f.Title, cell) })
		}
	}
}
