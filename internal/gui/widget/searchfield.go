package widget

import (
	"image"

	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	searchFieldWidthDp  = 260
	searchFieldHeightDp = 22
	searchClearWidthDp  = 18
)

// searchClearTag is the event tag of the search field's clear button.
type searchClearTag struct{}

// SearchField is a single-line search input styled like the other widgets.
// It is not bound to a device parameter. OnChange is called while the user
// types and when the clear button is pressed; OnSubmit is called when Enter
// is pressed while the editor has keyboard focus.
type SearchField struct {
	editor   widget.Editor
	mth      *material.Theme
	hint     string
	last     string
	clearTag searchClearTag

	// OnChange is called with the full text after every user edit and after
	// the clear button empties the field. Programmatic Set calls do not call it.
	OnChange func(text string)
	// OnSubmit is called when the user presses Enter in the field.
	OnSubmit func()
}

// NewSearchField returns an empty search field with the given hint.
func NewSearchField(hint string) *SearchField {
	mth := material.NewTheme()
	mth.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	s := &SearchField{mth: mth, hint: hint}
	s.editor.SingleLine = true
	s.editor.Submit = true
	return s
}

// Text returns the current search text.
func (s *SearchField) Text() string { return s.editor.Text() }

// Set sets the search text programmatically without calling OnChange.
func (s *SearchField) Set(text string) {
	if s.editor.Text() == text {
		s.last = text
		return
	}
	s.editor.SetText(text)
	s.last = s.editor.Text()
}

// HasFocus reports whether the embedded editor currently owns keyboard focus.
func (s *SearchField) HasFocus(gtx layout.Context) bool { return gtx.Focused(&s.editor) }

// Measure returns the search field dimensions without drawing or handling input.
func (s *SearchField) Measure(gtx layout.Context) image.Point { return s.dimensions(gtx) }

func (s *SearchField) dimensions(gtx layout.Context) image.Point {
	w := gtx.Dp(searchFieldWidthDp)
	if max := gtx.Constraints.Max.X; w > max && max > 0 {
		w = max
	}
	return image.Pt(w, gtx.Dp(searchFieldHeightDp))
}

// clear empties the field and reports the change like a user edit.
func (s *SearchField) clear() {
	if s.editor.Text() == "" {
		return
	}
	s.Set("")
	if s.OnChange != nil {
		s.OnChange("")
	}
}

// Layout lays out the search field, its clear button, and handles input.
func (s *SearchField) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	size := s.dimensions(gtx)
	w, h := size.X, size.Y
	gtx.Constraints = layout.Exact(size)

	// Drain editor events first so filtering happens before the sidebar lays
	// out its list in the same frame.
	for {
		ev, ok := s.editor.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			text := s.editor.Text()
			if text != s.last {
				s.last = text
				if s.OnChange != nil {
					s.OnChange(text)
				}
			}
		case widget.SubmitEvent:
			if s.OnSubmit != nil {
				s.OnSubmit()
			}
		}
	}

	// The clear button's hit area was registered by the previous frame.
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.clearTag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			s.clear()
		}
	}

	// Bezel and dark screen.
	fillRect(gtx, 0, 0, float32(w), float32(h), th.PanelEdge)
	fillRect(gtx, 1, 1, float32(w-2), float32(h-2), rgb(0x050705))

	// Always reserve room for the clear button so the editor width does not
	// change when the first character is typed.
	pad := gtx.Dp(4)
	clearW := gtx.Dp(searchClearWidthDp)
	editorW := max(0, w-2*pad-clearW)
	editorH := max(0, h-2*pad)
	es := material.Editor(s.mth, &s.editor, s.hint)
	es.TextSize = unit.Sp(12)
	es.Color = rgb(ledLit)
	es.HintColor = th.Sub
	sel := rgb(ledLit)
	sel.A = 60
	es.SelectionColor = sel
	child := gtx
	child.Constraints = layout.Exact(image.Pt(editorW, editorH))
	Offset(gtx, pad, pad, func() { es.Layout(child) })

	if s.editor.Text() != "" {
		x := max(0, w-clearW)
		cs := clip.Rect{Min: image.Pt(x, 0), Max: image.Pt(w, h)}.Push(gtx.Ops)
		event.Op(gtx.Ops, &s.clearTag)
		cs.Pop()
		fillRect(gtx, float32(x), 1, float32(max(0, w-x)), float32(max(0, h-2)), th.PanelTop)
		cell := gtx.Dp(FontCellDp)
		sz := PixelTextSize("x", cell)
		Offset(gtx, x+(w-x-sz.X)/2, (h-sz.Y)/2, func() { DrawPixelText(gtx, "x", cell) })
	}

	return layout.Dimensions{Size: size}
}
