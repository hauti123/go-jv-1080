package widget

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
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
