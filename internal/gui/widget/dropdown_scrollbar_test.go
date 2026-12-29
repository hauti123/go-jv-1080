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
	x := float32(260 - ScrollbarWidthDp/2)
	top := float32(ddButtonDp + titleDp)
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+5), PointerID: 1, Time: tm})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+8), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()

	if d.list.Position.First == before.First && d.list.Position.Offset == before.Offset {
		t.Error("dropdown scrollbar drag did not move the list position")
	}
	if !d.open {
		t.Error("dropdown scrollbar drag closed the dropdown")
	}
	if d.Value() != 0 || changes != 0 {
		t.Errorf("dropdown scrollbar drag changed selection: value=%d OnChange calls=%d, want 0/0", d.Value(), changes)
	}
}
