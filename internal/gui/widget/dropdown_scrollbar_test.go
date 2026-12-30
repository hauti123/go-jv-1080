package widget

import (
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestDropdownScrollbarMouseDrag(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	opts := make([]string, 100)
	for i := range opts {
		opts[i] = "OPT"
	}
	d := NewDropdown("SRC", "patch/temp/common/ctrl2src", opts)
	d.open = true
	d.hover = d.value
	changes := 0
	d.OnChange = func(int) { changes++ }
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

	frame() // register the open overlay and its scrollbar
	if !d.open {
		t.Fatal("dropdown closed while registering the open overlay")
	}
	before := d.list.Position
	if d.list.bar.handleLength != scrollbarHandleMinDp {
		t.Fatalf("dropdown handle length = %v, want minimum %d", d.list.bar.handleLength, scrollbarHandleMinDp)
	}
	x := float32(260 - ScrollbarWidthDp/2)
	top := float32(ddButtonDp + titleDp)
	tm := time.Second
	// Grab the lower half of the minimum-size handle, below the raw
	// viewport fraction, and verify that a small move tracks immediately.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+24), PointerID: 1, Time: tm})
	frame()
	if d.list.Position.First != before.First || d.list.Position.Offset != before.Offset {
		t.Fatalf("pressing dropdown handle jumped the list: before=%+v after=%+v", before, d.list.Position)
	}
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+34), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	if math.Abs(float64(d.list.bar.handleStart-10)) > 1.5 {
		t.Errorf("dropdown handle start after 10 px drag = %v, want about 10", d.list.bar.handleStart)
	}
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()

	if d.list.Position.First == before.First && d.list.Position.Offset == before.Offset {
		t.Error("dropdown scrollbar drag did not move the list position")
	}

	// Wheel over the overlay's track must scroll the list without closing
	// the dropdown or changing its selection.
	beforeWheel := d.list.Position
	r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, -120), Position: f32.Pt(x, top+10), PointerID: 1, Time: tm + 4*time.Millisecond})
	frame()
	frame()
	if d.list.Position.First == beforeWheel.First && d.list.Position.Offset == beforeWheel.Offset {
		t.Error("wheel over dropdown scrollbar did not move the list position")
	}
	if !d.open {
		t.Error("dropdown scrollbar input closed the dropdown")
	}
	if d.Value() != 0 || changes != 0 {
		t.Errorf("dropdown scrollbar input changed selection: value=%d OnChange calls=%d, want 0/0", d.Value(), changes)
	}
}
