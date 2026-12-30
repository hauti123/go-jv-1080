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

func TestScrollListDragWithNestedOffset(t *testing.T) {
	for _, tc := range []struct {
		name   string
		origin image.Point
	}{
		{name: "sidebar origin", origin: image.Pt(336, 401)},
		{name: "patch editor origin", origin: image.Pt(1272, 409)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := new(input.Router)
			listValue := NewScrollList(layout.Vertical)
			list := &listValue
			th := DefaultTheme()
			frame := func() {
				ops := new(op.Ops)
				gtx := layout.Context{
					Source:      r.Source(),
					Ops:         ops,
					Constraints: layout.Exact(image.Pt(100, 100)),
					Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
				}
				stack := op.Offset(tc.origin).Push(gtx.Ops)
				list.Layout(gtx, &th, scrollListTestRows, scrollListTestElement)
				stack.Pop()
				r.Frame(ops)
			}
			global := func(x, y float32) f32.Point {
				return f32.Pt(x+float32(tc.origin.X), y+float32(tc.origin.Y))
			}

			frame()
			frame()
			total := list.contentLength(scrollListTestRows)
			travel := float32(100) - list.bar.handleLength
			before := list.actualScrollPx(scrollListTestRows)
			x := float32(100 - ScrollbarWidthDp/2)
			tm := time.Second
			r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: global(x, 24), PointerID: 1, Time: tm})
			frame()
			if got := list.actualScrollPx(scrollListTestRows); got != before {
				t.Fatalf("nested-offset handle press moved content from %v to %v", before, got)
			}
			r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: global(x, 34), PointerID: 1, Time: tm + time.Millisecond})
			frame()
			frame()
			wantPixels := before + 10/travel*(total-100)
			if got := list.actualScrollPx(scrollListTestRows); math.Abs(float64(got-wantPixels)) > 1.5 {
				t.Errorf("nested-offset content offset = %v, want %v", got, wantPixels)
			}
			if math.Abs(float64(list.bar.handleStart-10)) > 1.5 {
				t.Errorf("nested-offset handle start = %v, want 10", list.bar.handleStart)
			}
			r.Queue(pointer.Event{Kind: pointer.Release, Position: global(x, 34), PointerID: 1, Time: tm + 2*time.Millisecond})
			frame()
		})
	}
}
