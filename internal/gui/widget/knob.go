package widget

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"go-jv-1080/internal/util"
)

// KnobStyle selects how the value of a Knob maps onto the scale.
type KnobStyle int

const (
	// KnobMinMax has the minimum at the left end (7 o'clock, -135 deg)
	// and the maximum at the right end (5 o'clock, +135 deg).
	KnobMinMax KnobStyle = iota
	// KnobBipolar has 0 at 12 o'clock (0 deg), positive values to the
	// right and negative values to the left.
	KnobBipolar
	// KnobPan has C at 12 o'clock, Lxx to the left and Rxx to the right
	// (raw value range 0..127, 64 = C).
	KnobPan
)

// Knob is a compact hardware-style rotary gadget in the MK-II Tone Stack
// look of cmd/gui-proto: an LED arc plus radial ticks around a metal cap,
// the value as a dot-matrix LED readout in the center of the cap, an
// optional unit in the free space between the scale ends and a mandatory
// title below the scale. The scale spans from 7 o'clock to 5 o'clock and
// lights up as the value moves; the moving scale plus the LED readout
// carry the value, so no separate pointer is needed.
//
// A knob is bound to a device parameter through Key, a path-like string
// (e.g. "patch/temp/common/level") that is resolved solely by the device
// layer. Values passed to OnChange are the UI values as displayed.
//
// Interaction (same as gui-proto): drag up/down or left/right to dial,
// mouse wheel for steps, Shift = fine, double-click resets to zero (the
// center for pan/bipolar knobs). A click without drag opens an inline
// editor in place of the LED readout to type a value directly (Enter
// commits, Esc cancels), and Ctrl+mouse wheel steps by ten (issue #46).
type Knob struct {
	Style KnobStyle
	Title string // mandatory, written below the scale
	Unit  string // optional, written at a smaller font size in the space directly below the knob, centered between the left and right scale-end ticks
	Key   string // device parameter key this knob is bound to, e.g. "patch/temp/common/level"

	Min, Max int // value range in UI units (for KnobPan: -64..+63, 0 = C, -64 = L64; for KnobBipolar: signed)

	// Format optionally renders the value readout (e.g. "+3" dB for a
	// gain wire value, "0.5" for a Q wire value); nil = plain number.
	Format func(v int) string

	value int

	dragging  bool
	dragged   bool // drag moved beyond clickSlopPx (else it is a click)
	pointerID pointer.ID
	start     f32.Point
	startVal  int
	lastPress time.Duration

	// edit is the inline value editor (issue #46): a click without drag
	// opens it in place of the LED readout.
	edit valueEditor

	// OnChange is called with the new value whenever the user changes it
	// by dragging, scrolling, double-click reset or inline value entry.
	// It is not called for programmatic Set calls.
	OnChange func(v int)
}

// NewKnob returns a knob with the given style, title, device parameter key
// and value range in UI units. For KnobPan the range is -64..+63 (0 = C,
// -64 = L64, matching the JV-1080 L64..R63 scale); for KnobBipolar a
// signed range like -3..+3.
func NewKnob(style KnobStyle, title, key string, min, max int) *Knob {
	if max < min {
		min, max = max, min
	}
	return &Knob{Style: style, Title: title, Key: key, Min: min, Max: max, value: min, lastPress: -time.Hour}
}

// Value returns the current value.
func (k *Knob) Value() int { return k.value }

// Display returns the value as rendered in the LED readout (Format applied,
// or the plain value).
func (k *Knob) Display() string { return k.formatValue() }

// Set sets the value programmatically (clamped to the range). It does not
// call OnChange; callers that apply the value to a device should do so
// themselves.
func (k *Knob) Set(v int) {
	k.value = util.Clamp(v, k.Min, k.Max)
}

// SetRange changes the value range, clamping the current value.
func (k *Knob) SetRange(min, max int) {
	if max < min {
		min, max = max, min
	}
	k.Min, k.Max = min, max
	k.Set(k.value)
}

// angle returns the scale angle of the current value in degrees
// (0 = 12 o'clock, clockwise positive, -135..+135). For bipolar and pan
// knobs the center value maps to 0 deg (12 o'clock), negative values to
// the left (negative angles) and positive values to the right.
func (k *Knob) angle() float64 {
	if k.Style == KnobBipolar || k.Style == KnobPan {
		v := util.Clamp(k.value, k.Min, k.Max) // UI value, centered on 0
		if v >= 0 {
			span := k.Max
			if span <= 0 {
				return 0
			}
			return MaxAngle * float64(v) / float64(span)
		}
		span := -k.Min
		if span <= 0 {
			return 0
		}
		return MinAngle * float64(-v) / float64(span)
	}
	return angleOf(k.Min, k.Max, k.value)
}

// angleOf maps a value in [min,max] linearly onto [MinAngle,MaxAngle].
func angleOf(min, max, v int) float64 {
	span := max - min
	if span <= 0 {
		return MinAngle
	}
	return MinAngle + (MaxAngle-MinAngle)*float64(util.Clamp(v, min, max)-min)/float64(span)
}

// formatValue renders the value according to the knob style. The knob
// value is stored in UI units: signed for bipolar, -63..+63 for pan
// (0 = C), plain for min-max.
func (k *Knob) formatValue() string {
	if k.Format != nil {
		return k.Format(k.value)
	}
	switch k.Style {
	case KnobBipolar:
		if k.value >= 0 {
			return "+" + strconv.Itoa(k.value)
		}
		return strconv.Itoa(k.value)
	case KnobPan:
		// The JV-1080 pan scale is L64..L1, C, R1..R63 (wire 0..127,
		// 64 = C). The knob value is the signed UI unit: 0 = C,
		// -1 = L1 .. -64 = L64, +1 = R1 .. +63 = R63.
		switch {
		case k.value == 0:
			return "C"
		case k.value < 0:
			return "L" + strconv.Itoa(-k.value)
		default:
			return "R" + strconv.Itoa(k.value)
		}
	default:
		return strconv.Itoa(k.value)
	}
}

// knobDp is the nominal knob diameter in dp; kept compact so that many
// knobs can be stacked next to each other. 72 dp = 25% smaller than the
// original 96 dp; the LED font size (FontCellDp) is independent of this.
const knobDp = 72

// KnobDp is the nominal width and height of a Knob (and SwitchKnob) in
// dp, including no title; the title adds another titleDp.
const KnobDp = knobDp

// titleDp is the height of the title row below the scale in dp.
const titleDp = 10

// unitCellDp caps the cell size of the unit label below the knob: smaller
// than the readout's FontCellDp so the unit fits nicely into the gap
// between the scale-end ticks.
const unitCellDp = 1.0

// MeasureSize returns the knob dimensions without drawing or handling input.
// A sizeDp of zero selects the default KnobDp.
func (k *Knob) MeasureSize(gtx layout.Context, sizeDp int) image.Point {
	size, total := knobDimensions(gtx, sizeDp)
	return image.Pt(size, total)
}

func knobDimensions(gtx layout.Context, sizeDp int) (size, total int) {
	size = gtx.Dp(knobDp)
	if sizeDp > 0 {
		size = gtx.Dp(unit.Dp(sizeDp))
	}
	if max := gtx.Constraints.Max.X; size > max && max > 0 {
		size = max
	}
	return size, size + gtx.Dp(titleDp)
}

// Layout lays out the knob and handles its input.
func (k *Knob) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	return k.LayoutSize(gtx, th, 0)
}

// LayoutSize lays out the knob at the given size in dp (0 = the default
// KnobDp) and handles its input; used to fit several knobs into one row.
func (k *Knob) LayoutSize(gtx layout.Context, th *Theme, sizeDp int) layout.Dimensions {
	size, total := knobDimensions(gtx, sizeDp)
	gtx.Constraints = layout.Exact(image.Pt(size, total))

	k.processEvents(gtx, size, total)
	k.draw(gtx, th, float64(size))

	// Declare the knob's tag after drawing so it stays on top of its
	// inline value editor: clicks anywhere on the knob reach the knob
	// (cancel/drag/double-click), not the editor.
	cs := clip.Rect{Max: image.Pt(size, total)}.Push(gtx.Ops)
	event.Op(gtx.Ops, k)
	cs.Pop()

	// while the inline editor is open, a deferred window-wide catcher
	// above all other widgets closes the editor on outside clicks
	if k.edit.active {
		deferOutsideClickCatcher(gtx, k)
	}

	return layout.Dimensions{Size: image.Pt(size, total)}
}

const dblClick = 400 * time.Millisecond

// scrollAll is a wide scroll range so any wheel amount is delivered.
var scrollAll = pointer.ScrollRange{Min: -(1 << 20), Max: 1 << 20}

// processEvents handles drag / scroll / click / double-click like
// gui-proto, plus the inline value editor of issue #46. w and h are the
// widget rect used to tell inside presses from outside ones caught by
// the deferred outside-click catcher.
func (k *Knob) processEvents(gtx layout.Context, w, h int) {
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  k,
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
			if k.edit.active && !inWidgetRect(e.Position, w, h) {
				// outside click via the deferred catcher: close the
				// editor and discard the entered text
				k.edit.cancel()
				continue
			}
			if k.edit.active {
				// Press while the inline editor is open: a second press
				// within the double-click window resets the value (and
				// closes the editor); any other press cancels editing
				// and starts a normal drag.
				if e.Time-k.lastPress < dblClick {
					k.edit.cancel()
					k.set(0)
					k.lastPress = e.Time
					continue
				}
				k.edit.cancel()
			}
			if e.Time-k.lastPress < dblClick {
				k.set(0) // double-click resets to zero (center for pan/bipolar)
			} else {
				k.dragging = true
				k.dragged = false
				k.pointerID = e.PointerID
				k.start = e.Position
				k.startVal = k.value
				gtx.Execute(pointer.GrabCmd{Tag: k, ID: e.PointerID})
			}
			k.lastPress = e.Time
		case pointer.Drag:
			if !k.dragging || e.PointerID != k.pointerID {
				continue
			}
			dx := e.Position.X - k.start.X
			dy := e.Position.Y - k.start.Y
			if !k.dragged {
				// dead zone: small movements still count as a click
				if math.Abs(float64(dx)) < clickSlopPx && math.Abs(float64(dy)) < clickSlopPx {
					continue
				}
				k.dragged = true
			}
			span := k.Max - k.Min
			if span <= 0 {
				continue
			}
			sens := float64(span) / 220 // value units per dragged pixel
			if e.Modifiers&key.ModShift != 0 {
				sens /= 4 // fine
			}
			k.set(k.startVal + int(math.Round(float64(dx-dy)*sens))) // up OR right increases
		case pointer.Release:
			if k.dragging && e.PointerID == k.pointerID && !k.dragged {
				k.openEditor(gtx) // click without drag: enter value
			}
			k.dragging = false
			k.dragged = false
		case pointer.Cancel:
			k.dragging = false
			k.dragged = false
		case pointer.Scroll:
			if k.edit.active {
				continue // the wheel does not change the value while entering
			}
			k.set(k.value + scrollDelta(e.Scroll.Y, e.Modifiers))
		}
	}
	// inline value editor (issue #46): drains key events every frame
	// while active and applies committed values
	if val, committed, _ := k.edit.update(gtx); committed {
		k.set(val)
	}
}

// openEditor opens the inline value editor (issue #46: click to enter
// value). The editor works in numeric UI units: it is pre-filled with
// the displayed value when that round-trips through the parser (plain
// numbers, pan L/C/R forms); knobs with a custom Format that renders
// something non-numeric (value names, dB) fall back to the raw value.
func (k *Knob) openEditor(gtx layout.Context) {
	filter, parse := "0123456789+-", parseIntValue
	if k.Style == KnobPan {
		filter, parse = "0123456789+-LRClrc", parsePanValue
	}
	text := k.formatValue()
	if v, ok := parse(strings.TrimSpace(text)); !ok || v != k.value {
		text = strconv.Itoa(k.value)
	}
	k.edit.begin(gtx, text, filter, parse)
}

// set clamps and applies a new value and reports it through OnChange.
func (k *Knob) set(v int) {
	nv := util.Clamp(v, k.Min, k.Max)
	if nv == k.value {
		return
	}
	k.value = nv
	if k.OnChange != nil {
		k.OnChange(nv)
	}
}

// draw renders the knob in the MK-II Tone Stack style of cmd/gui-proto with
// a green LED arc, radial ticks, metal cap and LED readout in the center.
// For bipolar/pan knobs the lit portion grows from 12 o'clock towards the
// value (left for negative, right for positive); at the center position
// only the 12 o'clock tick is lit.
func (k *Knob) draw(gtx layout.Context, th *Theme, size float64) {
	cx, cy := size/2, size/2

	// lit range of the scale: [litFrom, litTo]
	litFrom, litTo := litRange(k)

	// LED arc: unlit base over the whole scale, lit portion (gui-proto
	// drawAmp, green)
	strokeArc(gtx, cx, cy, size*0.329, MinAngle, MaxAngle, 5, th.ArcBase)
	if litTo > litFrom {
		strokeArc(gtx, cx, cy, size*0.329, litFrom, litTo, 5, th.Lit)
	} else if k.Style == KnobBipolar || k.Style == KnobPan {
		// center position of a bipolar/pan knob: light only the 12
		// o'clock tick itself
		strokeArc(gtx, cx, cy, size*0.329, -0.5, 0.5, 5, th.Lit)
	}
	// radial ticks around the arc; ticks between litFrom and litTo are lit,
	// plus the 12 o'clock tick at the center position of bipolar/pan knobs
	tickFrom, tickTo := litFrom, litTo
	if tickTo <= tickFrom && (k.Style == KnobBipolar || k.Style == KnobPan) {
		tickFrom, tickTo = -0.5, 0.5
	}
	drawTicksRange(gtx, cx, cy, size*0.371, size*0.421, 40, 4, th.TickBase, th.Lit, MinAngle, MaxAngle, tickFrom, tickTo)

	// metal cap
	fillCircleGradient(gtx, cx, cy, size*0.271, th.CapTop, th.CapBot)
	strokeCircle(gtx, cx, cy, size*0.271, 1, th.CapEdge)
	fillCircleGradient(gtx, cx, cy, size*0.207, rgb(0x5D5C60), rgb(0x0C0B0E))
	strokeCircle(gtx, cx, cy, size*0.207, 1.5, rgb(0x000000))

	// value as dot-matrix LED readout in the center of the cap; while
	// entering a value (issue #46) the inline editor replaces it
	if k.edit.active {
		ew, eh := k.edit.boxWidth(gtx), gtx.Dp(14)
		x0, y0 := int(cx)-ew/2, int(cy)-eh/2
		k.edit.layout(gtx, th, image.Rect(x0, y0, x0+ew, y0+eh))
	} else {
		val := k.formatValue()
		cell := gtx.Dp(FontCellDp)
		// issue #45: shrink the readout cell when the text is wider than
		// the 5-character reference width (e.g. the HF DAMP option
		// "BYPASS"); shorter texts render unchanged
		if maxW := PixelTextSize("00000", cell).X; PixelTextSize(val, cell).X > maxW {
			cell = fitCell(gtx, val, maxW)
		}
		vsz := PixelTextSize(val, cell)
		Offset(gtx, int(cx)-vsz.X/2, int(cy)-vsz.Y/2, func() {
			DrawPixelText(gtx, val, cell)
		})
	}

	// optional unit in the free space directly below the knob (bottom gap),
	// horizontally centered between the left and right scale-end ticks
	// (at +/-135 deg, i.e. x = cx +/- 0.298*size), at a smaller font size
	if k.Unit != "" {
		ucell := fitCell(gtx, k.Unit, int(size*0.55))
		if max := gtx.Dp(unit.Dp(unitCellDp)); ucell > max {
			ucell = max
		}
		us := PixelTextSize(k.Unit, ucell)
		Offset(gtx, int(cx)-us.X/2, int(cy+size*0.30), func() {
			DrawPixelText(gtx, k.Unit, ucell)
		})
	}

	// mandatory title below the scale, shrunk to fit the knob width
	tcell := fitCell(gtx, k.Title, int(size)-2)
	ts := PixelTextSize(k.Title, tcell)
	Offset(gtx, int(cx)-ts.X/2, int(size)+1, func() {
		DrawPixelText(gtx, k.Title, tcell)
	})
}

// litRange returns the lit angle range of the scale. Min-max knobs light
// from the left end (7 o'clock) up to the value; bipolar and pan knobs
// light from 12 o'clock towards the value (left for negative values,
// right for positive ones); at the center position the range is empty.
func litRange(k *Knob) (from, to float64) {
	angle := k.angle()
	if k.Style == KnobBipolar || k.Style == KnobPan {
		if angle >= 0 {
			return 0, angle
		}
		return angle, 0
	}
	return MinAngle, angle
}

func strokeCircle(gtx layout.Context, cx, cy, r float64, width float32, col color.NRGBA) {
	strokeArc(gtx, cx, cy, r, 0, 360, width, col)
}
