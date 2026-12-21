package widget

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// smokeGtx returns a context with no input source (no events) at 1 px/dp.
func smokeGtx(w, h int) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
}

func TestLayoutSmoke(t *testing.T) {
	th := DefaultTheme()
	gtx := smokeGtx(780, 600)

	k := NewKnob(KnobPan, "PAN", "patch/temp/common/pan", -64, 63)
	if d := k.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("knob dims = %v", d.Size)
	}
	// a knob with a unit renders too (unit drawn below the knob, centered
	// between the scale-end ticks, at a smaller font size)
	k.Unit = "dB"
	k.Set(0)
	if d := k.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("knob with unit dims = %v", d.Size)
	}
	k.Unit = ""
	sw := NewSwitchKnob("WAVE GRP", "patch/temp/tone/1", []string{"INT-A", "INT-B", "EXP-A", "EXP-B", "EXP-C", "EXP-D"})
	sw.Set(4)
	if d := sw.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("switch knob dims = %v", d.Size)
	}
	tg := NewToggle("SWITCH", "patch/temp/tone/1/switch")
	tg.Set(true)
	if d := tg.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("toggle dims = %v", d.Size)
	}
	dd := NewDropdown("WAVE", "patch/temp/tone/1/number", []string{"001 A", "002 B", "003 C"})
	if d := dd.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("dropdown (closed) dims = %v", d.Size)
	}
	dd.open = true
	dd.Set(1)
	// the open list is an overlay: the widget keeps the closed height
	if d := dd.Layout(gtx, &th); d.Size.Y != gtx.Dp(ddButtonDp+titleDp) {
		t.Errorf("dropdown (open) dims = %v, want box height %d (overlay, not in-flow)", d.Size, gtx.Dp(ddButtonDp+titleDp))
	}
	dd.open = false
	tb := NewTabs([]string{"COMMON", "TONE 1", "TONE 2", "TONE 3", "TONE 4"})
	if d := tb.Layout(gtx, &th); d.Size.X != 780 || d.Size.Y <= 0 {
		t.Errorf("tabs dims = %v, want width 780", d.Size)
	}
	tf := NewTextField("NAME", "patch/temp/common/name", 12)
	tf.Set("TEST PATCH")
	if d := tf.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("text field dims = %v", d.Size)
	}
	var tk, lk [4]string
	for i := 0; i < 4; i++ {
		tk[i] = "patch/temp/tone/1/pitch/t" + string(rune('1'+i))
		lk[i] = "patch/temp/tone/1/pitch/l" + string(rune('1'+i))
	}
	env := NewEnvelope("PITCH ENV", tk, lk)
	if d := env.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("envelope dims = %v", d.Size)
	}
	cv := NewCurve("EQ", []CurvePoint{
		{Name: "LOW", XKey: "patch/temp/common/efxprm1", YKey: "patch/temp/common/efxprm2"},
		{Name: "P1", XKey: "patch/temp/common/efxprm5", YKey: "patch/temp/common/efxprm7", QKey: "patch/temp/common/efxprm6"},
		{Name: "P2", XKey: "patch/temp/common/efxprm8", YKey: "patch/temp/common/efxprm10", QKey: "patch/temp/common/efxprm9"},
		{Name: "HIGH", XKey: "patch/temp/common/efxprm3", YKey: "patch/temp/common/efxprm4"},
	}, 0, 127, 0, 127)
	cv.SetPoint(1, 60, 100)
	if d := cv.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Errorf("curve dims = %v", d.Size)
	}
}
