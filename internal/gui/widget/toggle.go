package widget

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
)

// Toggle is an on/off slide switch in the MK-II style of the other
// widgets: a vertical track with a sliding square metal cap (top = on,
// bottom = off) and state labels in dot-matrix font to the right of the
// track at the two cap positions; the label of the active state is lit
// green, the inactive one is dark. It occupies the same footprint as a
// Knob (KnobDp wide, KnobDp + titleDp tall including the mandatory Title
// below), so it can be packed into knob rows.
//
// A Toggle is bound to a device parameter through Key, a path-like
// string resolved solely by the device layer (e.g. the tone switch
// "patch/temp/tone/1/switch", a 0/1 parameter); OnChange is called with
// the new state (true = on).
//
// Interaction: click toggles, mouse wheel up = on, wheel down = off.
type Toggle struct {
	Title string // mandatory, written below the switch
	Key   string // device parameter key this switch is bound to

	// OnLabel and OffLabel name the two switch states next to the cap
	// positions (top = on, bottom = off), e.g. "SOLO"/"POLY" for the key
	// assign mode. Empty defaults to "ON"/"OFF".
	OnLabel  string
	OffLabel string

	on bool

	// OnChange is called with the new state whenever the user changes it
	// by clicking or scrolling. It is not called for programmatic Set
	// calls.
	OnChange func(on bool)
}

// NewToggle returns an off toggle with the given title and device
// parameter key.
func NewToggle(title, key string) *Toggle {
	return &Toggle{Title: title, Key: key}
}

// On reports whether the switch is on.
func (t *Toggle) On() bool { return t.on }

// Set sets the state programmatically. It does not call OnChange.
func (t *Toggle) Set(on bool) { t.on = on }

// set applies a user-originated state change and reports it through
// OnChange when the state actually changed.
func (t *Toggle) set(on bool) {
	if on == t.on {
		return
	}
	t.on = on
	if t.OnChange != nil {
		t.OnChange(on)
	}
}

// Measure returns the switch dimensions without drawing or handling input.
func (t *Toggle) Measure(gtx layout.Context) image.Point {
	size, total := knobDimensions(gtx, 0)
	return image.Pt(size, total)
}

// Layout lays out the switch and handles its input. Events are drained
// before drawing so the whole widget renders with the final state of
// the frame.
func (t *Toggle) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	size, total := knobDimensions(gtx, 0)
	gtx.Constraints = layout.Exact(image.Pt(size, total))

	cs := clip.Rect{Max: image.Pt(size, total)}.Push(gtx.Ops)
	event.Op(gtx.Ops, t)
	cs.Pop()
	t.processEvents(gtx)

	t.draw(gtx, th, float64(size))
	return layout.Dimensions{Size: image.Pt(size, total)}
}

// processEvents handles click (toggle) and scroll (up = on, down = off).
func (t *Toggle) processEvents(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  t,
			Kinds:   pointer.Press | pointer.Scroll,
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
			if e.Buttons == pointer.ButtonPrimary {
				t.set(!t.on)
			}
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
			t.set(n > 0)
		}
	}
}

// draw renders the vertical slide switch: track, square sliding cap
// (top = on, bottom = off), state labels to the right of the track at
// the cap positions (active label lit, inactive dark) and the title
// below.
func (t *Toggle) draw(gtx layout.Context, th *Theme, size float64) {
	cx, cy := size/2, size/2
	cell := gtx.Dp(FontCellDp)
	onLabel, offLabel := t.OnLabel, t.OffLabel
	if onLabel == "" {
		onLabel = "ON"
	}
	if offLabel == "" {
		offLabel = "OFF"
	}
	lsz := PixelTextSize(offLabel, cell) // the wider of the two state labels
	if on := PixelTextSize(onLabel, cell); on.X > lsz.X {
		lsz = on
	}

	// vertical track left of the labels; the track+labels assembly is
	// centered in the cell. The track is only as tall as the two cap
	// positions plus a very little gap, so the cap barely moves between
	// on and off.
	tw := size * 0.22                 // track width
	capS := math.Min(size*0.18, tw-2) // cap side, fits the track
	gap := size * 0.05                // tiny gap between the on and off cap positions
	thh := 2*capS + gap + 4           // track height: two cap positions + gap + edges
	x0 := (size - tw - 4 - float64(lsz.X)) / 2
	y0 := cy - thh/2

	// track: dark slot with an edge
	fillRect(gtx, float32(x0), float32(y0), float32(tw), float32(thh), th.PanelEdge)
	fillRect(gtx, float32(x0)+1, float32(y0)+1, float32(tw)-2, float32(thh)-2, th.PanelBot)

	// square sliding cap: top = on, bottom = off
	capHalf := capS / 2
	capX := x0 + tw/2
	capY := y0 + thh - 2 - capHalf // off: bottom
	if t.on {
		capY = y0 + 2 + capHalf // on: top
	}
	fillRect(gtx, float32(capX-capHalf), float32(capY-capHalf), float32(capS), float32(capS), th.CapEdge)
	fillRect(gtx, float32(capX-capHalf)+1, float32(capY-capHalf)+1, float32(capS)-2, float32(capS)-2, th.CapTop)
	if capS > 6 {
		fillRect(gtx, float32(capX-capHalf)+3, float32(capY-capHalf)+3, float32(capS)-6, float32(capS)-6, th.CapBot)
	}
	// horizontal marker line across the cap, slightly darker than the
	// theme's marker white
	marker := rgb(0xD9D5CA)
	strokeLine(gtx, f32.Pt(float32(capX-capHalf+1), float32(capY)), f32.Pt(float32(capX+capHalf-1), float32(capY)), 2, marker)

	// state labels to the right of the track, each aligned with its cap
	// position: on label at the top, off label at the bottom; the active
	// one lit green, the inactive one dark
	lx := int(x0 + tw + 4)
	onY := int(y0+2+capHalf) - lsz.Y/2
	offY := int(y0+thh-2-capHalf) - lsz.Y/2
	dark := rgb(ledDim) // unlit LED segments
	drawLabel := func(label string, y int, active bool) {
		if active {
			Offset(gtx, lx, y, func() { DrawPixelText(gtx, label, cell) })
		} else {
			Offset(gtx, lx, y, func() { DrawPixelTextColor(gtx, label, cell, dark, dark) })
		}
	}
	drawLabel(onLabel, onY, t.on)
	drawLabel(offLabel, offY, !t.on)

	// mandatory title below the switch
	ts := PixelTextSize(t.Title, cell)
	Offset(gtx, int(cx)-ts.X/2, int(size)+1, func() {
		DrawPixelText(gtx, t.Title, cell)
	})
}
