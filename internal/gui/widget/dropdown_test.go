package widget

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestDropdownInitialAndSet(t *testing.T) {
	d := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"001 A", "002 B", "003 C"})
	if d.Value() != 0 {
		t.Errorf("initial value = %d, want 0", d.Value())
	}
	d.Set(2)
	if d.Value() != 2 {
		t.Errorf("Set(2) = %d, want 2", d.Value())
	}
	d.Set(99)
	if d.Value() != 2 {
		t.Errorf("Set(99) = %d, want 2 (clamped)", d.Value())
	}
	d.Set(-1)
	if d.Value() != 0 {
		t.Errorf("Set(-1) = %d, want 0 (clamped)", d.Value())
	}
}

func TestDropdownChoose(t *testing.T) {
	d := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"001 A", "002 B", "003 C"})
	var got []int
	d.OnChange = func(i int) { got = append(got, i) }
	d.open = true
	d.choose(1)
	if d.Value() != 1 {
		t.Errorf("choose(1) value = %d, want 1", d.Value())
	}
	if d.open {
		t.Errorf("choose did not close the list")
	}
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("OnChange calls = %v, want [1]", got)
	}
	// programmatic Set must not call OnChange
	d.Set(2)
	if len(got) != 1 {
		t.Errorf("Set triggered OnChange: %v", got)
	}
}

// TestDropdownOverlaySelect drives the dropdown through an input router:
// open the list with a click on the box, then click a row of the open
// overlay list and check that the row is hit (despite the list being a
// deferred overlay) and selects + closes.
func TestDropdownOverlaySelect(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	d := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"001 A", "002 B", "003 C"})
	var got []int
	d.OnChange = func(i int) { got = append(got, i) }

	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(260, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		dims := d.Layout(gtx, &th)
		if dims.Size.Y != gtx.Dp(ddButtonDp+titleDp) {
			t.Errorf("dropdown dims = %v, want box-only height %d even when open", dims.Size, gtx.Dp(ddButtonDp+titleDp))
		}
		r.Frame(ops)
	}
	click := func(x, y float32, tm time.Duration) {
		r.Queue(pointer.Event{
			Kind:      pointer.Press,
			Buttons:   pointer.ButtonPrimary,
			Position:  f32.Pt(x, y),
			PointerID: 1,
			Time:      tm,
		})
		// release, otherwise the press grabs the pointer for the box tag
		r.Queue(pointer.Event{
			Kind:      pointer.Release,
			Position:  f32.Pt(x, y),
			PointerID: 1,
			Time:      tm + time.Millisecond,
		})
	}

	frame()                  // register the box tag
	click(50, 10, time.Second) // click the box -> open
	frame()                  // opens; row tags registered (deferred overlay)
	if !d.open {
		t.Fatal("dropdown did not open on box click")
	}
	// click row index 1: rows start below the box+title (boxTotal px),
	// each ddRowDp tall
	boxTotal := 22 + 10 // ddButtonDp + titleDp at 1 px/dp
	click(50, float32(boxTotal+ddRowDp+ddRowDp/2), 2*time.Second)
	frame()
	if d.Value() != 1 {
		t.Errorf("after row click: value = %d, want 1", d.Value())
	}
	if d.open {
		t.Error("after row click: list still open, want closed")
	}
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("OnChange calls = %v, want [1]", got)
	}
}

// TestDropdownClickOutsideCloses verifies that a press outside the open
// list (on the scrim) closes the dropdown without changing the value.
func TestDropdownClickOutsideCloses(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	d := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"001 A", "002 B", "003 C"})
	d.Set(1)
	var got []int
	d.OnChange = func(i int) { got = append(got, i) }

	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(260, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		d.Layout(gtx, &th)
		r.Frame(ops)
	}
	click := func(x, y float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
		r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
	}

	frame()
	click(50, 10, time.Second) // open
	frame()
	if !d.open {
		t.Fatal("dropdown did not open")
	}
	click(10, 350, 2*time.Second) // outside box and list
	frame()
	if d.open {
		t.Error("dropdown still open after outside click, want closed")
	}
	if d.Value() != 1 {
		t.Errorf("value after outside click = %d, want 1 (unchanged)", d.Value())
	}
	if len(got) != 0 {
		t.Errorf("OnChange calls = %v, want none (no selection change)", got)
	}
}

func TestDropdownSetOptionsClamps(t *testing.T) {
	d := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"a", "b", "c", "d", "e"})
	d.Set(4)
	if len(d.tags) != 6 { // button + 5 options
		t.Fatalf("tags = %d, want 6", len(d.tags))
	}
	d.SetOptions([]string{"x", "y"})
	if d.Value() != 1 {
		t.Errorf("value after shrinking options = %d, want 1 (clamped)", d.Value())
	}
	if len(d.Options) != 2 || len(d.tags) != 3 {
		t.Errorf("SetOptions did not replace options/tags: %d/%d", len(d.Options), len(d.tags))
	}
}

// TestDropdownOpenDirection checks that the open list flips towards the top
// when there is not enough space below the box (ViewH/TopY), and stays
// below otherwise.
func TestDropdownOpenDirection(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	opts := make([]string, 16)
	for i := range opts {
		opts[i] = "OPT"
	}
	frame := func(d *Dropdown) {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(260, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		d.open = true
		d.hover = d.value
		d.Layout(gtx, &th)
		r.Frame(ops)
	}
	// box near the bottom of a 400 px window: not enough space below
	d := NewDropdown("SRC", "patch/temp/common/ctrl2src", opts)
	d.ViewH, d.TopY = 400, 360
	frame(d)
	if !d.up {
		t.Errorf("TopY=360 ViewH=400: list opened down, want up")
	}
	// box near the top: plenty of space below
	d2 := NewDropdown("SRC", "patch/temp/common/ctrl2src", opts)
	d2.ViewH, d2.TopY = 400, 40
	frame(d2)
	if d2.up {
		t.Errorf("TopY=40 ViewH=400: list opened up, want down")
	}
	// no viewport info (ViewH == 0): always down (old behavior)
	d3 := NewDropdown("SRC", "patch/temp/common/ctrl2src", opts)
	frame(d3)
	if d3.up {
		t.Errorf("ViewH=0: list opened up, want down")
	}
}

// TestDropdownHoverKeys checks that cursor up/down keys move the selection
// bar and Return selects it.
func TestDropdownHoverKeys(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	d := NewDropdown("SRC", "patch/temp/common/ctrl2src", []string{"OFF", "A", "B", "C"})
	var got []int
	d.OnChange = func(i int) { got = append(got, i) }
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(260, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		d.Layout(gtx, &th)
		r.Frame(ops)
	}
	keyEv := func(name key.Name) {
		r.Queue(key.Event{Name: name, State: key.Press})
	}
	frame()
	d.open = true
	d.hover = d.value
	frame() // takes keyboard focus
	if !d.focused {
		t.Fatal("dropdown did not take keyboard focus when opened")
	}
	keyEv(key.NameDownArrow)
	frame()
	if d.hover != 1 {
		t.Errorf("after Down: hover = %d, want 1", d.hover)
	}
	keyEv(key.NameUpArrow)
	keyEv(key.NameUpArrow) // clamped at 0
	frame()
	if d.hover != 0 {
		t.Errorf("after Up,Up: hover = %d, want 0 (clamped)", d.hover)
	}
	keyEv(key.NameDownArrow)
	keyEv(key.NameDownArrow)
	frame()
	if d.hover != 2 {
		t.Errorf("after Down,Down: hover = %d, want 2", d.hover)
	}
	keyEv(key.NameReturn)
	frame()
	if d.open {
		t.Error("after Return: list still open, want closed")
	}
	if d.Value() != 2 || len(got) != 1 || got[0] != 2 {
		t.Errorf("after Return: value = %d, OnChange = %v, want 2, [2]", d.Value(), got)
	}
}

// TestDropdownWheelIgnored checks that the mouse wheel no longer moves the
// selection bar while the list is open (only the cursor keys do, see
// TestDropdownHoverKeys) but still scrolls the open list itself, reaching
// both ends cleanly.
func TestDropdownWheelIgnored(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	opts := make([]string, 16)
	for i := range opts {
		opts[i] = "OPT"
	}
	d := NewDropdown("SRC", "patch/temp/common/ctrl2src", opts)
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(260, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		d.Layout(gtx, &th)
		r.Frame(ops)
	}
	// wheel over the open list area (below the box)
	scroll := func(y float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, y), Position: f32.Pt(50, 100), PointerID: 1, Time: tm})
	}
	frame()
	d.open = true
	d.hover = d.value
	frame()
	pos0 := d.list.Position
	for i := 0; i < 20; i++ { // wheel down far past the end
		scroll(120, time.Duration(2+i)*time.Second)
		frame()
	}
	if d.hover != 0 {
		t.Errorf("hover after wheel scroll = %d, want 0 (wheel must not move the bar)", d.hover)
	}
	posDown := d.list.Position
	if posDown.First == pos0.First && posDown.Offset == pos0.Offset {
		t.Errorf("wheel did not scroll the open list: position unchanged %+v", pos0)
	}
	if posDown.First+posDown.Count < 16 { // must be able to reach the last entry
		t.Errorf("wheel scroll did not reach the bottom: %+v (len 16)", posDown)
	}
	for i := 0; i < 30; i++ { // wheel back up past the start
		scroll(-120, time.Duration(30+i)*time.Second)
		frame()
	}
	if d.hover != 0 {
		t.Errorf("hover after wheel scroll up = %d, want 0 (wheel must not move the bar)", d.hover)
	}
	if d.list.Position.First != 0 || d.list.Position.Offset > 0 { // must reach the top again
		t.Errorf("wheel scroll did not reach the top: %+v", d.list.Position)
	}
	// cursor keys still move the bar (and snap it into view)
	r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	frame()
	if d.hover != 2 {
		t.Errorf("hover after Down,Down = %d, want 2", d.hover)
	}
}
