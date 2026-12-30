package widget

import (
	"image"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// TextField is a single-line text input styled like the other widgets
// (dark screen in a metal bezel, mandatory title below), used e.g. for
// the 12-character patch name. It wraps a gioui.org/widget.Editor and
// limits the input to the JV-1080 name character set (ASCII 32-127).
//
// Like the other widgets, a TextField is bound to a device parameter
// through Key, a path-like string resolved solely by the device layer;
// OnChange is called with the full text on every change.
type TextField struct {
	Title  string // mandatory, written below the field
	Key    string // device parameter key this field is bound to
	MaxLen int    // maximum text length (0 = unlimited)

	editor widget.Editor
	mth    *material.Theme
	last   string

	// OnChange is called with the new text whenever the user edits it. It
	// is not called for programmatic Set calls.
	OnChange func(text string)
}

// nameCharset is the character set allowed in a JV-1080 name (ASCII
// 32-127, per doc/patch-edit-mode.md).
const nameCharset = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f"

// fieldDp are the nominal dimensions of the input box.
const (
	fieldWidthDp  = 260
	fieldHeightDp = 22
)

// NewTextField returns a text field with the given title, device
// parameter key and maximum text length (e.g. 12 for a patch name).
func NewTextField(title, key string, maxLen int) *TextField {
	mth := material.NewTheme()
	mth.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	t := &TextField{Title: title, Key: key, MaxLen: maxLen, mth: mth}
	t.editor = widget.Editor{
		SingleLine: true,
		Submit:     true,
		Filter:     nameCharset,
		// MaxLen is enforced by the editor itself: over-long input is
		// rejected at the insert point and the caret stays put, instead
		// of truncating afterwards (which reset the caret to 0 and let
		// new chars push the existing ones out to the right).
		MaxLen: maxLen,
	}
	return t
}

// Text returns the current text.
func (t *TextField) Text() string { return t.editor.Text() }

// HasFocus reports whether the embedded editor currently owns keyboard focus.
func (t *TextField) HasFocus(gtx layout.Context) bool { return gtx.Focused(&t.editor) }

// Set sets the text programmatically. It does not call OnChange.
// Setting the text the field already shows is a no-op: it must not
// touch the editor, because SetText resets the caret to the beginning —
// the app echoes every change back through send → applyParam → Set on
// each keystroke, and resetting the caret there would break typing
// (entered text comes out reversed with the caret stuck at the left).
func (t *TextField) Set(s string) {
	if t.MaxLen > 0 && len(s) > t.MaxLen {
		s = s[:t.MaxLen]
	}
	if t.editor.Text() == s {
		t.last = s
		return
	}
	t.editor.SetText(s)
	t.last = t.editor.Text()
}

// Measure returns the text field dimensions without drawing or handling input.
func (t *TextField) Measure(gtx layout.Context) image.Point {
	w, total := t.dimensions(gtx)
	return image.Pt(w, total)
}

func (t *TextField) dimensions(gtx layout.Context) (w, total int) {
	w = gtx.Dp(fieldWidthDp)
	if max := gtx.Constraints.Max.X; w > max && max > 0 {
		w = max
	}
	return w, gtx.Dp(fieldHeightDp) + gtx.Dp(titleDp)
}

// Layout lays out the text field and handles its input.
func (t *TextField) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	w, total := t.dimensions(gtx)
	h := gtx.Dp(fieldHeightDp)
	gtx.Constraints = layout.Exact(image.Pt(w, total))

	// drain editor events first so changes are detected before the
	// editor layout consumes them; the editor's own MaxLen keeps the
	// text within the limit, so no truncation is needed here (truncating
	// afterwards reset the caret to 0 and let new chars push the
	// existing ones out to the right)
	for {
		ev, ok := t.editor.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			s := t.editor.Text()
			if s != t.last {
				t.last = s
				if t.OnChange != nil {
					t.OnChange(s)
				}
			}
		}
	}

	// bezel + dark screen
	fillRect(gtx, 0, 0, float32(w), float32(h), th.PanelEdge)
	fillRect(gtx, 1, 1, float32(w-2), float32(h-2), rgb(0x050705))

	// editor inside the screen area
	es := material.Editor(t.mth, &t.editor, "")
	es.TextSize = unit.Sp(12)
	es.Color = rgb(ledLit)
	sel := rgb(ledLit)
	sel.A = 60
	es.SelectionColor = sel
	pad := gtx.Dp(4)
	child := gtx
	child.Constraints = layout.Exact(image.Pt(w-2*pad, h-2*pad))
	Offset(gtx, pad, pad, func() { es.Layout(child) })

	// mandatory title below the field, left-aligned
	cell := gtx.Dp(FontCellDp)
	Offset(gtx, 4, h+1, func() { DrawPixelText(gtx, t.Title, cell) })

	return layout.Dimensions{Size: image.Pt(w, total)}
}
