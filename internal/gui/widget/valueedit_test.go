package widget

import (
	"image"
	"strconv"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// harness drives widgets through a real input router, like the mixer
// tests in internal/gui: queue input events, run a layout frame, repeat.
type harness struct {
	r *input.Router
}

func newHarness() *harness { return &harness{r: new(input.Router)} }

// frame runs one layout pass; fn lays out the widgets under test.
func (h *harness) frame(w, hgt int, fn func(gtx layout.Context)) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      h.r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(w, hgt)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	fn(gtx)
	h.r.Frame(ops)
}

func (h *harness) queue(evs ...event.Event) { h.r.Queue(evs...) }

// click queues a press+release at (x,y) without movement.
func (h *harness) click(x, y float32, tm time.Duration) {
	h.queue(
		pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm},
		pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond},
	)
}

// typeReplace queues an IME edit replacing the whole editor content
// (the current selection) with s.
func (h *harness) typeReplace(v *valueEditor, s string) {
	h.queue(key.EditEvent{Range: key.Range{Start: 0, End: v.editor.Len()}, Text: s})
}

func (h *harness) pressKey(name key.Name) {
	h.queue(key.Event{Name: name, State: key.Press})
}

func (h *harness) scroll(y float32, mods key.Modifiers, x, yPos float32) {
	h.queue(pointer.Event{Kind: pointer.Scroll, Position: f32.Pt(x, yPos), Scroll: f32.Pt(0, y), Modifiers: mods, PointerID: 1})
}

// knobFrame lays out a single knob at the origin (72x82 at 1px/dp).
func knobFrame(h *harness, k *Knob, th *Theme) {
	h.frame(200, 200, func(gtx layout.Context) { k.Layout(gtx, th) })
}

func TestScrollDelta(t *testing.T) {
	cases := []struct {
		y    float32
		mods key.Modifiers
		want int
	}{
		{-120, 0, 1},            // one notch up
		{120, 0, -1},            // one notch down
		{-120, key.ModCtrl, 10}, // Ctrl+notch up = +10 (issue #46)
		{120, key.ModCtrl, -10}, // Ctrl+notch down = -10
		{-240, key.ModCtrl, 20}, // two notches with Ctrl
		{-1, 0, 1},              // sub-notch delta still steps one
		{1, 0, -1},
		{0, 0, 0},
		{-120, key.ModShift, 1}, // Shift alone does not multiply
	}
	for _, c := range cases {
		if got := scrollDelta(c.y, c.mods); got != c.want {
			t.Errorf("scrollDelta(%v, %v) = %d, want %d", c.y, c.mods, got, c.want)
		}
	}
}

func TestParseIntValue(t *testing.T) {
	for s, want := range map[string]int{"64": 64, "+3": 3, "-12": -12, "0": 0} {
		if got, ok := parseIntValue(s); !ok || got != want {
			t.Errorf("parseIntValue(%q) = %d,%v, want %d,true", s, got, ok, want)
		}
	}
	for _, s := range []string{"", "abc", "1.5", "L64", "+"} {
		if _, ok := parseIntValue(s); ok {
			t.Errorf("parseIntValue(%q) succeeded, want failure", s)
		}
	}
}

// TestValueEditorBoxWidthFitsFourDigits pins the editor box sizing: the
// text area is exactly four digits plus one character (half a char of
// space on each side of the center-aligned text), and the width scales
// with the display DPI.
func TestValueEditorBoxWidthFitsFourDigits(t *testing.T) {
	v := &valueEditor{}
	gtx := layout.Context{
		Ops:    new(op.Ops),
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	w := v.boxWidth(gtx)
	textArea := w - 2*editorBoxHPad
	four, one := v.measureText(gtx, "0000"), v.measureText(gtx, "0")
	if four <= 0 || one <= 0 {
		t.Fatalf("measurement failed: four=%d one=%d", four, one)
	}
	if textArea != four+one {
		t.Errorf("text area = %d, want four digits + one char = %d", textArea, four+one)
	}
	if textArea < four {
		t.Errorf("text area %d too narrow for four digits (%d)", textArea, four)
	}
	// cached for the same metric
	if got := v.boxWidth(gtx); got != w {
		t.Errorf("cached box width = %d, want %d", got, w)
	}
	// HiDPI: the width scales with PxPerSp
	gtx2 := gtx
	gtx2.Metric = unit.Metric{PxPerDp: 2, PxPerSp: 2}
	if w2 := v.boxWidth(gtx2); w2 <= w {
		t.Errorf("box width at 2x = %d, want > %d", w2, w)
	}
}

func TestParsePanValue(t *testing.T) {
	for s, want := range map[string]int{
		"C": 0, "c": 0, "L64": -64, "l1": -1, "R63": 63, "r1": 1,
		"-64": -64, "63": 63, "+5": 5,
	} {
		if got, ok := parsePanValue(s); !ok || got != want {
			t.Errorf("parsePanValue(%q) = %d,%v, want %d,true", s, got, ok, want)
		}
	}
	for _, s := range []string{"", "L", "R", "X5", "C5"} {
		if _, ok := parsePanValue(s); ok {
			t.Errorf("parsePanValue(%q) succeeded, want failure", s)
		}
	}
}

// TestKnobClickOpensEditor pins issue #46 click-to-enter: a click
// without drag opens the inline editor, pre-filled with the current
// value and fully selected.
func TestKnobClickOpensEditor(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(64)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	if !k.edit.active {
		t.Fatal("click did not open the inline editor")
	}
	if got := k.edit.editor.Text(); got != "64" {
		t.Errorf("editor text = %q, want %q", got, "64")
	}
	if n := k.edit.editor.SelectionLen(); n != len("64") {
		t.Errorf("selection len = %d, want 2 (all selected)", n)
	}
	if k.Value() != 64 {
		t.Errorf("value changed by opening the editor: %d", k.Value())
	}
}

// TestKnobTypeAndEnterCommits pins the full fast-entry flow: click,
// type a value (replacing the selection), Enter commits it through
// OnChange and closes the editor.
func TestKnobTypeAndEnterCommits(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(64)
	var got []int
	k.OnChange = func(v int) { got = append(got, v) }
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	h.typeReplace(&k.edit, "100")
	knobFrame(h, k, &th)
	h.pressKey(key.NameEnter)
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("editor still open after Enter")
	}
	if k.Value() != 100 {
		t.Errorf("value = %d, want 100", k.Value())
	}
	if len(got) != 1 || got[0] != 100 {
		t.Errorf("OnChange calls = %v, want [100]", got)
	}
}

// TestKnobEnterClamps pins that a committed value is clamped to the
// knob range.
func TestKnobEnterClamps(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	h.typeReplace(&k.edit, "999")
	knobFrame(h, k, &th)
	h.pressKey(key.NameEnter)
	knobFrame(h, k, &th)
	if k.Value() != 127 {
		t.Errorf("value = %d, want 127 (clamped)", k.Value())
	}
}

// TestKnobEscapeCancels pins that Esc closes the editor without
// changing the value.
func TestKnobEscapeCancels(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(64)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	h.typeReplace(&k.edit, "100")
	knobFrame(h, k, &th)
	h.pressKey(key.NameEscape)
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("editor still open after Esc")
	}
	if k.Value() != 64 {
		t.Errorf("value = %d, want 64 (unchanged)", k.Value())
	}
}

// TestKnobInvalidInputCancels pins that Enter with unparseable text
// closes the editor without changing the value.
func TestKnobInvalidInputCancels(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(64)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	// programmatic text bypasses the input filter
	k.edit.editor.SetText("")
	h.pressKey(key.NameEnter)
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("editor still open after invalid Enter")
	}
	if k.Value() != 64 {
		t.Errorf("value = %d, want 64 (unchanged)", k.Value())
	}
}

// TestKnobPanEntry pins pan-style entry: the editor is pre-filled with
// the display form and accepts L/C/R text.
func TestKnobPanEntry(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobPan, "PAN", "patch/temp/common/pan", -64, 63)
	k.Set(-64)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	if got := k.edit.editor.Text(); got != "L64" {
		t.Errorf("editor text = %q, want %q", got, "L64")
	}
	h.typeReplace(&k.edit, "R63")
	knobFrame(h, k, &th)
	h.pressKey(key.NameEnter)
	knobFrame(h, k, &th)
	if k.Value() != 63 {
		t.Errorf("value = %d, want 63 (R63)", k.Value())
	}
}

// TestKnobCustomFormatFallsBackToRawValue pins that a knob whose Format
// renders a non-numeric display (value names, dB) pre-fills the editor
// with the raw numeric value instead.
func TestKnobCustomFormatFallsBackToRawValue(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "WAVE", "patch/temp/tone/1/wave", 0, 3)
	k.Format = func(v int) string { return []string{"Saw", "Square", "Sine", "Noise"}[v] }
	k.Set(1)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	if got := k.edit.editor.Text(); got != "1" {
		t.Errorf("editor text = %q, want raw value %q", got, "1")
	}
	// dB-style format that parses to a different number than the value
	b := NewKnob(KnobMinMax, "BOOST", "patch/temp/common/booster12", 0, 3)
	b.Format = func(v int) string {
		if v <= 0 {
			return "0"
		}
		return "+" + strconv.Itoa(v*6)
	}
	b.Set(1) // displays "+6"
	h2 := newHarness()
	knobFrame(h2, b, &th)
	h2.click(36, 36, time.Second)
	knobFrame(h2, b, &th)
	if got := b.edit.editor.Text(); got != "1" {
		t.Errorf("booster editor text = %q, want raw value %q", got, "1")
	}
}

// TestKnobCtrlScrollStepsTen pins issue #46 Ctrl+Scroll Wheel +10:
// plain wheel steps one, Ctrl+wheel steps ten.
func TestKnobCtrlScrollStepsTen(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(50)
	h := newHarness()
	knobFrame(h, k, &th)
	h.scroll(-120, 0, 36, 36)
	knobFrame(h, k, &th)
	if k.Value() != 51 {
		t.Errorf("after plain scroll up: %d, want 51", k.Value())
	}
	h.scroll(-120, key.ModCtrl, 36, 36)
	knobFrame(h, k, &th)
	if k.Value() != 61 {
		t.Errorf("after Ctrl+scroll up: %d, want 61", k.Value())
	}
	h.scroll(120, key.ModCtrl, 36, 36)
	knobFrame(h, k, &th)
	if k.Value() != 51 {
		t.Errorf("after Ctrl+scroll down: %d, want 51", k.Value())
	}
}

// TestKnobDoubleClickResetsWhileEditing pins that the double-click
// reset still works: the first click opens the editor, the second press
// within the double-click window closes it and resets to zero.
func TestKnobDoubleClickResetsWhileEditing(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(50)
	var got []int
	k.OnChange = func(v int) { got = append(got, v) }
	h := newHarness()
	knobFrame(h, k, &th)
	tm := time.Second
	h.click(36, 36, tm) // opens the editor
	knobFrame(h, k, &th)
	if !k.edit.active {
		t.Fatal("first click did not open the editor")
	}
	// second press within dblClick: reset + close
	h.queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(36, 36), PointerID: 1, Time: tm + 100*time.Millisecond})
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("editor still open after double-click")
	}
	if k.Value() != 0 {
		t.Errorf("value = %d, want 0 (double-click reset)", k.Value())
	}
	if len(got) != 1 || got[0] != 0 {
		t.Errorf("OnChange calls = %v, want [0]", got)
	}
}

// TestKnobDragDialsWithoutEditor pins that a real drag still dials and
// never opens the editor.
func TestKnobDragDialsWithoutEditor(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	h := newHarness()
	knobFrame(h, k, &th)
	tm := time.Second
	h.queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(36, 36), PointerID: 1, Time: tm})
	knobFrame(h, k, &th)
	// move 20px up: beyond the click slop -> drag
	h.queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(36, 16), PointerID: 1, Time: tm + time.Millisecond})
	knobFrame(h, k, &th)
	h.queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(36, 16), PointerID: 1, Time: tm + 2*time.Millisecond})
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("drag opened the editor")
	}
	if k.Value() == 0 {
		t.Error("drag did not change the value")
	}
}

// TestKnobPressWhileEditingCancelsAndDrags pins that a press on the
// knob while its editor is open (even inside the editor rect — the knob
// stays on top) cancels editing and starts a normal drag.
func TestKnobPressWhileEditingCancelsAndDrags(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(50)
	h := newHarness()
	knobFrame(h, k, &th)
	tm := time.Second
	h.click(36, 36, tm) // opens the editor
	knobFrame(h, k, &th)
	if !k.edit.active {
		t.Fatal("click did not open the editor")
	}
	// press well outside the double-click window, inside the editor rect
	h.queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(36, 36), PointerID: 1, Time: tm + time.Second})
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("press while editing did not close the editor")
	}
	h.queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(36, 16), PointerID: 1, Time: tm + time.Second + time.Millisecond})
	knobFrame(h, k, &th)
	h.queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(36, 16), PointerID: 1, Time: tm + time.Second + 2*time.Millisecond})
	knobFrame(h, k, &th)
	if k.Value() == 50 {
		t.Error("drag after cancel did not change the value")
	}
}

// TestKnobOutsideClickClosesEditor pins that a click outside the knob
// while its editor is open closes the editor and discards the entered
// text (issue #46 follow-up).
func TestKnobOutsideClickClosesEditor(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(50)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second) // opens the editor
	knobFrame(h, k, &th)
	if !k.edit.active {
		t.Fatal("click did not open the editor")
	}
	h.typeReplace(&k.edit, "999") // uncommitted change
	knobFrame(h, k, &th)
	h.click(150, 150, 2*time.Second) // outside the knob (72x82)
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Fatal("outside click did not close the editor")
	}
	if k.Value() != 50 {
		t.Errorf("value = %d, want 50 (entered text discarded)", k.Value())
	}
	if k.dragging {
		t.Error("outside click started a drag")
	}
}

// TestKnobOutsideClickConsumed pins the modal dismiss semantics: while
// an editor is open, an outside click is consumed by the deferred
// catcher — it closes the editor but does not reach the widget under
// the cursor; a second click interacts normally.
func TestKnobOutsideClickConsumed(t *testing.T) {
	th := DefaultTheme()
	k1 := NewKnob(KnobMinMax, "L1", "patch/temp/common/level", 0, 127)
	k2 := NewKnob(KnobMinMax, "L2", "patch/temp/common/level", 0, 127)
	h := newHarness()
	frame := func() {
		h.frame(300, 200, func(gtx layout.Context) {
			k1.Layout(gtx, &th)
			off := op.Offset(image.Pt(100, 0))
			off.Add(gtx.Ops)
			k2.Layout(gtx, &th)
		})
	}
	frame()
	h.click(36, 36, time.Second) // knob 1: open editor
	frame()
	if !k1.edit.active {
		t.Fatal("knob 1 editor did not open")
	}
	h.click(136, 36, 2*time.Second) // on knob 2, but consumed by knob 1's catcher
	frame()
	if k1.edit.active {
		t.Error("knob 1 editor still open after outside click")
	}
	if k2.edit.active {
		t.Error("knob 2 editor opened although the click was consumed")
	}
	h.click(136, 36, 3*time.Second) // second click reaches knob 2
	frame()
	if !k2.edit.active {
		t.Error("second click on knob 2 did not open its editor")
	}
}

// TestKnobFocusLossCancels pins the safety net for keyboard focus lost
// without any click (e.g. window deactivate): the editor closes.
func TestKnobFocusLossCancels(t *testing.T) {
	th := DefaultTheme()
	k := NewKnob(KnobMinMax, "LEVEL", "patch/temp/common/level", 0, 127)
	k.Set(50)
	h := newHarness()
	knobFrame(h, k, &th)
	h.click(36, 36, time.Second)
	knobFrame(h, k, &th)
	if !k.edit.active {
		t.Fatal("click did not open the editor")
	}
	knobFrame(h, k, &th)                         // consume the opening-frame focus-check skip
	h.r.Source().Execute(key.FocusCmd{Tag: nil}) // clear focus
	knobFrame(h, k, &th)
	knobFrame(h, k, &th)
	if k.edit.active {
		t.Error("editor still open after keyboard focus was cleared")
	}
	if k.Value() != 50 {
		t.Errorf("value = %d, want 50 (unchanged)", k.Value())
	}
}

// TestFaderClickOpensEditorAndCommits pins the fader side of issue
// #46: a click without drag opens the inline editor (instead of the
// former click-to-jump), and Enter commits the typed value.
func TestFaderClickOpensEditorAndCommits(t *testing.T) {
	th := DefaultTheme()
	f := NewFader(FaderVertical, "LEV", "patch/temp/common/level", 0, 127)
	var got []int
	f.OnChange = func(v int) { got = append(got, v) }
	h := newHarness()
	frame := func() { h.frame(200, 200, func(gtx layout.Context) { f.Layout(gtx, &th, 48, 84) }) }
	frame()
	h.click(24, 42, time.Second)
	frame()
	if !f.edit.active {
		t.Fatal("click did not open the fader editor")
	}
	if f.Value() != 0 {
		t.Errorf("click changed the value to %d, want 0 (no jump)", f.Value())
	}
	h.typeReplace(&f.edit, "100")
	frame()
	h.pressKey(key.NameEnter)
	frame()
	if f.edit.active {
		t.Fatal("editor still open after Enter")
	}
	if f.Value() != 100 {
		t.Errorf("value = %d, want 100", f.Value())
	}
	if len(got) != 1 || got[0] != 100 {
		t.Errorf("OnChange calls = %v, want [100]", got)
	}
}

// TestFaderDragPositionsAbsolutely pins that dragging still positions
// the fader absolutely and does not open the editor.
func TestFaderDragPositionsAbsolutely(t *testing.T) {
	th := DefaultTheme()
	f := NewFader(FaderVertical, "LEV", "patch/temp/common/level", 0, 127)
	h := newHarness()
	frame := func() { h.frame(200, 200, func(gtx layout.Context) { f.Layout(gtx, &th, 48, 84) }) }
	frame()
	tm := time.Second
	// press in the middle, drag to the top (max), release
	h.queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(24, 42), PointerID: 1, Time: tm})
	frame()
	h.queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(24, 10), PointerID: 1, Time: tm + time.Millisecond})
	frame()
	h.queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(24, 10), PointerID: 1, Time: tm + 2*time.Millisecond})
	frame()
	if f.edit.active {
		t.Fatal("drag opened the editor")
	}
	if f.Value() < 100 {
		t.Errorf("value = %d after drag to top, want >= 100", f.Value())
	}
}

// TestFaderOutsideClickClosesEditor pins that an outside click closes
// the fader's editor and discards the entered text.
func TestFaderOutsideClickClosesEditor(t *testing.T) {
	th := DefaultTheme()
	f := NewFader(FaderVertical, "LEV", "patch/temp/common/level", 0, 127)
	f.Set(50)
	h := newHarness()
	frame := func() { h.frame(300, 300, func(gtx layout.Context) { f.Layout(gtx, &th, 48, 84) }) }
	frame()
	h.click(24, 42, time.Second) // opens the editor
	frame()
	if !f.edit.active {
		t.Fatal("click did not open the fader editor")
	}
	h.typeReplace(&f.edit, "999") // uncommitted change
	frame()
	h.click(150, 150, 2*time.Second) // outside the fader (48x84)
	frame()
	if f.edit.active {
		t.Fatal("outside click did not close the editor")
	}
	if f.Value() != 50 {
		t.Errorf("value = %d, want 50 (entered text discarded)", f.Value())
	}
}

// TestFaderCtrlScrollStepsTen pins Ctrl+wheel = ±10 on faders.
func TestFaderCtrlScrollStepsTen(t *testing.T) {
	th := DefaultTheme()
	f := NewFader(FaderVertical, "LEV", "patch/temp/common/level", 0, 127)
	f.Set(50)
	h := newHarness()
	frame := func() { h.frame(200, 200, func(gtx layout.Context) { f.Layout(gtx, &th, 48, 84) }) }
	frame()
	h.scroll(-120, key.ModCtrl, 24, 42)
	frame()
	if f.Value() != 60 {
		t.Errorf("after Ctrl+scroll up: %d, want 60", f.Value())
	}
	h.scroll(120, 0, 24, 42)
	frame()
	if f.Value() != 59 {
		t.Errorf("after plain scroll down: %d, want 59", f.Value())
	}
}
