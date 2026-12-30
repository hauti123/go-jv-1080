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
	"go-jv-1080/internal/jv1080"
)

// sentParam records one mixer write.
type sentParam struct {
	key   string
	value any
}

// newTestMixer returns a mixer whose send appends to sent.
func newTestMixer(sent *[]sentParam) *mixer {
	return newMixer(func(key string, value any) { *sent = append(*sent, sentParam{key, value}) })
}

func TestMixerKeys(t *testing.T) {
	if got := toneLevelKey(2); got != "patch/temp/tone/2/efx/outputlevel" {
		t.Errorf("toneLevelKey(2) = %q", got)
	}
	if got := tonePanKey(3); got != "patch/temp/tone/3/tva/pan" {
		t.Errorf("tonePanKey(3) = %q", got)
	}
	if got := toneSwitchKey(4); got != "patch/temp/tone/4/switch" {
		t.Errorf("toneSwitchKey(4) = %q", got)
	}
	if masterLevelKey != "patch/temp/common/level" || masterPanKey != "patch/temp/common/pan" {
		t.Errorf("master keys = %q / %q", masterLevelKey, masterPanKey)
	}
}

func TestMixerMuteToggle(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	if !m.tones[0].on || m.tones[0].mute.lit {
		t.Fatal("tone 1 should start on and unmuted")
	}
	m.toggleMute(0)
	if m.tones[0].on || !m.tones[0].mute.lit {
		t.Fatal("after mute: tone 1 should be off and M lit")
	}
	if len(sent) != 1 || sent[0].key != "patch/temp/tone/1/switch" || sent[0].value != false {
		t.Fatalf("mute sends = %+v, want one switch=false", sent)
	}
	m.toggleMute(0)
	if !m.tones[0].on || m.tones[0].mute.lit {
		t.Fatal("after unmute: tone 1 should be on and M unlit")
	}
	if len(sent) != 2 || sent[1].value != true {
		t.Fatalf("unmute sends = %+v, want switch=true", sent)
	}
}

func TestMixerSoloSwitchesOthersOff(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	m.toggleSolo(0) // solo tone 1
	if !m.tones[0].soloed || !m.tones[0].solo.lit {
		t.Fatal("tone 1 should be soloed and S lit")
	}
	// tones 2-4 switched off behind the scenes, tone 1 untouched
	want := []sentParam{
		{"patch/temp/tone/2/switch", false},
		{"patch/temp/tone/3/switch", false},
		{"patch/temp/tone/4/switch", false},
	}
	if len(sent) != len(want) {
		t.Fatalf("solo sends = %+v, want %+v", sent, want)
	}
	for i, w := range want {
		if sent[i] != w {
			t.Fatalf("solo sends[%d] = %+v, want %+v", i, sent[i], w)
		}
	}
	for i := 1; i < 4; i++ {
		if m.tones[i].sent || m.tones[i].on != true {
			t.Fatalf("tone %d: sent=%v on=%v, want sent=false on=true (forced off)", i+1, m.tones[i].sent, m.tones[i].on)
		}
	}
	// un-solo restores the others
	sent = nil
	m.toggleSolo(0)
	want = []sentParam{
		{"patch/temp/tone/2/switch", true},
		{"patch/temp/tone/3/switch", true},
		{"patch/temp/tone/4/switch", true},
	}
	if len(sent) != len(want) {
		t.Fatalf("unsolo sends = %+v, want %+v", sent, want)
	}
	for i, w := range want {
		if sent[i] != w {
			t.Fatalf("unsolo sends[%d] = %+v, want %+v", i, sent[i], w)
		}
	}
}

func TestMixerSoloKeepsMutedToneOff(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	m.toggleMute(1) // mute tone 2
	sent = nil
	m.toggleSolo(0) // solo tone 1: only tones 3,4 get switched off
	if len(sent) != 2 || sent[0].key != "patch/temp/tone/3/switch" || sent[1].key != "patch/temp/tone/4/switch" {
		t.Fatalf("solo sends = %+v, want tones 3+4 off", sent)
	}
	sent = nil
	m.toggleSolo(0) // un-solo: muted tone 2 stays off, tones 3,4 restored
	if len(sent) != 2 || sent[0].value != true || sent[1].value != true {
		t.Fatalf("unsolo sends = %+v, want tones 3+4 back on, tone 2 untouched", sent)
	}
	if m.tones[1].sent {
		t.Fatal("muted tone 2 must stay off after un-solo")
	}
}

func TestMixerApplyParam(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	m.applyParam("patch/temp/tone/2/efx/outputlevel", 55)
	if m.tones[1].level.Value() != 55 {
		t.Fatalf("tone 2 level = %d, want 55", m.tones[1].level.Value())
	}
	m.applyParam("patch/temp/tone/2/tva/pan", "L10")
	if m.tones[1].pan.Value() != -10 {
		t.Fatalf("tone 2 pan = %d, want -10", m.tones[1].pan.Value())
	}
	m.applyParam("patch/temp/common/level", 100)
	if m.masterLevel.Value() != 100 {
		t.Fatalf("master level = %d, want 100", m.masterLevel.Value())
	}
	m.applyParam("patch/temp/common/pan", 5)
	if m.masterPan.Value() != 5 {
		t.Fatalf("master pan = %d, want 5", m.masterPan.Value())
	}
	// switch update with no solo active updates the M button
	m.applyParam("patch/temp/tone/3/switch", 0)
	if m.tones[2].on || !m.tones[2].mute.lit {
		t.Fatal("device switch=0 should mute tone 3 (M lit)")
	}
	// unrelated keys are ignored
	m.applyParam("patch/temp/tone/1/tvf/cutoff", 64)
	m.applyParam("patch/temp/common/efxtype", 3)
	if len(sent) != 0 {
		t.Fatalf("applyParam must not send, got %+v", sent)
	}
}

func TestMixerApplyParamSwitchDuringSoloKeepsUserState(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	m.toggleSolo(0) // solo tone 1 -> tones 2-4 forced off
	m.applyParam("patch/temp/tone/2/switch", 0) // device confirms the forced-off
	if m.tones[1].on != true {
		t.Fatal("forced-off tone must keep its user on state during solo")
	}
	if m.tones[1].mute.lit {
		t.Fatal("M must stay unlit for a tone only forced off by solo")
	}
}

func TestMixerLoadPatch(t *testing.T) {
	var sent []sentParam
	m := newTestMixer(&sent)
	p := jv1080.NewPatch([4]byte{0x10, 0x00, 0x00, 0x00})
	p.Tones[0][0x7E] = 33 // tone 1 efx outputlevel
	p.Tones[1][0x77] = 64 + 7
	p.SetToneSwitch(3, false)
	p.Common[0x2E] = 90 // common level
	p.Common[0x2F] = 64 - 5
	m.loadPatch(p)
	if m.tones[0].level.Value() != 33 {
		t.Fatalf("tone 1 level = %d, want 33", m.tones[0].level.Value())
	}
	if m.tones[1].pan.Value() != 7 {
		t.Fatalf("tone 2 pan = %d, want 7", m.tones[1].pan.Value())
	}
	if m.tones[2].on || !m.tones[2].mute.lit {
		t.Fatal("tone 3 switch off in patch -> muted, M lit")
	}
	if m.masterLevel.Value() != 90 || m.masterPan.Value() != -5 {
		t.Fatalf("master = %d/%d, want 90/-5", m.masterLevel.Value(), m.masterPan.Value())
	}
}

// mixerFrame runs one layout frame of the mixer with a real input router.
func mixerFrame(r *input.Router, m *mixer, th *widget.Theme, w, h int) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	m.Layout(gtx, th)
	r.Frame(ops)
}

func TestMixerLayoutSmoke(t *testing.T) {
	th := widget.DefaultTheme()
	var sent []sentParam
	m := newTestMixer(&sent)
	r := new(input.Router)
	mixerFrame(r, m, &th, 900, 300)
}

func TestMixerMButtonClick(t *testing.T) {
	th := widget.DefaultTheme()
	var sent []sentParam
	m := newTestMixer(&sent)
	r := new(input.Router)
	mixerFrame(r, m, &th, 900, 300)
	// tone 1 strip starts at x=9 (pad); M button: bx = 9+(138-90)/2 = 33,
	// by = 9+27+3+84+6+27+6 = 162, size 42 -> click its center (54, 183)
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(54, 183), PointerID: 1, Time: tm})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(54, 183), PointerID: 1, Time: tm + time.Millisecond})
	mixerFrame(r, m, &th, 900, 300)
	if m.tones[0].on {
		t.Fatal("clicking M must mute tone 1")
	}
	if len(sent) != 1 || sent[0].key != "patch/temp/tone/1/switch" || sent[0].value != false {
		t.Fatalf("sends after M click = %+v, want switch=false", sent)
	}
}

// TestAppSendUpdatesScreenAndMixer verifies that a parameter write
// (e.g. from the mixer) is reflected in the patch editor widgets bound
// to the same key and in the mixer itself — the device does not echo
// local DT1 writes back.
func TestAppSendUpdatesScreenAndMixer(t *testing.T) {
	a := NewApp(nil)
	pe := a.screen.(*patchEditor)
	// tone switch: screen toggle + mixer M button
	a.send("patch/temp/tone/2/switch", false)
	if pe.toggles["patch/temp/tone/2/switch"].On() {
		t.Fatal("screen tone 2 switch should be off after send")
	}
	if a.mixer.tones[1].on || !a.mixer.tones[1].mute.lit {
		t.Fatal("mixer tone 2 should be muted (M lit) after send")
	}
	// efx output level: screen knob + mixer fader
	a.send("patch/temp/tone/2/efx/outputlevel", 42)
	if pe.knobs["patch/temp/tone/2/efx/outputlevel"].Value() != 42 {
		t.Fatalf("screen outputlevel knob = %d, want 42", pe.knobs["patch/temp/tone/2/efx/outputlevel"].Value())
	}
	if a.mixer.tones[1].level.Value() != 42 {
		t.Fatalf("mixer level fader = %d, want 42", a.mixer.tones[1].level.Value())
	}
	// tva pan: screen knob + mixer pan fader (signed UI units)
	a.send("patch/temp/tone/2/tva/pan", -10)
	if pe.knobs["patch/temp/tone/2/tva/pan"].Value() != -10 {
		t.Fatalf("screen pan knob = %d, want -10", pe.knobs["patch/temp/tone/2/tva/pan"].Value())
	}
	if a.mixer.tones[1].pan.Value() != -10 {
		t.Fatalf("mixer pan fader = %d, want -10", a.mixer.tones[1].pan.Value())
	}
	// master: screen knob + mixer master fader
	a.send("patch/temp/common/level", 100)
	if pe.knobs["patch/temp/common/level"].Value() != 100 {
		t.Fatalf("screen master level knob = %d, want 100", pe.knobs["patch/temp/common/level"].Value())
	}
	if a.mixer.masterLevel.Value() != 100 {
		t.Fatalf("mixer master fader = %d, want 100", a.mixer.masterLevel.Value())
	}
}

// TestMixerFaderMouseDrag drags the tone 1 level fader with the mouse:
// press near the top, move past the click slop (high value), move to the
// bottom (minimum), release. Since issue #46 a press alone no longer
// jumps the value — a click without drag opens the value editor instead.
func TestMixerFaderMouseDrag(t *testing.T) {
	th := widget.DefaultTheme()
	var sent []sentParam
	m := newTestMixer(&sent)
	r := new(input.Router)
	mixerFrame(r, m, &th, 900, 300)
	// tone 1 vertical fader: x = 9+(138-48)/2 = 54, y = 9+27+3 = 39,
	// size 48x84; groove spans local y = 3..81
	tm := time.Second
	// press near the top -> no jump yet (click would open the editor)
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(78, 43), PointerID: 1, Time: tm})
	mixerFrame(r, m, &th, 900, 300)
	if v := m.tones[0].level.Value(); v != 0 {
		t.Fatalf("after press: fader = %d, want 0 (no jump on press)", v)
	}
	// move past the click slop near the top -> high value
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(78, 50), PointerID: 1, Time: tm + time.Millisecond})
	mixerFrame(r, m, &th, 900, 300)
	if v := m.tones[0].level.Value(); v < 100 {
		t.Fatalf("after drag near top: fader = %d, want >= 100", v)
	}
	// drag to the bottom -> minimum
	r.Queue(pointer.Event{Kind: pointer.Move, Buttons: pointer.ButtonPrimary, Position: f32.Pt(78, 120), PointerID: 1, Time: tm + 2*time.Millisecond})
	mixerFrame(r, m, &th, 900, 300)
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(78, 120), PointerID: 1, Time: tm + 3*time.Millisecond})
	mixerFrame(r, m, &th, 900, 300)
	if v := m.tones[0].level.Value(); v != 0 {
		t.Fatalf("after drag to bottom: fader = %d, want 0", v)
	}
	if len(sent) != 2 || sent[0].key != "patch/temp/tone/1/efx/outputlevel" || sent[1].key != "patch/temp/tone/1/efx/outputlevel" {
		t.Fatalf("drag sends = %+v, want two outputlevel writes", sent)
	}
	if hi, ok := sent[0].value.(int); !ok || hi < 100 {
		t.Fatalf("first drag write = %v, want >= 100", sent[0].value)
	}
	if lo, ok := sent[1].value.(int); !ok || lo != 0 {
		t.Fatalf("second drag write = %v, want 0", sent[1].value)
	}
}
