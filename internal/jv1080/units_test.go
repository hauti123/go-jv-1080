package jv1080

import "testing"

// TestParamUnits checks that the parameters with a documented unit
// (doc/param-units.md) resolve to that unit, and that parameters without a
// known unit resolve to "".
func TestParamUnits(t *testing.T) {
	cases := []struct {
		key  string
		unit string
	}{
		{"patch/temp/common/tempo", "bpm"},
		{"patch/temp/common/bendup", "st"},
		{"patch/temp/common/benddown", "st"},
		{"patch/temp/common/octave", "oct"},
		{"patch/temp/common/hfdamp", "Hz"},
		{"patch/temp/common/booster12", "dB"},
		{"patch/temp/common/booster34", "dB"},
		{"patch/temp/tone/1/gain", "dB"},
		{"patch/temp/tone/3/gain", "dB"}, // tone template applies to all tones
		{"patch/temp/tone/1/pitch/coarse", "st"},
		{"patch/temp/tone/4/pitch/fine", "cent"},
		{"patch/temp/tone/2/pitch/random", "cent"},
		{"patch/temp/tone/1/pitch/velsense", "%"},
		{"patch/temp/tone/1/tvf/velres", "%"},
		{"patch/temp/tone/1/tvf/velsens", "%"},
		{"patch/temp/tone/1/tva/envvel", "%"},
		// no unit known / not applicable
		{"patch/temp/common/level", ""},
		{"patch/temp/common/pan", ""},
		{"patch/temp/common/efxhold", ""},
		{"patch/temp/tone/1/switch", ""},
		{"patch/temp/tone/1/keylower", ""},
		{"patch/temp/tone/1/tva/pan", ""},
		{"patch/temp/tone/1/tvf/cutoff", ""},  // unit not documented
		{"patch/temp/tone/1/pitch/t1", ""},    // env time, unit not documented
		{"patch/temp/tone/1/lfo1/rate", ""},   // rate, unit not documented
		{"patch/temp/common/efxprm1", ""},     // unit depends on EFX type, not on the key
	}
	for _, c := range cases {
		p, err := ResolveParam(c.key)
		if err != nil {
			t.Errorf("ResolveParam(%q): %v", c.key, err)
			continue
		}
		if p.Unit != c.unit {
			t.Errorf("%s: unit = %q, want %q", c.key, p.Unit, c.unit)
		}
	}
}

// TestEFXParamKindUnits checks the per-EFX-type units of the EFX parameter
// slots (see EFXParamKind and doc/param-units.md).
func TestEFXParamKindUnits(t *testing.T) {
	cases := []struct {
		kind EFXParamKind
		unit string
	}{
		{EFXGainDB, "dB"},
		{EFXFeedback, "%"},
		{EFXCoarse, "st"},
		{EFXFINE, "cent"},
		{EFXRateHz, "Hz"},
		{EFXManualHz, "Hz"},
		{EFXPreDelay, "ms"},
		{EFXDelay500, "ms"},
		{EFXDelay1000, "ms"},
		{EFXGateTime, "ms"},
		{EFXPhase, "deg"},
		{EFXRaw, ""},
		{EFXPan, ""},
		{EFXDev, ""},
		{EFXBalance, ""},
		{EFXLvlBalance, ""},
		{EFXEnum, ""},
	}
	for _, c := range cases {
		if u := c.kind.Unit(); u != c.unit {
			t.Errorf("EFXParamKind(%d).Unit() = %q, want %q", int(c.kind), u, c.unit)
		}
		if u := (EFXParamSpec{Kind: c.kind}).Unit(); u != c.unit {
			t.Errorf("EFXParamSpec{Kind: %d}.Unit() = %q, want %q", int(c.kind), u, c.unit)
		}
	}
}
