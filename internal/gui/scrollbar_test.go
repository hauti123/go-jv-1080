package gui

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

	"go-jv-1080/internal/gui/widget"
)

// dragTestScrollbar drags a vertical scrollbar whose track starts at top.
// The first small move establishes Gio's drag anchor; the second moves the
// handle down the track.
func dragTestScrollbar(r *input.Router, x, top float32, frame func()) {
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+5), PointerID: 1, Time: tm})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+8), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, top+80), PointerID: 1, Time: tm + 3*time.Millisecond})
	frame()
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
	before := s.list.Position
	x := float32(dims.Size.X - widget.ScrollbarWidthDp/2)
	// Tab row 24 + two group rows 24 each + list inset 6. USER has no
	// expansion group header.
	const listTop = 78
	dragTestScrollbar(r, x, listTop, frame)
	if s.list.Position.First == before.First && s.list.Position.Offset == before.Offset {
		t.Error("sidebar scrollbar drag did not move the list position")
	}
	if len(*numbers) != 0 || s.selected != 0 || s.lastClickRow != 0 {
		t.Errorf("scrollbar drag reached row input: selections=%v selected=%d lastClickRow=%d", *numbers, s.selected, s.lastClickRow)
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
	before := p.list.Position
	x := float32(780 - widget.ScrollbarWidthDp/2)
	const listTop = 30 // tab row 24 + content inset 6
	dragTestScrollbar(r, x, listTop, frame)
	if p.list.Position.First == before.First && p.list.Position.Offset == before.Offset {
		t.Error("patch editor scrollbar drag did not move the list position")
	}
}
