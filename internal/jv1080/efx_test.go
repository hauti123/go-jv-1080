package jv1080

import (
	"reflect"
	"testing"
)

func TestEFXTypes(t *testing.T) {
	if len(EFXTypes) != EFXTypeCount || EFXTypeCount != 40 {
		t.Fatalf("EFXTypes len = %d, EFXTypeCount = %d, want 40/40", len(EFXTypes), EFXTypeCount)
	}
	if EFXTypes[0] != "STEREO-EQ" || EFXTypes[1] != "OVERDRIVE" || EFXTypes[39] != "CHORUS/FLANGER" {
		t.Errorf("boundary names wrong: %q %q %q", EFXTypes[0], EFXTypes[1], EFXTypes[39])
	}
	// clamped access
	if EFXTypeName(-5) != EFXTypes[0] || EFXTypeName(99) != EFXTypes[39] {
		t.Errorf("EFXTypeName clamping broken: %q %q", EFXTypeName(-5), EFXTypeName(99))
	}
}

func TestEFXParamNames(t *testing.T) {
	// type 0 STEREO-EQ: 11 used params
	names := EFXParamNames(0)
	if names[0] != "LOW FREQ" || names[10] != "LEVEL" || names[11] != "" {
		t.Errorf("STEREO-EQ params = %q..%q, last %q", names[0], names[10], names[11])
	}
	// type 17 MODULATION-DELAY uses all 12
	names = EFXParamNames(17)
	for i, n := range names {
		if n == "" {
			t.Errorf("MODULATION-DELAY PRM%d empty, want all 12 used", i+1)
		}
	}
	if names[11] != "LEVEL" {
		t.Errorf("MODULATION-DELAY PRM12 = %q, want LEVEL", names[11])
	}
	// referred combined types match their base types: 28 = 25, 37 = 34, 39 = 36
	if EFXParamNames(28) != EFXParamNames(25) {
		t.Errorf("DISTORTION->CHORUS params differ from OVERDRIVE->CHORUS")
	}
	if EFXParamNames(37) != EFXParamNames(34) {
		t.Errorf("CHORUS/DELAY params differ from CHORUS->DELAY")
	}
	if EFXParamNames(39) != EFXParamNames(36) {
		t.Errorf("CHORUS/FLANGER params differ from CHORUS->FLANGER")
	}
	// clamping
	if EFXParamNames(99) != EFXParamNames(39) {
		t.Errorf("EFXParamNames(99) not clamped to type 39")
	}
}

// TestEFXParamSpecs pins the per-type parameter specs transcribed from
// doc/efx-effect-guide.md: names, kinds, enum options and the EFX Control
// Source ("*") flags.
func TestEFXParamSpecs(t *testing.T) {
	// STEREO-EQ: discrete EQ params, LEVEL controllable
	specs := EFXParamSpecs(0)
	if specs[0].Name != "LOW FREQ" || specs[0].Kind != EFXEnum || len(specs[0].Options) != 2 {
		t.Errorf("STEREO-EQ PRM1 = %+v", specs[0])
	}
	if specs[1].Kind != EFXGainDB || specs[1].Name != "LOW GAIN" {
		t.Errorf("STEREO-EQ PRM2 = %+v, want LOW GAIN/EFXGainDB", specs[1])
	}
	if specs[5].Kind != EFXEnum || specs[5].Options[4] != "9.0" {
		t.Errorf("STEREO-EQ PRM6 (P1 Q) = %+v", specs[5])
	}
	if !specs[10].Controllable || specs[10].Name != "LEVEL" {
		t.Errorf("STEREO-EQ PRM11 = %+v, want LEVEL controllable (*)", specs[10])
	}
	if specs[11].Name != "" {
		t.Errorf("STEREO-EQ PRM12 = %+v, want unused", specs[11])
	}
	// OVERDRIVE: *DRIVE, *PAN, AMP TYPE enum
	specs = EFXParamSpecs(1)
	if specs[0].Name != "DRIVE" || !specs[0].Controllable || specs[0].Kind != EFXRaw {
		t.Errorf("OVERDRIVE PRM1 = %+v, want DRIVE raw *", specs[0])
	}
	if specs[4].Kind != EFXEnum || len(specs[4].Options) != 4 || specs[4].Options[3] != "3-STACK" {
		t.Errorf("OVERDRIVE PRM5 (AMP TYPE) = %+v", specs[4])
	}
	if specs[5].Kind != EFXPan || !specs[5].Controllable {
		t.Errorf("OVERDRIVE PRM6 (PAN) = %+v, want EFXPan *", specs[5])
	}
	// PHASER: *MANUAL (stepped Hz), *RATE, plain PAN (no asterisk)
	specs = EFXParamSpecs(3)
	if specs[0].Kind != EFXManualHz || !specs[0].Controllable {
		t.Errorf("PHASER PRM1 = %+v, want EFXManualHz *", specs[0])
	}
	if specs[1].Kind != EFXRateHz || !specs[1].Controllable {
		t.Errorf("PHASER PRM2 = %+v, want EFXRateHz *", specs[1])
	}
	if specs[5].Kind != EFXPan || specs[5].Controllable {
		t.Errorf("PHASER PRM6 (PAN) = %+v, want EFXPan without *", specs[5])
	}
	// STEREO-FLANGER: *FBK feedback, FILTER enum OFF/LPF/HPF
	specs = EFXParamSpecs(14)
	if specs[3].Kind != EFXFeedback || !specs[3].Controllable {
		t.Errorf("STEREO-FLANGER PRM4 (FBK) = %+v, want EFXFeedback *", specs[3])
	}
	if specs[5].Kind != EFXEnum || specs[5].Options[0] != "OFF" {
		t.Errorf("STEREO-FLANGER PRM6 (FILTER) = %+v", specs[5])
	}
	// STEREO-DELAY: MODE first, PHASE L/R enums, HF DAMP with BYPASS
	specs = EFXParamSpecs(16)
	if specs[0].Name != "MODE" || specs[0].Options[1] != "CROSS" {
		t.Errorf("STEREO-DELAY PRM1 = %+v, want MODE NORMAL/CROSS", specs[0])
	}
	if specs[3].Name != "PHASE L" || specs[3].Options[1] != "INVERSE" {
		t.Errorf("STEREO-DELAY PRM4 = %+v, want PHASE L NORMAL/INVERSE", specs[3])
	}
	if specs[6].Name != "HF DAMP" || len(specs[6].Options) != 18 || specs[6].Options[17] != "BYPASS" {
		t.Errorf("STEREO-DELAY PRM7 (HF DAMP) = %+v", specs[6])
	}
	// 2VOICE-PITCH-SHIFTER: 12 used, FINE B present, *COARSE A/B
	specs = EFXParamSpecs(21)
	for i, s := range specs {
		if s.Name == "" {
			t.Errorf("2VOICE-PITCH-SHIFTER PRM%d empty, want all 12 used", i+1)
		}
	}
	if specs[5].Name != "FINE B" || specs[5].Kind != EFXFINE {
		t.Errorf("2VOICE PRM6 = %+v, want FINE B/EFXFINE", specs[5])
	}
	if specs[0].Kind != EFXCoarse || !specs[0].Controllable || specs[4].Kind != EFXCoarse || !specs[4].Controllable {
		t.Errorf("2VOICE COARSE A/B = %+v / %+v, want EFXCoarse *", specs[0], specs[4])
	}
	if specs[9].Kind != EFXLvlBalance {
		t.Errorf("2VOICE PRM10 (LVL BAL) = %+v, want EFXLvlBalance", specs[9])
	}
	// REVERB: TYPE enum with 6 reverbs, *TIME, *BALANCE
	specs = EFXParamSpecs(23)
	if len(specs[0].Options) != 6 || specs[0].Options[5] != "HALL2" {
		t.Errorf("REVERB PRM1 (TYPE) options = %v", specs[0].Options)
	}
	if specs[2].Name != "TIME" || !specs[2].Controllable {
		t.Errorf("REVERB PRM3 = %+v, want TIME *", specs[2])
	}
	if specs[6].Kind != EFXBalance || !specs[6].Controllable {
		t.Errorf("REVERB PRM7 = %+v, want EFXBalance *", specs[6])
	}
	// combined types share the full spec layout of their base type
	for base, derived := range map[int][]int{1: {2}, 25: {28}, 26: {29}, 27: {30}, 34: {37}, 35: {38}, 36: {39}} {
		for _, d := range derived {
			if !reflect.DeepEqual(EFXParamSpecs(d), EFXParamSpecs(base)) {
				t.Errorf("type %d specs differ from base type %d", d, base)
			}
		}
	}
	// clamping
	if !reflect.DeepEqual(EFXParamSpecs(99), EFXParamSpecs(39)) {
		t.Errorf("EFXParamSpecs(99) not clamped to type 39")
	}
	// SPECTRUM bands: 8 gain params at the fixed band frequencies
	specs = EFXParamSpecs(4)
	for i := 0; i < 8; i++ {
		if specs[i].Kind != EFXGainDB {
			t.Errorf("SPECTRUM PRM%d kind = %d, want EFXGainDB", i+1, specs[i].Kind)
		}
	}
	if len(SpectrumBandFreqs) != 8 || SpectrumBandFreqs[0] != 250 || SpectrumBandFreqs[3] != 1250 || SpectrumBandFreqs[7] != 8000 {
		t.Errorf("SpectrumBandFreqs = %v", SpectrumBandFreqs)
	}
	if len(EFXOutNames) != 3 || EFXOutNames[0] != "MIX" || EFXOutNames[1] != "OUT1" || EFXOutNames[2] != "OUT2" {
		t.Errorf("EFXOutNames = %v, want [MIX OUT1 OUT2]", EFXOutNames)
	}
}

// TestEFXParamSpecRanges pins the wire/UI ranges and the UI<->wire
// transforms of the signed kinds (pan, feedback, deviation, pitch).
func TestEFXParamSpecRanges(t *testing.T) {
	cases := []struct {
		kind                  EFXParamKind
		wmin, wmax            int
		umin, umax            int
		toWire, fromWire      int // sample UI value and expected wire value
	}{
		{EFXRaw, 0, 127, 0, 127, 42, 42},
		{EFXGainDB, 0, 30, 0, 30, 18, 18},
		{EFXPan, 0, 127, -64, 63, 0, 64},
		{EFXFeedback, 0, 98, -49, 49, 0, 49},
		{EFXDev, 0, 40, -20, 20, -20, 0},
		{EFXCoarse, 0, 36, -24, 12, -24, 0},
		{EFXFINE, 0, 100, -50, 50, 50, 100},
		{EFXBalance, 0, 100, 0, 100, 100, 100},
		{EFXRateHz, 0, 125, 0, 125, 125, 125},
		{EFXPreDelay, 0, 125, 0, 125, 125, 125},
		{EFXDelay500, 0, 126, 0, 126, 126, 126},
		{EFXDelay1000, 0, 115, 0, 115, 115, 115},
		{EFXPhase, 0, 90, 0, 90, 90, 90},
		{EFXGateTime, 0, 127, 0, 127, 127, 127},
	}
	for _, c := range cases {
		s := EFXParamSpec{Kind: c.kind}
		if wmin, wmax := s.WireRange(); wmin != c.wmin || wmax != c.wmax {
			t.Errorf("kind %d WireRange = %d..%d, want %d..%d", c.kind, wmin, wmax, c.wmin, c.wmax)
		}
		if umin, umax := s.UIRange(); umin != c.umin || umax != c.umax {
			t.Errorf("kind %d UIRange = %d..%d, want %d..%d", c.kind, umin, umax, c.umin, c.umax)
		}
		if w := s.ToWire(c.toWire); w != c.fromWire {
			t.Errorf("kind %d ToWire(%d) = %d, want %d", c.kind, c.toWire, w, c.fromWire)
		}
		if ui := s.FromWire(c.fromWire); ui != c.toWire {
			t.Errorf("kind %d FromWire(%d) = %d, want %d", c.kind, c.fromWire, ui, c.toWire)
		}
	}
	// pan extremes: L64 = wire 0, R63 = wire 127
	pan := EFXParamSpec{Kind: EFXPan}
	if pan.ToWire(-64) != 0 || pan.ToWire(63) != 127 || pan.FromWire(0) != -64 || pan.FromWire(127) != 63 {
		t.Errorf("pan wire mapping broken: %d %d %d %d", pan.ToWire(-64), pan.ToWire(63), pan.FromWire(0), pan.FromWire(127))
	}
	// enum wire range follows the option count
	en := EFXParamSpec{Kind: EFXEnum, Options: []string{"A", "B", "C"}}
	if wmin, wmax := en.WireRange(); wmin != 0 || wmax != 2 {
		t.Errorf("enum WireRange = %d..%d, want 0..2", wmin, wmax)
	}
}

// TestEFXParamSpecFormat pins the display formats of the EFX parameter
// kinds, including the stepped time/rate tables of the manual.
func TestEFXParamSpecFormat(t *testing.T) {
	cases := []struct {
		spec EFXParamSpec
		ui   int
		want string
	}{
		{EFXParamSpec{Kind: EFXRaw}, 42, "42"},
		{EFXParamSpec{Kind: EFXGainDB}, 18, "+3"},
		{EFXParamSpec{Kind: EFXGainDB}, 15, "0"},
		{EFXParamSpec{Kind: EFXGainDB}, 0, "-15"},
		{EFXParamSpec{Kind: EFXPan}, -64, "L64"},
		{EFXParamSpec{Kind: EFXPan}, 0, "C"},
		{EFXParamSpec{Kind: EFXPan}, 63, "R63"},
		{EFXParamSpec{Kind: EFXFeedback}, 49, "+98%"},
		{EFXParamSpec{Kind: EFXFeedback}, 0, "0%"},
		{EFXParamSpec{Kind: EFXFeedback}, -49, "-98%"},
		{EFXParamSpec{Kind: EFXDev}, -20, "-20"},
		{EFXParamSpec{Kind: EFXCoarse}, 12, "+12"},
		{EFXParamSpec{Kind: EFXCoarse}, -24, "-24"},
		{EFXParamSpec{Kind: EFXFINE}, 50, "+100"},
		{EFXParamSpec{Kind: EFXFINE}, -25, "-50"},
		{EFXParamSpec{Kind: EFXBalance}, 0, "D100:0E"},
		{EFXParamSpec{Kind: EFXBalance}, 50, "D50:50E"},
		{EFXParamSpec{Kind: EFXBalance}, 100, "D0:100E"},
		{EFXParamSpec{Kind: EFXLvlBalance}, 100, "A0:100B"},
		{EFXParamSpec{Kind: EFXRateHz}, 0, "0.05"},
		{EFXParamSpec{Kind: EFXRateHz}, 29, "1.5"}, // 0.05*30 has float artifacts, cut to 2 decimals
		{EFXParamSpec{Kind: EFXRateHz}, 98, "4.95"},
		{EFXParamSpec{Kind: EFXPreDelay}, 3, "0.3"}, // 0.1*3 = 0.30000000000000004, cut
		{EFXParamSpec{Kind: EFXDelay500}, 3, "0.3"},
		{EFXParamSpec{Kind: EFXRateHz}, 99, "5"},
		{EFXParamSpec{Kind: EFXRateHz}, 118, "6.9"},
		{EFXParamSpec{Kind: EFXRateHz}, 119, "7"},
		{EFXParamSpec{Kind: EFXRateHz}, 125, "10"},
		{EFXParamSpec{Kind: EFXManualHz}, 0, "100"},
		{EFXParamSpec{Kind: EFXManualHz}, 19, "290"},
		{EFXParamSpec{Kind: EFXManualHz}, 20, "300"},
		{EFXParamSpec{Kind: EFXManualHz}, 54, "980"},
		{EFXParamSpec{Kind: EFXManualHz}, 55, "1000"},
		{EFXParamSpec{Kind: EFXManualHz}, 125, "8000"},
		{EFXParamSpec{Kind: EFXPreDelay}, 0, "0"},
		{EFXParamSpec{Kind: EFXPreDelay}, 1, "0.1"},
		{EFXParamSpec{Kind: EFXPreDelay}, 49, "4.9"},
		{EFXParamSpec{Kind: EFXPreDelay}, 50, "5"},
		{EFXParamSpec{Kind: EFXPreDelay}, 59, "9.5"},
		{EFXParamSpec{Kind: EFXPreDelay}, 60, "10"},
		{EFXParamSpec{Kind: EFXPreDelay}, 99, "49"},
		{EFXParamSpec{Kind: EFXPreDelay}, 100, "50"},
		{EFXParamSpec{Kind: EFXPreDelay}, 125, "100"},
		{EFXParamSpec{Kind: EFXDelay500}, 89, "39"},
		{EFXParamSpec{Kind: EFXDelay500}, 90, "40"},
		{EFXParamSpec{Kind: EFXDelay500}, 115, "290"},
		{EFXParamSpec{Kind: EFXDelay500}, 116, "300"},
		{EFXParamSpec{Kind: EFXDelay500}, 126, "500"},
		{EFXParamSpec{Kind: EFXDelay1000}, 0, "200"},
		{EFXParamSpec{Kind: EFXDelay1000}, 69, "545"},
		{EFXParamSpec{Kind: EFXDelay1000}, 70, "550"},
		{EFXParamSpec{Kind: EFXDelay1000}, 115, "1000"},
		{EFXParamSpec{Kind: EFXPhase}, 0, "0"},
		{EFXParamSpec{Kind: EFXPhase}, 90, "180"},
		{EFXParamSpec{Kind: EFXGateTime}, 0, "5"},
		{EFXParamSpec{Kind: EFXGateTime}, 127, "500"},
		{EFXParamSpec{Kind: EFXEnum, Options: []string{"OFF", "LPF", "HPF"}}, 2, "HPF"},
	}
	for _, c := range cases {
		if got := c.spec.Format(c.ui); got != c.want {
			t.Errorf("Format(kind %d, %d) = %q, want %q", c.spec.Kind, c.ui, got, c.want)
		}
	}
}

// TestEFXCtrlTargets pins the EFXCTRL1/2 -> PRM mapping from the ctrl-src
// chapter at the end of doc/efx-effect-guide.md.
func TestEFXCtrlTargets(t *testing.T) {
	cases := []struct {
		efxType    int
		ctrl1, ctrl2 int // want PRM numbers, 0 = none
	}{
		{0, 11, 0},   // STEREO-EQ: Level, ---
		{1, 1, 6},    // OVERDRIVE: Drive, Pan
		{3, 1, 2},    // PHASER: Manual, Rate
		{6, 5, 3},    // AUTO-WAH: Rate, Manual
		{15, 5, 4},   // STEP-FLANGER: StpRate, Fbk
		{16, 6, 10},  // STEREO-DELAY: Fbk, Balance
		{21, 1, 5},   // 2VOICE-PITCH-SHIFTER: CoarseA, CoarseB
		{24, 6, 7},   // GATE-REVERB: Balance, Level
		{34, 4, 8},   // CHORUS->DELAY: Cho Bal, Dly Bal
		{39, 4, 9},   // CHORUS/FLANGER: Cho Bal, Flg Bal
	}
	for _, c := range cases {
		if got := EFXCtrlTarget(c.efxType, 1); got != c.ctrl1 {
			t.Errorf("EFXCtrlTarget(%d, 1) = %d, want %d", c.efxType, got, c.ctrl1)
		}
		if got := EFXCtrlTarget(c.efxType, 2); got != c.ctrl2 {
			t.Errorf("EFXCtrlTarget(%d, 2) = %d, want %d", c.efxType, got, c.ctrl2)
		}
		// the target must be a used PRM slot of the type (except 0 = none)
		if c.ctrl1 != 0 && EFXParamSpecs(c.efxType)[c.ctrl1-1].Name == "" {
			t.Errorf("type %d ctrl1 targets empty PRM%d", c.efxType, c.ctrl1)
		}
		if c.ctrl2 != 0 && EFXParamSpecs(c.efxType)[c.ctrl2-1].Name == "" {
			t.Errorf("type %d ctrl2 targets empty PRM%d", c.efxType, c.ctrl2)
		}
	}
	// names and clamping
	if got := EFXCtrlTargetName(1, 1); got != "DRIVE" {
		t.Errorf("EFXCtrlTargetName(1,1) = %q, want DRIVE", got)
	}
	if got := EFXCtrlTargetName(1, 2); got != "PAN" {
		t.Errorf("EFXCtrlTargetName(1,2) = %q, want PAN", got)
	}
	if got := EFXCtrlTargetName(0, 2); got != "-" {
		t.Errorf("EFXCtrlTargetName(0,2) = %q, want - (STEREO-EQ has no CTRL2 target)", got)
	}
	if EFXCtrlTarget(99, 1) != EFXCtrlTarget(39, 1) || EFXCtrlTarget(-1, 2) != EFXCtrlTarget(0, 2) {
		t.Errorf("EFXCtrlTarget clamping broken")
	}
}

// TestValueNames pins the known value-name lists attached to parameters
// (doc/jv-1080-midi.md address maps), incl. the tone/0 template lookup.
func TestValueNames(t *testing.T) {
	cases := []struct {
		key   string
		n     int    // want len(Names)
		first string // want Names[0]
		last  string // want Names[len-1]
	}{
		{"patch/temp/common/reverbtype", 8, "ROOM1", "PAN-DLY"},
		{"patch/temp/common/hfdamp", 18, "200", "BYPASS"},
		{"patch/temp/common/chorusout", 3, "MIX", "MIX+REV"},
		{"patch/temp/common/stretch", 4, "OFF", "3"},
		{"patch/temp/common/priority", 2, "LAST", "LOUDEST"},
		{"patch/temp/common/struct12", 10, "1", "10"},
		{"patch/temp/tone/1/gain", 4, "-6", "+12"},
		{"patch/temp/tone/2/fxmdepth", 16, "1", "16"},
		{"patch/temp/tone/3/delaymode", 7, "NORMAL", "KEY-OFF-DECAY"},
		{"patch/temp/tone/4/rxpan", 3, "OFF", "KEY-ON"},
		{"patch/temp/tone/1/keylower", 128, "C-1", "G9"},
		{"patch/temp/tone/1/ctrl1/dst1", 19, "OFF", "L2R"},
		{"patch/temp/tone/2/ctrl3/dst4", 19, "OFF", "L2R"},
		{"patch/temp/tone/1/lfo1/wave", 8, "TRI", "CHS"},
		{"patch/temp/tone/4/lfo2/sync", 3, "OFF", "TAP"},
		{"patch/temp/tone/2/tvf/filtertype", 5, "OFF", "PKG"},
		{"patch/temp/tone/3/tva/biasdir", 4, "LOWER", "ALL"},
		{"patch/temp/tone/1/tva/biaspoint", 128, "C-1", "G9"},
		{"patch/temp/tone/2/efx/output", 4, "MIX", "OUTPUT2"},
		{"patch/temp/common/level", 0, "", ""}, // no names
	}
	for _, c := range cases {
		p, err := ResolveParam(c.key)
		if err != nil {
			t.Errorf("ResolveParam(%q): %v", c.key, err)
			continue
		}
		if len(p.Names) != c.n {
			t.Errorf("%q: len(Names) = %d, want %d", c.key, len(p.Names), c.n)
			continue
		}
		if c.n > 0 && (p.Names[0] != c.first || p.Names[c.n-1] != c.last) {
			t.Errorf("%q: Names = %q..%q, want %q..%q", c.key, p.Names[0], p.Names[c.n-1], c.first, c.last)
		}
	}
}

// TestStereoEQTables pins the STEREO-EQ discrete value tables and the
// display helpers (gain dB, Q names, freq names).
func TestStereoEQTables(t *testing.T) {
	if len(EQLowFreqs) != 2 || EQLowFreqs[0] != 200 || EQLowFreqs[1] != 400 {
		t.Errorf("EQLowFreqs = %v", EQLowFreqs)
	}
	if len(EQHighFreqs) != 2 || EQHighFreqs[0] != 4000 || EQHighFreqs[1] != 8000 {
		t.Errorf("EQHighFreqs = %v", EQHighFreqs)
	}
	if len(EQPeakingFreqs) != 17 || EQPeakingFreqs[0] != 200 || EQPeakingFreqs[16] != 8000 {
		t.Errorf("EQPeakingFreqs = %v", EQPeakingFreqs)
	}
	if len(EQQFactors) != 5 || EQQFactors[0] != 0.5 || EQQFactors[4] != 9.0 {
		t.Errorf("EQQFactors = %v", EQQFactors)
	}
	if EQGainDB(0) != -15 || EQGainDB(15) != 0 || EQGainDB(30) != 15 {
		t.Errorf("EQGainDB = %d/%d/%d, want -15/0/15", EQGainDB(0), EQGainDB(15), EQGainDB(30))
	}
	if EQGainDBString(18) != "+3" || EQGainDBString(15) != "0" || EQGainDBString(2) != "-13" {
		t.Errorf("EQGainDBString = %q/%q/%q", EQGainDBString(18), EQGainDBString(15), EQGainDBString(2))
	}
	if EQQName(0) != "0.5" || EQQName(4) != "9.0" || EQQName(99) != "9.0" {
		t.Errorf("EQQName = %q/%q/%q", EQQName(0), EQQName(4), EQQName(99))
	}
	if got := EQFreqName(EQPeakingFreqs[:], 8); got != "1250" {
		t.Errorf("EQFreqName(P, 8) = %q, want 1250", got)
	}
	if got := EQFreqName(EQLowFreqs[:], 1); got != "400" {
		t.Errorf("EQFreqName(LOW, 1) = %q, want 400", got)
	}
}
