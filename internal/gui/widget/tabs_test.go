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

func TestTabsSelect(t *testing.T) {
	tb := NewTabs([]string{"COMMON", "TONE 1", "TONE 2", "TONE 3", "TONE 4"})
	if tb.Selected != 0 {
		t.Errorf("initial Selected = %d, want 0", tb.Selected)
	}
	var got []int
	tb.OnSelect = func(i int) { got = append(got, i) }
	tb.selectTab(2)
	if tb.Selected != 2 {
		t.Errorf("Selected after selectTab(2) = %d, want 2", tb.Selected)
	}
	tb.selectTab(2) // no change, no callback
	tb.selectTab(-1)
	tb.selectTab(99)
	if len(got) != 1 || got[0] != 2 {
		t.Errorf("OnSelect calls = %v, want [2]", got)
	}
	// programmatic Select must not call OnSelect
	tb.Select(4)
	if tb.Selected != 4 || len(got) != 1 {
		t.Errorf("Select(4): Selected=%d calls=%v, want 4/[2]", tb.Selected, got)
	}
}

// TestTabsClickLeftToRightSingleSelection delivers a real pointer press
// on a tab to the right of the selected one while a frame is being laid
// out, and checks that only the newly selected tab is drawn selected in
// that frame (the previous tab must not stay lit).
func TestTabsClickLeftToRightSingleSelection(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	tb := NewTabs([]string{"COMMON", "TONE 1", "TONE 2", "TONE 3", "TONE 4"})

	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(500, 24)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		tb.Layout(gtx, &th)
		r.Frame(ops)
	}

	frame() // register the tab tags
	// press in the middle of TONE 1 (tab width 500/5 = 100, so x=150)
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonPrimary,
		Position:  f32.Pt(150, 12),
		PointerID: 1,
		Time:      time.Second,
	})
	frame() // deliver the press during layout

	if tb.Selected != 1 {
		t.Fatalf("Selected = %d, want 1", tb.Selected)
	}
	if len(tb.drawnSelected) != 1 || tb.drawnSelected[0] != 1 {
		t.Errorf("tabs drawn selected in the click frame = %v, want [1]", tb.drawnSelected)
	}
}
