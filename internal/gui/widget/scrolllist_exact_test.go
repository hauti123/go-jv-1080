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

func newExactScrollListFixture(heights []int) (*input.Router, *ScrollList, func()) {
	r := new(input.Router)
	listValue := NewScrollList(layout.Vertical)
	list := &listValue
	th := DefaultTheme()
	frame := func() {
		list.SetExactItemHeights(heights)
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
	return r, list, frame
}

func TestScrollListExactMetricsVariableHeightWheel(t *testing.T) {
	heights := []int{50, 150, 50, 150, 50, 150, 50, 150, 50, 150}
	r, list, frame := newExactScrollListFixture(heights)
	frame()
	frame()
	if got, want := list.Position.Length, 1000; got != want {
		t.Fatalf("exact content length = %d, want %d", got, want)
	}
	handleLength := list.bar.handleLength

	r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, 120), Position: f32.Pt(50, 50), PointerID: 1, Time: time.Second})
	frame()
	if got := list.actualScrollPx(len(heights)); math.Abs(float64(got-120)) > 1.5 {
		t.Errorf("content wheel offset = %v, want 120 (position %+v)", got, list.Position)
	}
	if list.bar.handleLength != handleLength {
		t.Errorf("handle length changed from %v to %v with stable exact metrics", handleLength, list.bar.handleLength)
	}
}

func TestScrollListExactMetricsReachesBoundaries(t *testing.T) {
	heights := []int{50, 150, 50, 150, 50, 150, 50, 150, 50, 150}
	r, list, frame := newExactScrollListFixture(heights)
	frame()
	frame()
	handleLength := list.bar.handleLength
	x := float32(100 - ScrollbarWidthDp/2)
	wheel := func(delta float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Pt(0, delta), Position: f32.Pt(x, 40), PointerID: 1, Time: tm})
		frame()
		frame()
	}
	for i := 0; i < 20; i++ {
		wheel(120, time.Duration(i+1)*time.Second)
	}
	if got, want := list.actualScrollPx(len(heights)), float32(900); math.Abs(float64(got-want)) > 1.5 {
		t.Errorf("bottom offset = %v, want %v (position %+v)", got, want, list.Position)
	}
	if list.Position.First+list.Position.Count != len(heights) {
		t.Errorf("bottom does not include last item: %+v", list.Position)
	}
	if got, want := list.bar.handleStart, float32(100)-handleLength; math.Abs(float64(got-want)) > 1.5 {
		t.Errorf("bottom handle start = %v, want %v", got, want)
	}
	if list.bar.handleLength != handleLength {
		t.Errorf("bottom handle length = %v, want stable %v", list.bar.handleLength, handleLength)
	}

	for i := 0; i < 20; i++ {
		wheel(-120, time.Duration(30+i)*time.Second)
	}
	if got := list.actualScrollPx(len(heights)); math.Abs(float64(got)) > 1.5 {
		t.Errorf("top offset = %v, want 0 (position %+v)", got, list.Position)
	}
	if list.Position.First != 0 || list.Position.Offset != 0 {
		t.Errorf("top position = %+v, want first zero offset", list.Position)
	}
	if math.Abs(float64(list.bar.handleStart)) > 1.5 {
		t.Errorf("top handle start = %v, want 0", list.bar.handleStart)
	}
}

func TestScrollListExactMetricsDragAndTrackClick(t *testing.T) {
	heights := []int{50, 150, 50, 150, 50, 150, 50, 150, 50, 150}
	r, list, frame := newExactScrollListFixture(heights)
	frame()
	frame()
	x := float32(100 - ScrollbarWidthDp/2)
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 24), PointerID: 1, Time: tm})
	frame()
	if got := list.actualScrollPx(len(heights)); math.Abs(float64(got)) > 1.5 {
		t.Fatalf("handle press moved exact offset to %v", got)
	}
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 34), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	frame()
	if got := list.bar.handleStart; math.Abs(float64(got-10)) > 1.5 {
		t.Errorf("exact drag handle start = %v, want 10", got)
	}
	beforePage := list.actualScrollPx(len(heights))
	if beforePage <= 0 {
		t.Fatal("exact drag did not scroll")
	}
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, 34), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()

	// The handle is now around y=10..42, so y=80 is track. One click pages
	// by the 100 px viewport rather than warping to the pointer.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 80), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, 80), PointerID: 1, Time: tm + 4*time.Millisecond})
	frame()
	frame()
	if got, want := list.actualScrollPx(len(heights)), beforePage+100; math.Abs(float64(got-want)) > 1.5 {
		t.Errorf("exact track page offset = %v, want %v", got, want)
	}
}
