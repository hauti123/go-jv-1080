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

func newScrollListDragFixture() (*input.Router, *ScrollList, func()) {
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
		list.Layout(gtx, &th, scrollListTestRows, scrollListTestElement)
		r.Frame(ops)
	}
	return r, list, frame
}

func TestScrollListMinimumHandleDragTracksGrabPoint(t *testing.T) {
	r, list, frame := newScrollListDragFixture()
	frame()
	if list.bar.handleLength != scrollbarHandleMinDp {
		t.Fatalf("initial handle length = %v, want minimum %d", list.bar.handleLength, scrollbarHandleMinDp)
	}

	x := float32(100 - ScrollbarWidthDp/2)
	tm := time.Second
	before := list.Position
	// The raw viewport is only about 10 px tall, but the visible handle is
	// 32 px. Grab its lower half at y=24, outside the raw viewport fraction.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 24), PointerID: 1, Time: tm})
	frame()
	if list.Position.First != before.First || list.Position.Offset != before.Offset {
		t.Fatalf("pressing the handle jumped the list: before=%+v after=%+v", before, list.Position)
	}

	// Move only 10 px. The handle must move by those same 10 px, preserving
	// the 24 px grab offset, rather than jumping or waiting for more movement.
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 34), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	frame()
	if math.Abs(float64(list.bar.handleStart-10)) > 1.5 {
		t.Errorf("handle start after 10 px drag = %v, want about 10", list.bar.handleStart)
	}
	if list.Position.First == before.First && list.Position.Offset == before.Offset {
		t.Error("small drag from lower handle did not scroll immediately")
	}

	// Dragging beyond the track clamps at the bottom and reaches the last row.
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 200), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	frame()
	wantBottom := float32(100) - list.bar.handleLength
	if math.Abs(float64(list.bar.handleStart-wantBottom)) > 1.5 {
		t.Errorf("handle start at bottom = %v, want %v", list.bar.handleStart, wantBottom)
	}
	if list.Position.First+list.Position.Count < scrollListTestRows {
		t.Errorf("bottom drag did not reach the last row: %+v", list.Position)
	}

	// Dragging back above the track clamps at the top without a dead zone.
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, -100), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()
	frame()
	if math.Abs(float64(list.bar.handleStart)) > 1.5 {
		t.Errorf("handle start at top = %v, want 0", list.bar.handleStart)
	}
	if list.Position.First != 0 || list.Position.Offset != 0 {
		t.Errorf("top drag did not reach the start: %+v", list.Position)
	}
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, -100), PointerID: 1, Time: tm + 4*time.Millisecond})
	frame()
	if list.bar.dragging {
		t.Error("scrollbar remained in dragging state after release")
	}
}

func TestScrollListTrackClickPages(t *testing.T) {
	r, list, frame := newScrollListDragFixture()
	frame()
	x := float32(100 - ScrollbarWidthDp/2)
	click := func(y float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
		frame()
		r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
		frame()
		frame()
	}

	// Initially the handle occupies y=0..32, so y=80 is below it. One click
	// must page down by exactly the 100 px viewport, not warp to y=80.
	click(80, time.Second)
	if got := list.actualScrollPx(scrollListTestRows); math.Abs(float64(got-100)) > 1.5 {
		t.Errorf("content offset after page down = %v, want 100", got)
	}
	total := list.contentLength(scrollListTestRows)
	wantHandle := list.actualScrollPx(scrollListTestRows) / (total - 100) * (100 - list.bar.handleLength)
	if math.Abs(float64(list.bar.handleStart-wantHandle)) > 1.5 {
		t.Errorf("handle start after page down = %v, want %v", list.bar.handleStart, wantHandle)
	}

	// The handle has moved down, so y=0 is now above it. A second click must
	// page back up by one viewport and return both content and handle to 0.
	click(0, 2*time.Second)
	if got := list.actualScrollPx(scrollListTestRows); math.Abs(float64(got)) > 1.5 {
		t.Errorf("content offset after page up = %v, want 0", got)
	}
	if math.Abs(float64(list.bar.handleStart)) > 1.5 {
		t.Errorf("handle start after page up = %v, want 0", list.bar.handleStart)
	}
}

func TestScrollListWheelOverScrollbar(t *testing.T) {
	for _, tc := range []struct {
		name string
		y    float32
	}{
		{name: "handle", y: 10},
		{name: "track", y: 80},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, list, frame := newScrollListDragFixture()
			frame()
			frame()
			before := list.actualScrollPx(scrollListTestRows)
			x := float32(100 - ScrollbarWidthDp/2)
			scroll := func(delta float32, tm time.Duration) {
				r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, delta), Position: f32.Pt(x, tc.y), PointerID: 1, Time: tm})
				frame()
				frame()
			}

			scroll(120, time.Second)
			if got, want := list.actualScrollPx(scrollListTestRows), before+120; math.Abs(float64(got-want)) > 1.5 {
				t.Errorf("wheel down over %s: offset = %v, want %v", tc.name, got, want)
			}
			scroll(-120, 2*time.Second)
			if got := list.actualScrollPx(scrollListTestRows); math.Abs(float64(got-before)) > 1.5 {
				t.Errorf("wheel up over %s: offset = %v, want %v", tc.name, got, before)
			}
		})
	}
}

func TestScrollListWheelPassesStationaryPointer(t *testing.T) {
	r, list, frame := newScrollListDragFixture()
	frame()
	frame()
	const pointerY = 40
	x := float32(100 - ScrollbarWidthDp/2)
	for i := 0; i < 5; i++ {
		r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, 120), Position: f32.Pt(x, pointerY), PointerID: 1, Time: time.Duration(i+1) * time.Second})
		frame()
		frame()
	}
	if got, want := list.actualScrollPx(scrollListTestRows), float32(600); math.Abs(float64(got-want)) > 1.5 {
		t.Errorf("content offset after five wheel steps = %v, want %v", got, want)
	}
	if got := list.bar.handleStart; got <= pointerY {
		t.Errorf("handle start = %v, want past stationary pointer at %d (handle length %v, position %+v)", got, pointerY, list.bar.handleLength, list.Position)
	}
}

func TestScrollListVariableHeightDragTracksPixels(t *testing.T) {
	r := new(input.Router)
	listValue := NewScrollList(layout.Vertical)
	list := &listValue
	th := DefaultTheme()
	heights := []int{50, 150, 50, 150, 50, 150, 50, 150, 50, 150}
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(100, 100)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		list.Layout(gtx, &th, len(heights), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, heights[i])}
		})
		r.Frame(ops)
	}

	frame()
	total := list.contentLength(len(heights))
	travel := float32(100) - list.bar.handleLength
	wantPixels := float32(20) / travel * (total - 100)
	x := float32(100 - ScrollbarWidthDp/2)
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 24), PointerID: 1, Time: tm})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 44), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	frame() // normalize Offset across items with different heights
	if list.Position.First == 0 {
		t.Fatal("test did not exercise Offset normalization across items")
	}
	if got := list.actualScrollPx(len(heights)); math.Abs(float64(got-wantPixels)) > 1.5 {
		t.Errorf("variable-height content offset = %v, want %v", got, wantPixels)
	}
	if math.Abs(float64(list.bar.handleStart-20)) > 1.5 {
		t.Errorf("variable-height handle start = %v, want 20", list.bar.handleStart)
	}
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, 44), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	if math.Abs(float64(list.bar.handleStart-20)) > 1.5 {
		t.Errorf("handle jumped on release: start = %v, want 20", list.bar.handleStart)
	}

	// A later external wheel scroll over the scrollbar must release the
	// frozen estimate and update both the content and handle normally.
	beforeWheel := list.actualScrollPx(len(heights))
	r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, 120), Position: f32.Pt(100-ScrollbarWidthDp/2, 50), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()
	frame()
	if list.bar.frozenLength != 0 {
		t.Error("wheel scroll did not release the frozen content-length estimate")
	}
	if got := list.actualScrollPx(len(heights)); got <= beforeWheel {
		t.Errorf("wheel scroll after drag did not move content: before=%v after=%v", beforeWheel, got)
	}
}
