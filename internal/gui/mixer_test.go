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
	mixerFrame(r, m, &th, 400, 100)
}

func TestMixerMButtonClick(t *testing.T) {
	th := widget.DefaultTheme()
	var sent []sentParam
	m := newTestMixer(&sent)
	r := new(input.Router)
	mixerFrame(r, m, &th, 400, 100)
	// tone 1 strip starts at x=3 (pad), M button at bx=3+(46-30)/2=11,
	// by = 3+9+1+28+2+9+2 = 54, size 14 -> click its center (18, 61)
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(18, 61), PointerID: 1, Time: tm})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(18, 61), PointerID: 1, Time: tm + time.Millisecond})
	mixerFrame(r, m, &th, 400, 100)
	if m.tones[0].on {
		t.Fatal("clicking M must mute tone 1")
	}
	if len(sent) != 1 || sent[0].key != "patch/temp/tone/1/switch" || sent[0].value != false {
		t.Fatalf("sends after M click = %+v, want switch=false", sent)
	}
}

func TestMixerFaderDragSends(t *testing.T) {
	th := widget.DefaultTheme()
	var sent []sentParam
	m := newTestMixer(&sent)
	r := new(input.Router)
	mixerFrame(r, m, &th, 400, 100)
	// tone 1 vertical fader: x = 3+(46-16)/2 = 18, y = 3+9+1 = 13, h = 28
	// press near the top -> high value
	tm := time.Second
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(26, 15), PointerID: 1, Time: tm})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(26, 15), PointerID: 1, Time: tm + time.Millisecond})
	mixerFrame(r, m, &th, 400, 100)
	if len(sent) == 0 || sent[0].key != "patch/temp/tone/1/efx/outputlevel" {
		t.Fatalf("fader drag sends = %+v, want outputlevel write", sent)
	}
	if v := m.tones[0].level.Value(); v < 100 {
		t.Fatalf("fader near top = %d, want >= 100", v)
	}
}
