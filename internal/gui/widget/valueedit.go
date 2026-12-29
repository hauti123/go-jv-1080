package widget

import (
	"image"
	"math"
	"strconv"
	"strings"

	"gioui.org/font/gofont"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// clickSlopPx is the pointer movement (in px, per axis) below which a
// press+release still counts as a click instead of a drag (issue #46:
// click to enter value).
const clickSlopPx = 4

// valueEditor is an inline numeric input for fast value entry (issue
// #46): while active, it replaces a widget's value readout with an
// editable field. Enter commits the typed value, Esc or keyboard-focus
// loss cancels.
//
// The owner widget drives the lifecycle: begin opens the editor with the
// current value pre-filled and fully selected (typing replaces it),
// update must be called every frame while active and reports
// commit/cancel, and layout draws the editor in place of the normal
// readout. The owner declares its own pointer handler after (on top of)
// the editor so clicks on the widget still reach the owner, not the
// editor.
type valueEditor struct {
	editor widget.Editor
	mth    *material.Theme
	parse  func(string) (int, bool)
	active bool
	// skipFocusCheck suppresses the focus-loss check in the opening
	// frame: the FocusCmd takes effect at frame end at the earliest.
	skipFocusCheck bool
}

// init lazily prepares the editor; the zero value is ready to use.
func (v *valueEditor) init() {
	if v.mth != nil {
		return
	}
	v.mth = material.NewTheme()
	v.mth.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	v.editor.SingleLine = true
	v.editor.Submit = true
	v.editor.InputHint = key.HintNumeric
}

// begin opens the editor with text pre-filled and fully selected and
// requests keyboard focus. filter restricts the allowed input characters
// (empty allows all); parse converts the entered text to a value on
// commit.
func (v *valueEditor) begin(gtx layout.Context, text, filter string, parse func(string) (int, bool)) {
	v.init()
	v.editor.Filter = filter
	v.parse = parse
	v.editor.SetText(text)
	v.editor.SetCaret(0, v.editor.Len()) // select all: typing replaces
	v.active = true
	v.skipFocusCheck = true
	gtx.Execute(key.FocusCmd{Tag: &v.editor})
}

// cancel closes the editor without applying anything.
func (v *valueEditor) cancel() {
	v.active = false
}

// update drains the editor's events and reports the outcome:
//
//	commit, committed - Enter was pressed and parse accepted the text
//	canceled          - Esc was pressed, the input was invalid, or the
//	                    editor lost keyboard focus
//
// The editor closes itself in all three cases; the owner applies a
// committed value through its own set (which clamps and reports
// OnChange). update must be called every frame while active so the
// editor's event filters stay registered.
func (v *valueEditor) update(gtx layout.Context) (commit int, committed bool, canceled bool) {
	if !v.active {
		return 0, false, false
	}
	for {
		ev, ok := v.editor.Update(gtx)
		if !ok {
			break
		}
		if sub, ok := ev.(widget.SubmitEvent); ok {
			v.active = false
			if val, ok := v.parse(strings.TrimSpace(sub.Text)); ok {
				return val, true, false
			}
			return 0, false, true // invalid input: close without change
		}
	}
	// Esc: the gioui editor does not claim Escape, so a filter on the
	// same focus tag receives it.
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &v.editor, Name: key.NameEscape})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			v.active = false
			return 0, false, true
		}
	}
	// Keyboard focus lost to another widget: cancel. Skipped in the
	// opening frame because the FocusCmd only takes effect at frame end.
	if v.skipFocusCheck {
		v.skipFocusCheck = false
	} else if !gtx.Focused(&v.editor) {
		v.active = false
		return 0, false, true
	}
	return 0, false, false
}

// layout draws the editor inside rect (widget-local px), styled like the
// other inputs: a dark screen in a thin bezel with lit text.
func (v *valueEditor) layout(gtx layout.Context, th *Theme, rect image.Rectangle) {
	v.init()
	w, h := float32(rect.Dx()), float32(rect.Dy())
	x, y := float32(rect.Min.X), float32(rect.Min.Y)
	fillRect(gtx, x, y, w, h, th.PanelEdge)
	fillRect(gtx, x+1, y+1, w-2, h-2, rgb(0x050705))
	es := material.Editor(v.mth, &v.editor, "")
	es.TextSize = unit.Sp(11)
	es.Color = rgb(ledLit)
	sel := rgb(ledLit)
	sel.A = 60
	es.SelectionColor = sel
	child := gtx
	child.Constraints = layout.Exact(image.Pt(rect.Dx()-4, rect.Dy()-4))
	Offset(gtx, rect.Min.X+2, rect.Min.Y+2, func() { es.Layout(child) })
}

// scrollDelta converts a wheel delta to value steps: one notch (~120) is
// one step, Ctrl multiplies by ten (issue #46: Ctrl+Scroll Wheel +10).
// Scroll.Y is negative when scrolling up.
func scrollDelta(scrollY float32, mods key.Modifiers) int {
	n := int(math.Round(float64(-scrollY) / 120))
	if n == 0 {
		if scrollY < 0 {
			n = 1
		} else if scrollY > 0 {
			n = -1
		}
	}
	if mods&key.ModCtrl != 0 {
		n *= 10
	}
	return n
}

// parseIntValue parses plain integer UI units ("64", "+3", "-12").
func parseIntValue(s string) (int, bool) {
	v, err := strconv.Atoi(s)
	return v, err == nil
}

// parsePanValue parses a pan value in display form ("C", "L64", "R63",
// case-insensitive) or as plain signed UI units ("-64".."63").
func parsePanValue(s string) (int, bool) {
	u := strings.ToUpper(s)
	switch {
	case u == "C":
		return 0, true
	case strings.HasPrefix(u, "L"):
		v, err := strconv.Atoi(u[1:])
		return -v, err == nil
	case strings.HasPrefix(u, "R"):
		v, err := strconv.Atoi(u[1:])
		return v, err == nil
	default:
		return parseIntValue(s)
	}
}
