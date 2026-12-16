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

func TestToggleSet(t *testing.T) {
	tg := NewToggle("SWITCH", "patch/temp/tone/1/switch")
	if tg.On() {
		t.Error("new toggle is on, want off")
	}
	var got []bool
	tg.OnChange = func(on bool) { got = append(got, on) }
	tg.Set(true) // programmatic: no callback
	if !tg.On() || len(got) != 0 {
		t.Errorf("Set(true): On=%v calls=%v, want true/[]", tg.On(), got)
	}
	tg.Set(false)
	if tg.On() || len(got) != 0 {
		t.Errorf("Set(false): On=%v calls=%v, want false/[]", tg.On(), got)
	}
}

// toggleGtx drives one frame of the toggle through r, like the app loop.
func toggleFrame(r *input.Router, tg *Toggle, th *Theme) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(72, 82)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	tg.Layout(gtx, th)
	r.Frame(ops)
}

func TestToggleClickToggles(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	tg := NewToggle("SWITCH", "patch/temp/tone/1/switch")
	var got []bool
	tg.OnChange = func(on bool) { got = append(got, on) }

	toggleFrame(r, tg, &th) // register the tag
	// click in the middle of the switch
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonPrimary,
		Position:  f32.Pt(36, 36),
		PointerID: 1,
		Time:      time.Second,
	})
	toggleFrame(r, tg, &th) // deliver the press during layout
	if !tg.On() {
		t.Error("after click: On() = false, want true")
	}
	if len(got) != 1 || !got[0] {
		t.Errorf("OnChange calls = %v, want [true]", got)
	}
	// click again toggles back off
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonPrimary,
		Position:  f32.Pt(36, 36),
		PointerID: 1,
		Time:      2 * time.Second,
	})
	toggleFrame(r, tg, &th)
	if tg.On() {
		t.Error("after second click: On() = true, want false")
	}
	if len(got) != 2 || got[1] {
		t.Errorf("OnChange calls = %v, want [true false]", got)
	}
}

func TestToggleScroll(t *testing.T) {
	r := new(input.Router)
	th := DefaultTheme()
	tg := NewToggle("SWITCH", "patch/temp/tone/1/switch")
	var got []bool
	tg.OnChange = func(on bool) { got = append(got, on) }

	toggleFrame(r, tg, &th)
	// wheel up = on
	r.Queue(pointer.Event{
		Kind:      pointer.Scroll,
		Position:  f32.Pt(36, 36),
		PointerID: 1,
		Time:      time.Second,
		Scroll:    f32.Pt(0, -120),
	})
	toggleFrame(r, tg, &th)
	if !tg.On() || len(got) != 1 || !got[0] {
		t.Errorf("after wheel up: On=%v calls=%v, want true/[true]", tg.On(), got)
	}
	// wheel up again: no change, no callback
	r.Queue(pointer.Event{
		Kind:      pointer.Scroll,
		Position:  f32.Pt(36, 36),
		PointerID: 1,
		Time:      2 * time.Second,
		Scroll:    f32.Pt(0, -120),
	})
	toggleFrame(r, tg, &th)
	if len(got) != 1 {
		t.Errorf("repeated wheel up: calls=%v, want [true]", got)
	}
	// wheel down = off
	r.Queue(pointer.Event{
		Kind:      pointer.Scroll,
		Position:  f32.Pt(36, 36),
		PointerID: 1,
		Time:      3 * time.Second,
		Scroll:    f32.Pt(0, 120),
	})
	toggleFrame(r, tg, &th)
	if tg.On() || len(got) != 2 || got[1] {
		t.Errorf("after wheel down: On=%v calls=%v, want false/[true false]", tg.On(), got)
	}
}

func TestToggleLayoutSmoke(t *testing.T) {
	th := DefaultTheme()
	gtx := smokeGtx(780, 600)
	tg := NewToggle("SWITCH", "patch/temp/tone/1/switch")
	tg.Set(true)
	d := tg.Layout(gtx, &th)
	if d.Size.X != gtx.Dp(KnobDp) || d.Size.Y != gtx.Dp(KnobDp)+gtx.Dp(titleDp) {
		t.Errorf("toggle dims = %v, want (%d, %d)", d.Size, gtx.Dp(KnobDp), gtx.Dp(KnobDp)+gtx.Dp(titleDp))
	}
}
