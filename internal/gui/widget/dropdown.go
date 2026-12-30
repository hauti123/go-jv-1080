package widget

import (
	"image"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"go-jv-1080/internal/util"
)

// Dropdown is a custom-drawn drop-down list in the MK-II style of the
// other widgets: a box showing the current entry (dot-matrix text) that
// opens on click; while open, a scrollable list of all entries is drawn
// as an overlay (deferred to the end of the frame, so it paints on top of
// the following widgets without moving them). The list opens below the
// box, or above it when there is not enough space below (see ViewH/TopY)
// and its height is capped so it is never cut off at the window edge.
// Clicking an entry selects it and closes the list; clicking anywhere
// outside the open list closes it too, keeping the currently selected
// value. While open, the cursor up/down keys move the
// selection bar (Return/Space select it, Escape closes). The mandatory
// Title is written below the box, left-aligned.
//
// A Dropdown is bound to a device parameter through Key, a path-like
// string resolved solely by the device layer (e.g. the wave number
// "patch/temp/tone/1/number"); OnChange is called with the selected
// index (0..len(Options)-1).
type Dropdown struct {
	Title   string   // mandatory, written below the box
	Key     string   // device parameter key this dropdown is bound to
	Options []string // entries of the list
	WidthDp int      // optional box width override in dp; 0 = default ddWidthDp (packs dropdowns into a one-line parameter row)

	// Pictograms optionally holds one pictogram per option (same length as
	// Options, e.g. ToneStructPictograms for the tone structure). When set,
	// the box and the (taller, ddRowPicDp) open list rows show only the
	// entry's pictogram (no text) and the box is wider (ddWidthPicDp).
	// A length mismatch disables pictograms.
	Pictograms []Pictogram

	value      int  // selected index
	open       bool // list is open
	up         bool // open towards the top (not enough space below)
	openLH     int  // list height chosen when the list was opened
	hover      int  // selection bar index while the list is open
	hoverMoved bool // hover changed since the last frame (bar needs to be kept visible)
	list       ScrollList
	tags       []ddTag // tags[0] = button, tags[i+1] = option i
	scrim      ddTag   // full-area hit area while open: a press outside the list closes it
	keyTag     ddTag   // keyboard focus tag while open (arrow keys / Return / Escape)
	focused    bool    // keyTag currently holds the keyboard focus

	// ViewH is the height in px of the area the open list overlay must fit
	// into (the window), and TopY is the y position of the box top in the
	// same coordinate space. When ViewH > 0 and there is not enough space
	// below the box, the list opens towards the top. ViewH == 0 disables
	// the check (always open downwards).
	ViewH int
	TopY  int

	// OnChange is called with the new index whenever the user selects an
	// entry. It is not called for programmatic Set calls.
	OnChange func(index int)
}

// ddTag is the event tag of the dropdown button (idx -1) or of option i.
type ddTag struct{ idx int }

const (
	ddWidthDp     = 260 // nominal width of the box
	ddWidthPicDp  = 368 // width of the box when the options have pictograms (wide enough for the SVG at full height)
	ddButtonDp    = 22  // height of the box
	ddButtonPicDp = 82  // height of the box when the options have pictograms (same as the list rows)
	ddRowDp       = 16  // height of one list row
	ddRowPicDp    = 82  // height of one list row when the options have pictograms
	ddListDp      = 168 // max height of the open list
)

// DropdownWidthDp is the nominal width of the dropdown box, exported so
// the app layer can place several dropdowns side by side at full width.
const DropdownWidthDp = ddWidthDp

// DropdownPicWidthDp is the width of a dropdown box with pictograms,
// exported for the app layer (same purpose as DropdownWidthDp).
const DropdownPicWidthDp = ddWidthPicDp

// NewDropdown returns a dropdown with the given title, device parameter
// key and options, initially closed with the first entry selected.
func NewDropdown(title, key string, options []string) *Dropdown {
	d := &Dropdown{Title: title, Key: key, list: NewScrollList(layout.Vertical)}
	d.SetOptions(options)
	return d
}

// SetOptions replaces the options, keeping the current selection clamped
// into the new range. It does not call OnChange.
func (d *Dropdown) SetOptions(options []string) {
	d.Options = options
	d.tags = make([]ddTag, len(options)+1)
	for i := range d.tags {
		d.tags[i].idx = i - 1
	}
	d.Set(d.value)
}

// Value returns the selected index.
func (d *Dropdown) Value() int { return d.value }

// IsOpen reports whether the dropdown list is open.
func (d *Dropdown) IsOpen() bool { return d.open }

// Set selects an index programmatically (clamped to the range). It does
// not call OnChange.
func (d *Dropdown) Set(i int) {
	if len(d.Options) == 0 {
		d.value = 0
		return
	}
	d.value = util.Clamp(i, 0, len(d.Options)-1)
}

// choose applies a user selection: select, close, report through OnChange.
func (d *Dropdown) choose(i int) {
	d.Set(i)
	d.open = false
	if d.OnChange != nil {
		d.OnChange(d.value)
	}
}

// hasPics reports whether the options are drawn with their pictograms.
func (d *Dropdown) hasPics() bool {
	return len(d.Pictograms) > 0 && len(d.Pictograms) == len(d.Options)
}

// rowH returns the height of one list row: taller when pictograms are shown.
func (d *Dropdown) rowH(gtx layout.Context) int {
	if d.hasPics() {
		return gtx.Dp(ddRowPicDp)
	}
	return gtx.Dp(ddRowDp)
}

// buttonH returns the height of the box: taller when pictograms are shown.
func (d *Dropdown) buttonH(gtx layout.Context) int {
	if d.hasPics() {
		return gtx.Dp(ddButtonPicDp)
	}
	return gtx.Dp(ddButtonDp)
}

// openGeometry decides the direction and height of the open list: towards
// the top when there is not enough space below the box (ViewH/TopY), with
// the height capped to the available space so the list is never cut off at
// the window edge.
func (d *Dropdown) openGeometry(gtx layout.Context, boxTotal int) (up bool, lh int) {
	lh = gtx.Dp(ddListDp)
	rowH := d.rowH(gtx)
	if d.ViewH > 0 {
		spaceBelow := d.ViewH - d.TopY - boxTotal
		needed := lh
		if rows := len(d.Options) * rowH; rows < needed {
			needed = rows
		}
		if spaceBelow < needed && d.TopY > spaceBelow {
			up = true
		}
		if up {
			if lh > d.TopY {
				lh = d.TopY
			}
		} else if spaceBelow > 0 && lh > spaceBelow {
			lh = spaceBelow
		}
	} else if rem := gtx.Constraints.Max.Y - boxTotal; rem > 0 && lh > rem {
		lh = rem
	}
	if lh < rowH {
		lh = rowH // always show at least one row
	}
	return up, lh
}

// moveHover moves the selection bar of the open list by delta entries,
// clamped to the option range. The list position is adjusted separately
// in Layout so the bar always stays visible.
func (d *Dropdown) moveHover(delta int) {
	if len(d.Options) == 0 {
		return
	}
	d.hover = util.Clamp(d.hover+delta, 0, len(d.Options)-1)
	d.hoverMoved = true
}

// Measure returns the closed dropdown dimensions without drawing, handling
// input, or laying out an open overlay.
func (d *Dropdown) Measure(gtx layout.Context) image.Point {
	w, total := d.dimensions(gtx)
	return image.Pt(w, total)
}

func (d *Dropdown) dimensions(gtx layout.Context) (w, boxTotal int) {
	w = gtx.Dp(ddWidthDp)
	if d.hasPics() {
		w = gtx.Dp(ddWidthPicDp)
	}
	if d.WidthDp > 0 {
		w = gtx.Dp(unit.Dp(d.WidthDp))
	}
	if max := gtx.Constraints.Max.X; w > max && max > 0 {
		w = max
	}
	return w, d.buttonH(gtx) + gtx.Dp(titleDp)
}

// Layout lays out the dropdown box (and the open list below it) and
// handles its input.
func (d *Dropdown) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	w, boxTotal := d.dimensions(gtx)
	bh := d.buttonH(gtx)

	// key tag: an event.Op reference (it shares the box's hit area,
	// registered before the button tag so the button stays on top for
	// pointer events) plus a drained key.FocusFilter, which makes the tag
	// focusable at all. It receives key events while the list is open.
	boxClip := clip.Rect{Max: image.Pt(w, bh)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &d.keyTag)
	boxClip.Pop()
	for {
		ev, ok := gtx.Event(key.FocusFilter{Target: &d.keyTag})
		if !ok {
			break
		}
		if fe, ok := ev.(key.FocusEvent); ok {
			if fe.Focus {
				d.focused = true
			} else if d.focused {
				d.focused = false
				d.open = false // focus lost (e.g. click on another control): close
			}
		}
	}

	// button hit area + events
	cs := clip.Rect{Max: image.Pt(w, bh)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &d.tags[0])
	cs.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &d.tags[0], Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			d.open = !d.open
			if d.open {
				d.hover = d.value
				// snapshot direction and height once, so the open
				// list does not resize or flip while open
				d.up, d.openLH = d.openGeometry(gtx, boxTotal)
			}
		}
	}
	if d.open {
		for {
			ev, ok := gtx.Event(key.Filter{Focus: &d.keyTag})
			if !ok {
				break
			}
			e, ok := ev.(key.Event)
			if !ok || e.State != key.Press {
				continue
			}
			switch e.Name {
			case key.NameUpArrow:
				d.moveHover(-1)
			case key.NameDownArrow:
				d.moveHover(1)
			case key.NameReturn, key.NameEnter, key.NameSpace:
				d.choose(d.hover)
			case key.NameEscape:
				d.open = false
			}
		}
	}
	// while open, the scrim catches any press outside the list and closes
	// it, keeping the currently selected value
	for d.open {
		ev, ok := gtx.Event(pointer.Filter{Target: &d.scrim, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			d.open = false
		}
	}

	// box chrome: border, background
	fillRect(gtx, 0, 0, float32(w), float32(bh), th.PanelEdge)
	fillRect(gtx, 1, 1, float32(w-2), float32(bh-2), th.PanelTop)

	// current entry: with pictograms, only the pictogram of the current
	// entry is shown (no text), centered in the box and sized exactly like
	// in the open list rows below; otherwise the entry text is drawn
	// left-aligned, shrunk to fit (leaving room for the arrow)
	if d.hasPics() && d.value >= 0 && d.value < len(d.Pictograms) {
		pw, ph := picSize(d.Pictograms[d.value].Aspect(), bh-2*picPad-2, w-12-2*picPad)
		Offset(gtx, (w-pw)/2, (bh-ph)/2, func() {
			DrawPictogram(gtx, &d.Pictograms[d.value], 0, 0, float32(pw), float32(ph))
		})
	} else {
		cur := ""
		if d.value >= 0 && d.value < len(d.Options) {
			cur = d.Options[d.value]
		}
		cell := fitCell(gtx, cur, w-28)
		csz := PixelTextSize(cur, cell)
		Offset(gtx, 6, (bh-csz.Y)/2, func() { DrawPixelText(gtx, cur, cell) })
	}
	// the arrow is drawn last, on top of a pictogram that reaches the right
	// edge of the box
	ay := float32(bh) / 2
	fillPolygon(gtx, []f32.Point{
		f32.Pt(float32(w-18), ay-3),
		f32.Pt(float32(w-8), ay-3),
		f32.Pt(float32(w-13), ay+3),
	}, th.Label)

	// mandatory title below the box, left-aligned
	cell := gtx.Dp(FontCellDp)
	Offset(gtx, 4, bh+1, func() { DrawPixelText(gtx, d.Title, cell) })

	// The open list is an overlay: it is recorded and deferred to the end
	// of the frame (painting on top of all later widgets) and does not
	// change this widget's dimensions, so the rest of the layout (e.g. the
	// wave row) does not move when the list opens.
	if d.open && len(d.Options) > 0 {
		// use the geometry snapshotted when the list was opened; when
		// there is none (e.g. opened programmatically), compute it now
		lh := d.openLH
		if lh <= 0 {
			d.up, lh = d.openGeometry(gtx, boxTotal)
		}
		// when the bar was moved by the cursor keys, snap the list so the
		// bar is inside the visible part (computed deterministically from
		// hover, never via ScrollTo which lets the list request phantom
		// children past the last row and flicker at the ends). Otherwise
		// leave the position alone so the wheel scrolls the list normally.
		if d.hoverMoved {
			d.hoverMoved = false
			rowH := d.rowH(gtx)
			vis := lh / rowH
			if vis < 1 {
				vis = 1
			}
			maxFirst := len(d.Options) - vis
			if maxFirst < 0 {
				maxFirst = 0
			}
			first := d.hover - vis + 1
			if first < 0 {
				first = 0
			}
			if first > maxFirst {
				first = maxFirst
			}
			d.list.Position = layout.Position{First: first, Offset: 0, BeforeEnd: true}
		}
		// scrim: a full-area hit area, deferred below the list but above
		// all other widgets; any press on it closes the dropdown
		m := op.Record(gtx.Ops)
		cs := clip.Rect{Min: image.Pt(-1<<20, -1<<20), Max: image.Pt(1<<20, 1<<20)}.Push(gtx.Ops)
		event.Op(gtx.Ops, &d.scrim)
		cs.Pop()
		op.Defer(gtx.Ops, m.Stop())
		// the list itself, deferred on top of the scrim: below the box
		// (default) or above it when opening towards the top
		m = op.Record(gtx.Ops)
		oy := boxTotal
		if d.up {
			oy = -lh // open towards the top: list bottom touches the box top
		}
		Offset(gtx, 0, oy, func() {
			cs := clip.Rect{Max: image.Pt(w, lh)}.Push(gtx.Ops)
			child := gtx
			child.Constraints.Min = image.Point{}
			child.Constraints.Max.X = w
			child.Constraints.Max.Y = lh
			listW := max(0, w-gtx.Dp(ScrollbarWidthDp))
			d.list.Layout(child, th, len(d.Options), func(gtx layout.Context, i int) layout.Dimensions {
				rowW := gtx.Constraints.Max.X
				if rowW <= 0 || rowW > listW {
					rowW = listW
				}
				return d.layoutRow(gtx, th, rowW, i)
			})
			cs.Pop()
		})
		op.Defer(gtx.Ops, m.Stop())
	}
	// take/release the keyboard focus only after all pending input events
	// have been drained: executing a command before that would defer their
	// delivery to the next frame
	if d.open && !d.focused {
		gtx.Execute(key.FocusCmd{Tag: &d.keyTag})
		d.focused = true
	} else if !d.open && d.focused {
		gtx.Execute(key.FocusCmd{})
		d.focused = false
	}
	return layout.Dimensions{Size: image.Pt(w, boxTotal)}
}

// layoutRow lays out one option row of the open list: hit area, events,
// background and entry text. The selection bar (d.hover, moved by mouse
// wheel and cursor keys) is drawn as a lit bar; the current value gets a
// dimmer highlight.
func (d *Dropdown) layoutRow(gtx layout.Context, th *Theme, w, i int) layout.Dimensions {
	rh := d.rowH(gtx)
	// the list may request one extra invisible child at each end (e.g. after
	// ScrollTo near the end); render it empty instead of indexing tags out
	// of range
	if i < 0 || i >= len(d.Options) || i+1 >= len(d.tags) {
		return layout.Dimensions{Size: image.Pt(w, rh)}
	}
	cs := clip.Rect{Max: image.Pt(w, rh)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &d.tags[i+1])
	cs.Pop()
	for {
		// presses only: while the list is open the scrim above covers the
		// rows and owns the wheel (moves the selection bar)
		ev, ok := gtx.Event(pointer.Filter{Target: &d.tags[i+1], Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			d.choose(i)
		}
	}
	// row background: the selection bar is fully lit; it is the only
	// indicator while the list is open (the current value is shown in the
	// box, a second bar on the value row would look like two selections)
	if i == d.hover {
		fillRect(gtx, 0, 0, float32(w), float32(rh), rgb(ledLit))
	} else {
		fillRect(gtx, 0, 0, float32(w), float32(rh), rgb(0x101210))
	}
	fillRect(gtx, 0, float32(rh)-1, float32(w), 1, rgb(0x1C1E1C))
	// with pictograms, the row shows only the entry's pictogram (no text),
	// centered; otherwise the entry text is drawn left-aligned, inverted
	// on the lit selection bar
	if d.hasPics() && i < len(d.Pictograms) {
		pw, ph := picSize(d.Pictograms[i].Aspect(), rh-2*picPad-2, w-12-2*picPad)
		Offset(gtx, (w-pw)/2, (rh-ph)/2, func() {
			DrawPictogram(gtx, &d.Pictograms[i], 0, 0, float32(pw), float32(ph))
		})
	} else {
		opt := d.Options[i]
		cell := fitCell(gtx, opt, w-12)
		osz := PixelTextSize(opt, cell)
		if i == d.hover {
			// selection bar: dark glyphs on the lit bar (inverted LED), so
			// the text stays readable instead of merging into the green fill
			Offset(gtx, 6, (rh-osz.Y)/2, func() {
				DrawPixelTextColor(gtx, opt, cell, rgb(0x101210), rgb(ledLit))
			})
		} else {
			Offset(gtx, 6, (rh-osz.Y)/2, func() { DrawPixelText(gtx, opt, cell) })
		}
	}
	return layout.Dimensions{Size: image.Pt(w, rh)}
}

// FitCell is fitCell exported for the app layer (e.g. the sidebar rows).
func FitCell(gtx layout.Context, s string, maxW int) int { return fitCell(gtx, s, maxW) }

// fitCell returns the dot-matrix cell size for s that fits into maxW px,
// at most gtx.Dp(FontCellDp) and at least 1 px.
func fitCell(gtx layout.Context, s string, maxW int) int {
	cell := gtx.Dp(FontCellDp)
	if w1 := PixelTextSize(s, 1).X; w1 > 0 && PixelTextSize(s, cell).X > maxW {
		cell = max(1, maxW/w1)
	}
	return cell
}
