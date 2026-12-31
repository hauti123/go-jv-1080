package gui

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

	"go-jv-1080/internal/gui/widget"
)

func assertScrollNear(t *testing.T, got, want, tolerance float32, message string) {
	t.Helper()
	if math.Abs(float64(got-want)) > float64(tolerance) {
		t.Errorf("%s: got %v, want %v (tolerance %v)", message, got, want, tolerance)
	}
}

// scrollbarTestMetrics returns handle travel and content scroll range for a
// viewport and estimated content length at 1 px/dp.
func scrollbarTestMetrics(contentLength, viewportSize float32) (travel, scrollRange float32) {
	handleLength := max(viewportSize*viewportSize/contentLength, float32(32))
	return viewportSize - handleLength, contentLength - viewportSize
}

func clickTestScrollbar(r *input.Router, x, y float32, tm time.Duration, frame func()) {
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	frame()
}

func sidebarScrollPx(s *sidebar) float32 {
	return float32(s.list.Position.First*sidebarRowDp + s.list.Position.Offset)
}

func patchEditorScrollPx(p *patchEditor) float32 {
	px := float32(p.list.Position.Offset)
	for i := 0; i < p.list.Position.First && i < len(p.secH); i++ {
		px += float32(p.secH[i])
	}
	return px
}

func TestSidebarScrollbarMouseDrag(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, _, _, numbers := newTestSidebar()
	var dims layout.Dimensions
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(300, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		dims = s.Layout(gtx, &th)
		r.Frame(ops)
	}

	frame()
	frame()
	const listTop = 106 // tabs/groups 72 + search inset 6 + field 22 + list inset 6
	viewportSize := float32(400 - listTop)
	total := float32(s.list.Position.Length)
	travel, scrollRange := scrollbarTestMetrics(total, viewportSize)
	x := float32(dims.Size.X - widget.ScrollbarWidthDp/2)
	before := sidebarScrollPx(s)

	// Pressing the handle must not move it or the content. A 10 px drag must
	// produce the corresponding pixel scroll immediately.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, listTop+10), PointerID: 1, Time: time.Second})
	frame()
	assertScrollNear(t, sidebarScrollPx(s), before, 0.1, "sidebar handle press moved content")
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, listTop+20), PointerID: 1, Time: time.Second + time.Millisecond})
	frame()
	frame()
	want := before + 10/travel*scrollRange
	assertScrollNear(t, sidebarScrollPx(s), want, 2, "sidebar 10 px drag")
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, listTop+20), PointerID: 1, Time: time.Second + 2*time.Millisecond})
	frame()

	// Track clicks page by one viewport in each direction.
	beforePage := sidebarScrollPx(s)
	clickTestScrollbar(r, x, listTop+viewportSize-10, 2*time.Second, frame)
	assertScrollNear(t, sidebarScrollPx(s), beforePage+viewportSize, 2, "sidebar track page down")
	clickTestScrollbar(r, x, listTop, 3*time.Second, frame)
	assertScrollNear(t, sidebarScrollPx(s), beforePage, 2, "sidebar track page up")

	if len(*numbers) != 0 || s.selected != 0 || s.lastClickRow != 0 {
		t.Errorf("scrollbar input reached row input: selections=%v selected=%d lastClickRow=%d", *numbers, s.selected, s.lastClickRow)
	}
}

func TestPatchEditorScrollbarMouseDrag(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	p, _ := newTestEditor()
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(780, 620)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		p.Layout(gtx, &th)
		r.Frame(ops)
	}

	frame()
	frame()
	const listTop = 30 // tab row 24 + content inset 6
	viewportSize := float32(620 - listTop)
	total := float32(p.list.Position.Length)
	travel, scrollRange := scrollbarTestMetrics(total, viewportSize)
	x := float32(780 - widget.ScrollbarWidthDp/2)
	before := patchEditorScrollPx(p)

	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, listTop+10), PointerID: 1, Time: time.Second})
	frame()
	assertScrollNear(t, patchEditorScrollPx(p), before, 0.1, "patch editor handle press moved content")
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, listTop+20), PointerID: 1, Time: time.Second + time.Millisecond})
	frame()
	frame()
	want := before + 10/travel*scrollRange
	assertScrollNear(t, patchEditorScrollPx(p), want, 3, "patch editor 10 px drag")
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, listTop+20), PointerID: 1, Time: time.Second + 2*time.Millisecond})
	frame()

	beforePage := patchEditorScrollPx(p)
	maxScroll := max(0, total-viewportSize)
	wantPageDown := min(beforePage+viewportSize, maxScroll)
	clickTestScrollbar(r, x, listTop+viewportSize-10, 2*time.Second, frame)
	assertScrollNear(t, patchEditorScrollPx(p), wantPageDown, 3, "patch editor track page down")
	wantPageUp := max(0, wantPageDown-viewportSize)
	clickTestScrollbar(r, x, listTop, 3*time.Second, frame)
	assertScrollNear(t, patchEditorScrollPx(p), wantPageUp, 3, "patch editor track page up")
}
