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

const scrollListTestRows = 100

func scrollListTestElement(gtx layout.Context, _ int) layout.Dimensions {
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 10)}
}

func TestScrollListReservesScrollbarWidth(t *testing.T) {
	th := DefaultTheme()
	list := NewScrollList(layout.Vertical)
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	elementW := 0
	dims := list.Layout(gtx, &th, scrollListTestRows, func(gtx layout.Context, i int) layout.Dimensions {
		elementW = gtx.Constraints.Max.X
		return scrollListTestElement(gtx, i)
	})
	if want := 100 - ScrollbarWidthDp; elementW != want {
		t.Errorf("element width = %d, want %d (scrollbar reserves %d dp)", elementW, want, ScrollbarWidthDp)
	}
	if dims.Size.X != 100 {
		t.Errorf("list width = %d, want 100 including scrollbar", dims.Size.X)
	}
	if list.Position.Length != scrollListTestRows*10 {
		t.Errorf("content length = %d, want %d", list.Position.Length, scrollListTestRows*10)
	}
}

func TestScrollListEmpty(t *testing.T) {
	th := DefaultTheme()
	list := NewScrollList(layout.Vertical)
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	dims := list.Layout(gtx, &th, 0, nil)
	if dims.Size != image.Pt(100, 100) {
		t.Errorf("empty list dimensions = %v, want (100,100)", dims.Size)
	}
}

func TestScrollListMouseDrag(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	list := NewScrollList(layout.Vertical)
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(100, 100)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		list.Layout(gtx, &th, scrollListTestRows, scrollListTestElement)
		r.Frame(ops)
	}

	frame() // register the list and scrollbar hit areas
	x := float32(100 - ScrollbarWidthDp/2)
	tm := time.Second
	// Press inside the initial handle. The first small move establishes the
	// drag anchor; the second moves the handle down the track.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 5), PointerID: 1, Time: tm})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 8), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 80), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	if list.Position.First == 0 && list.Position.Offset == 0 {
		t.Fatal("scrollbar drag did not move the list position")
	}
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, 80), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()
}
