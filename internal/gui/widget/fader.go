package widget

import (
	"image"
	"math"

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
// metal cap with a marker line. Unlike the Knob, the cap position maps
// absolutely onto the dragged position (like a real mixer fader), so a
// single click jumps the value to that position. Mouse wheel steps the
// value.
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
	pointerID pointer.ID

	// OnChange is called with the new value whenever the user changes it
	// by dragging or scrolling. It is not called for programmatic Set
	// calls.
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

	// declare the fader's tag at its clip area, then drain its events
	cs := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, f)
	cs.Pop()
	f.processEvents(gtx, w, h)

	f.draw(gtx, th, w, h)
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// processEvents handles press/drag (absolute position) and scroll steps.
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
			f.dragging = true
			f.pointerID = e.PointerID
			gtx.Execute(pointer.GrabCmd{Tag: f, ID: e.PointerID})
			f.set(f.valueAt(e.Position, w, h))
		case pointer.Drag:
			if !f.dragging || e.PointerID != f.pointerID {
				continue
			}
			f.set(f.valueAt(e.Position, w, h))
		case pointer.Release, pointer.Cancel:
			f.dragging = false
		case pointer.Scroll:
			// one wheel notch is ~120; Scroll.Y is negative scrolling up
			n := int(math.Round(float64(-e.Scroll.Y) / 120))
			if n == 0 {
				if e.Scroll.Y < 0 {
					n = 1
				} else if e.Scroll.Y > 0 {
					n = -1
				}
			}
			if f.Style == FaderHorizontal {
				n = -n // wheel up moves right for horizontal faders
			}
			f.set(f.value + n)
		}
	}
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
		// cap: metal with a marker line, sized relative to the fader
		cw := float32(w) - 4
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
