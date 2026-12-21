package jv1080

import (
	"strings"
	"testing"
)

// testCfg is the expansion config used in tests: SR-JV80-12 in slot XP-C.
var testCfg = ExpansionConfig{BankExpC: "SR-JV80-12"}

func TestWaveSources(t *testing.T) {
	want := []struct {
		label string
		group int
		slot  int
	}{
		{"INT-A", 0, -1}, {"INT-B", 0, -1},
		{"EXP-A", 2, 0}, {"EXP-B", 2, 1}, {"EXP-C", 2, 2}, {"EXP-D", 2, 3},
	}
	if len(WaveSources) != 6 {
		t.Fatalf("WaveSources has %d entries, want 6", len(WaveSources))
	}
	for i, w := range want {
		s := WaveSources[i]
		if s.Label != w.label || s.Group != w.group || (w.group == 2 && s.Slot != w.slot) {
			t.Errorf("WaveSources[%d] = %+v, want label %q group %d slot %d", i, s, w.label, w.group, w.slot)
		}
	}
	// INT wave group IDs resolve without a config
	if idx := WaveSourceIndex(nil, 0, 1); idx != 0 {
		t.Errorf("WaveSourceIndex(nil,0,1) = %d, want 0 (INT-A)", idx)
	}
	if idx := WaveSourceIndex(nil, 0, 2); idx != 1 {
		t.Errorf("WaveSourceIndex(nil,0,2) = %d, want 1 (INT-B)", idx)
	}
	// EXP wire group ID = board number; the slot comes from the config:
	// SR-JV80-12 (=12) is configured in XP-C -> index 4 "EXP-C"
	if idx := WaveSourceIndex(testCfg, 2, 12); idx != 4 {
		t.Errorf("WaveSourceIndex(cfg,2,12) = %d, want 4 (EXP-C)", idx)
	}
	if idx := WaveSourceIndex(testCfg, 2, 5); idx != -1 { // SR-JV80-05 not configured
		t.Errorf("WaveSourceIndex(cfg,2,5) = %d, want -1", idx)
	}
	if idx := WaveSourceIndex(nil, 2, 12); idx != -1 { // no config: no slot mapping
		t.Errorf("WaveSourceIndex(nil,2,12) = %d, want -1", idx)
	}
	if idx := WaveSourceIndex(testCfg, 1, 0); idx != -1 { // PCM card is not selectable
		t.Errorf("WaveSourceIndex(cfg,1,0) = %d, want -1", idx)
	}
}

func TestDeviceWaveSource(t *testing.T) {
	if g, id := DeviceWaveSource(testCfg, 0); g != 0 || id != 1 {
		t.Errorf("DeviceWaveSource(cfg,0) = %d/%d, want 0/1 (INT-A)", g, id)
	}
	if g, id := DeviceWaveSource(testCfg, 1); g != 0 || id != 2 {
		t.Errorf("DeviceWaveSource(cfg,1) = %d/%d, want 0/2 (INT-B)", g, id)
	}
	// EXP-C slot sends the configured board's number, not the slot index
	if g, id := DeviceWaveSource(testCfg, 4); g != 2 || id != 12 {
		t.Errorf("DeviceWaveSource(cfg,4) = %d/%d, want 2/12 (EXP-C = SR-JV80-12)", g, id)
	}
	// unconfigured slot falls back to the slot index
	if g, id := DeviceWaveSource(testCfg, 2); g != 2 || id != 0 {
		t.Errorf("DeviceWaveSource(cfg,2) = %d/%d, want 2/0 (EXP-A unconfigured)", g, id)
	}
}

func TestWaveCount(t *testing.T) {
	if got := WaveCount(0, 1); got != 255 {
		t.Errorf("WaveCount(INT-A) = %d, want 255", got)
	}
	if got := WaveCount(0, 2); got != 193 {
		t.Errorf("WaveCount(INT-B) = %d, want 193", got)
	}
	if got := WaveCount(2, 12); got != 255 {
		t.Errorf("WaveCount(EXP, board 12) = %d, want 255", got)
	}
}

func TestWaveName(t *testing.T) {
	if name, ok := WaveName(0, 1, 1); !ok || name != "Ac Piano1 A" {
		t.Errorf("WaveName(INT-A, 1) = %q, %v; want \"Ac Piano1 A\", true", name, ok)
	}
	if name, ok := WaveName(0, 1, 255); !ok || name != "Vox Noise" {
		t.Errorf("WaveName(INT-A, 255) = %q, %v; want \"Vox Noise\", true", name, ok)
	}
	if name, ok := WaveName(0, 2, 193); !ok || name != "DC" {
		t.Errorf("WaveName(INT-B, 193) = %q, %v; want \"DC\", true", name, ok)
	}
	if _, ok := WaveName(0, 1, 256); ok {
		t.Errorf("WaveName(INT-A, 256) ok = true, want false")
	}
	if _, ok := WaveName(2, 42, 5); ok { // unknown board has no names
		t.Errorf("WaveName(EXP, board 42, 5) ok = true, want false")
	}
}

func TestExpansionWaveNames(t *testing.T) {
	// the wire group ID of an EXP tone is the board number: 12 = SR-JV80-12
	names := ExpansionWaveNames(12)
	if len(names) != 255 || names[0] != "Phrase MENU1" {
		t.Errorf("ExpansionWaveNames(12) = %d entries starting %q, want 255 starting \"Phrase MENU1\"", len(names), names[0])
	}
	if names := ExpansionWaveNames(42); names != nil { // unknown model
		t.Errorf("ExpansionWaveNames(42) = %v, want nil", names)
	}
	if name, ok := WaveName(2, 12, 1); !ok || name != "Phrase MENU1" {
		t.Errorf("WaveName(EXP, 12, 1) = %q, %v; want \"Phrase MENU1\", true", name, ok)
	}
	if name, ok := WaveName(2, 12, 152); !ok || name != "Hip Kick" {
		t.Errorf("WaveName(EXP, 12, 152) = %q, %v; want \"Hip Kick\", true", name, ok)
	}
	if name, ok := WaveName(2, 12, 255); !ok || name != "TR727Quijada" {
		t.Errorf("WaveName(EXP, 12, 255) = %q, %v; want \"TR727Quijada\", true", name, ok)
	}
	opts := WaveOptions(2, 12)
	if len(opts) != 255 || opts[0] != "001 Phrase MENU1" || opts[254] != "255 TR727Quijada" {
		t.Errorf("WaveOptions(EXP, 12) = %d entries %q..%q, want 255 \"001 Phrase MENU1\"..\"255 TR727Quijada\"", len(opts), opts[0], opts[254])
	}
	// unknown board: number-only options
	if exp := WaveOptions(2, 42); len(exp) != 255 || exp[0] != "001" {
		t.Errorf("WaveOptions(EXP, 42) = %d entries starting %q, want 255 starting \"001\"", len(exp), exp[0])
	}
}

func TestWaveOptions(t *testing.T) {
	opts := WaveOptions(0, 1)
	if len(opts) != 255 {
		t.Fatalf("WaveOptions(INT-A) has %d entries, want 255", len(opts))
	}
	if opts[0] != "001 Ac Piano1 A" {
		t.Errorf("opts[0] = %q, want \"001 Ac Piano1 A\"", opts[0])
	}
	if opts[254] != "255 Vox Noise" {
		t.Errorf("opts[254] = %q, want \"255 Vox Noise\"", opts[254])
	}
	for _, o := range opts {
		if !strings.HasPrefix(o, "0") && !strings.HasPrefix(o, "1") && !strings.HasPrefix(o, "2") {
			t.Errorf("option %q does not start with a zero-padded number", o)
		}
	}
}
