package jv1080

import (
	"fmt"
	"math"
	"strconv"
)

// STEREO-EQ (EFX type 0, wire value 0) parameter value tables. The EFX
// parameter bytes are 0-127 on the wire, but the STEREO-EQ uses only the
// following discrete ranges (confirmed against the device display):
//
//   - Low Freq:  wire 0-1   -> 200, 400 Hz
//   - High Freq: wire 0-1   -> 4000, 8000 Hz
//   - P1/P2 Freq: wire 0-16 -> 200 .. 8000 Hz (see EQPeakingFreqs)
//   - P1/P2 Q:   wire 0-4   -> 0.5, 1.0, 2.0, 4.0, 9.0
//   - gains (Low/High/P1/P2 Gain): wire 0-30 -> -15 .. +15 dB, 15 = 0 dB
var (
	// EQLowFreqs are the Low Freq display values (Hz) for wire values 0-1.
	EQLowFreqs = [2]float64{200, 400}
	// EQHighFreqs are the High Freq display values (Hz) for wire values 0-1.
	EQHighFreqs = [2]float64{4000, 8000}
	// EQPeakingFreqs are the P1/P2 Freq display values (Hz) for wire 0-16.
	EQPeakingFreqs = [17]float64{200, 250, 315, 400, 500, 630, 800, 1000, 1250, 1600, 2000, 2500, 3150, 4000, 5000, 6300, 8000}
	// EQQFactors are the P1/P2 Q factors for wire values 0-4.
	EQQFactors = [5]float64{0.5, 1.0, 2.0, 4.0, 9.0}
	// EQQNames are the Q display names for wire values 0-4.
	EQQNames = [5]string{"0.5", "1.0", "2.0", "4.0", "9.0"}
)

// STEREO-EQ gain wire range: 0-30 maps to -15..+15 dB with 15 = 0 dB.
const (
	EQGainWireMin = 0
	EQGainWireMax = 30
	EQGainZero    = 15 // wire value of 0 dB
)

// EQGainDB converts a STEREO-EQ gain wire value (0-30) to dB (-15..+15).
func EQGainDB(wire int) int {
	if wire < EQGainWireMin {
		wire = EQGainWireMin
	}
	if wire > EQGainWireMax {
		wire = EQGainWireMax
	}
	return wire - EQGainZero
}

// EQGainDBString renders a gain wire value as a signed dB string ("+3",
// "0", "-15").
func EQGainDBString(wire int) string {
	db := EQGainDB(wire)
	if db == 0 {
		return "0"
	}
	return fmt.Sprintf("%+d", db)
}

// EQQName returns the Q display name for a wire value (0-4).
func EQQName(wire int) string {
	if wire < 0 {
		wire = 0
	}
	if wire >= len(EQQNames) {
		wire = len(EQQNames) - 1
	}
	return EQQNames[wire]
}

// EQFreqName returns the frequency display name (Hz, no unit) for a wire
// value indexing into freqs (e.g. EQPeakingFreqs).
func EQFreqName(freqs []float64, wire int) string {
	if wire < 0 {
		wire = 0
	}
	if wire >= len(freqs) {
		wire = len(freqs) - 1
	}
	return strconv.FormatFloat(freqs[wire], 'g', -1, 64)
}

// EFX effect type names of the JV-1080, transcribed from the owner's
// manual (JV-1080_OM.pdf), Chapter 5 "Multi-Effector EFX" effect type
// list (p. 83): the manual numbers the types 1-40, the wire value
// (patch common offset 0x0C) is 0-39, so index i here = manual type
// i+1 = wire value i.
var EFXTypes = [40]string{
	"STEREO-EQ",
	"OVERDRIVE",
	"DISTORTION",
	"PHASER",
	"SPECTRUM",
	"ENHANCER",
	"AUTO-WAH",
	"ROTARY",
	"COMPRESSOR",
	"LIMITER",
	"HEXA-CHORUS",
	"TREMOLO-CHORUS",
	"SPACE-D",
	"STEREO-CHORUS",
	"STEREO-FLANGER",
	"STEP-FLANGER",
	"STEREO-DELAY",
	"MODULATION-DELAY",
	"TRIPLE-TAP-DELAY",
	"QUADRUPLE-TAP-DELAY",
	"TIME-CONTROL-DELAY",
	"2VOICE-PITCH-SHIFTER",
	"FBK-PITCH-SHIFTER",
	"REVERB",
	"GATE-REVERB",
	"OVERDRIVE->CHORUS",
	"OVERDRIVE->FLANGER",
	"OVERDRIVE->DELAY",
	"DISTORTION->CHORUS",
	"DISTORTION->FLANGER",
	"DISTORTION->DELAY",
	"ENHANCER->CHORUS",
	"ENHANCER->FLANGER",
	"ENHANCER->DELAY",
	"CHORUS->DELAY",
	"FLANGER->DELAY",
	"CHORUS->FLANGER",
	"CHORUS/DELAY",
	"FLANGER/DELAY",
	"CHORUS/FLANGER",
}

// EFXTypeCount is the number of EFX types (wire values 0-39).
const EFXTypeCount = 40

// EFXOutNames are the EFX Output parameter (patch common offset 0x19,
// wire 0-2) display values: MIX, OUT1, OUT2.
var EFXOutNames = [3]string{"MIX", "OUT1", "OUT2"}

// SpectrumBandFreqs are the fixed center frequencies (Hz) of the eight
// SPECTRUM bands (Band 1-8, PRM1-8), manual p. 85: the bands have no
// frequency parameter, only their gain is adjustable.
var SpectrumBandFreqs = [8]float64{250, 500, 1000, 1250, 2000, 3150, 4000, 8000}

// EFXCtrlSourceNames are the EFX Control Source 1/2 options (wire 0-10)
// of the patch common parameters efxctrl1src/efxctrl2src, from
// doc/jv-1080-midi.md (*S list): OFF, SYS-CTRL1, SYS-CTRL2, MODULATION,
// BREATH, FOOT, VOLUME, PAN, EXPRESSION, BENDER, AFTERTOUCH.
var EFXCtrlSourceNames = [11]string{
	"OFF", "SYS-CTRL1", "SYS-CTRL2", "MODULATION", "BREATH", "FOOT",
	"VOLUME", "PAN", "EXPRESSION", "BENDER", "AFTERTOUCH",
}

// EFXTypeName returns the name of the EFX type with the given wire value
// (0-39), clamped into range.
func EFXTypeName(efxType int) string {
	if efxType < 0 {
		efxType = 0
	}
	if efxType >= EFXTypeCount {
		efxType = EFXTypeCount - 1
	}
	return EFXTypes[efxType]
}

// EFXParamKind classifies how an EFX parameter's single wire byte (0-127,
// patch common offsets 0x0D-0x18) maps to its displayed value. The
// ranges and step subdivisions are transcribed from the owner's manual
// (JV-1080_OM.pdf, Chapter 5, p. 84-99; see doc/efx-effect-guide.md).
type EFXParamKind int

const (
	// EFXRaw is a plain 0-127 parameter (levels, depths, drive, ...).
	EFXRaw EFXParamKind = iota
	// EFXGainDB is an EQ gain: wire 0-30 -> -15..+15 dB, 15 = 0 dB.
	EFXGainDB
	// EFXPan is an output pan: wire 0-127 -> L64..C..R63. UI value is the
	// signed pan -64..+63 (0 = C), wire = UI+64.
	EFXPan
	// EFXFeedback is a feedback amount: wire 0-98 -> -98%..+98% in 2%
	// steps. UI value is -49..+49 (in 2% units), wire = UI+49.
	EFXFeedback
	// EFXDev is a deviation: wire 0-40 -> -20..+20. UI value is signed
	// -20..+20, wire = UI+20.
	EFXDev
	// EFXCoarse is a coarse pitch shift: UI -24..+12 semitones,
	// wire = UI+24 (0-36).
	EFXCoarse
	// EFXFINE is a fine pitch shift: UI -50..+50 in 2-cent steps,
	// wire = UI+50 (0-100); display value is 2*UI cents.
	EFXFINE
	// EFXBalance is an effect balance: wire 0-100 -> D100:0E..D0:100E.
	EFXBalance
	// EFXLvlBalance is a two-voice level balance: wire 0-100 ->
	// A100:0B..A0:100B.
	EFXLvlBalance
	// EFXRateHz is an LFO rate: wire 0-125 -> 0.05..10.0 Hz, stepped
	// (0.05 Hz up to 4.95, 0.1 Hz up to 6.9, 0.5 Hz up to 10.0).
	EFXRateHz
	// EFXManualHz is the PHASER manual frequency: wire 0-125 ->
	// 100..8000 Hz, stepped (10 Hz up to 290, 20 Hz up to 980,
	// 100 Hz up to 8000).
	EFXManualHz
	// EFXPreDelay is a predelay time: wire 0-125 -> 0..100 ms, stepped
	// (0.1 ms up to 4.9, 0.5 ms up to 9.5, 1 ms up to 49, 2 ms up to 100).
	EFXPreDelay
	// EFXDelay500 is a delay time: wire 0-126 -> 0..500 ms, stepped
	// (0.1 ms up to 4.9, 0.5 ms up to 9.5, 1 ms up to 39, 10 ms up to 290,
	// 20 ms up to 500).
	EFXDelay500
	// EFXDelay1000 is a tap delay time: wire 0-115 -> 200..1000 ms,
	// stepped (5 ms up to 545, 10 ms up to 1000).
	EFXDelay1000
	// EFXPhase is a stereo phase: wire 0-90 -> 0..180 deg in 2 deg steps.
	EFXPhase
	// EFXGateTime is the GATE-REVERB gate time: wire 0-127 -> 5..500.
	EFXGateTime
	// EFXEnum is a discrete selector: wire 0..len(Options)-1 ->
	// Options[wire] (amp types, filter types, reverb types, frequencies,
	// Q factors, ...).
	EFXEnum
)

// EFXParamSpec describes one EFX parameter (PRM1..PRM12) of one EFX
// type: its display name, value mapping and whether it can be controlled
// in real time via EFX Control Source (the asterisk "*" in the manual).
type EFXParamSpec struct {
	Name    string       // display name (PRM title); "" = unused PRM slot
	Kind    EFXParamKind // wire value -> display mapping
	Options []string     // EFXEnum only: display names for wire 0..n-1
	// Controllable marks parameters with an asterisk in the manual
	// (p. 83): they can be steered via EFX Control Source (p. 46).
	Controllable bool
}

// Unit returns the unit of the parameter's displayed value (shown below the
// knob in the GUI; see doc/param-units.md): dB for gains, % for feedback,
// Hz for rates/frequencies, ms for times, st/cent for pitch shifts, deg for
// phase. "" = no unit (raw values, balances, pan positions, enums,
// deviation whose unit is not documented).
func (k EFXParamKind) Unit() string {
	switch k {
	case EFXGainDB:
		return "dB"
	case EFXFeedback:
		return "%"
	case EFXCoarse:
		return "st"
	case EFXFINE:
		return "cent"
	case EFXRateHz, EFXManualHz:
		return "Hz"
	case EFXPreDelay, EFXDelay500, EFXDelay1000, EFXGateTime:
		return "ms"
	case EFXPhase:
		return "deg"
	default: // EFXRaw, EFXPan, EFXDev, EFXBalance, EFXLvlBalance, EFXEnum
		return ""
	}
}

// Unit returns the unit of the parameter's displayed value (see
// EFXParamKind.Unit).
func (s EFXParamSpec) Unit() string { return s.Kind.Unit() }

// clampInt clamps v into [min, max].
func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// WireRange returns the valid wire byte range (0-127) of the parameter.
func (s EFXParamSpec) WireRange() (min, max int) {
	switch s.Kind {
	case EFXGainDB:
		return EQGainWireMin, EQGainWireMax
	case EFXFeedback:
		return 0, 98
	case EFXDev:
		return 0, 40
	case EFXCoarse:
		return 0, 36
	case EFXFINE:
		return 0, 100
	case EFXBalance, EFXLvlBalance:
		return 0, 100
	case EFXRateHz:
		return 0, 125
	case EFXManualHz:
		return 0, 125
	case EFXPreDelay:
		return 0, 125
	case EFXDelay500:
		return 0, 126
	case EFXDelay1000:
		return 0, 115
	case EFXPhase:
		return 0, 90
	case EFXEnum:
		return 0, len(s.Options) - 1
	default: // EFXRaw, EFXPan, EFXGateTime
		return 0, 127
	}
}

// UIRange returns the value range in UI units (the range the editor's
// knob works in). For pan/feedback/deviation/coarse/fine the UI value is
// signed (0 at center), for everything else it equals the wire value.
func (s EFXParamSpec) UIRange() (min, max int) {
	switch s.Kind {
	case EFXPan:
		return -64, 63
	case EFXFeedback:
		return -49, 49
	case EFXDev:
		return -20, 20
	case EFXCoarse:
		return -24, 12
	case EFXFINE:
		return -50, 50
	default:
		return s.WireRange()
	}
}

// ToWire converts a UI value to the wire byte sent to the device.
func (s EFXParamSpec) ToWire(ui int) int {
	wmin, wmax := s.WireRange()
	switch s.Kind {
	case EFXPan:
		return clampInt(ui+64, wmin, wmax)
	case EFXFeedback:
		return clampInt(ui+49, wmin, wmax)
	case EFXDev:
		return clampInt(ui+20, wmin, wmax)
	case EFXCoarse:
		return clampInt(ui+24, wmin, wmax)
	case EFXFINE:
		return clampInt(ui+50, wmin, wmax)
	default:
		return clampInt(ui, wmin, wmax)
	}
}

// FromWire converts a wire byte received from the device to the UI value.
func (s EFXParamSpec) FromWire(wire int) int {
	wmin, wmax := s.WireRange()
	wire = clampInt(wire, wmin, wmax)
	switch s.Kind {
	case EFXPan:
		return wire - 64
	case EFXFeedback:
		return wire - 49
	case EFXDev:
		return wire - 20
	case EFXCoarse:
		return wire - 24
	case EFXFINE:
		return wire - 50
	default:
		return wire
	}
}

// rateHz maps an EFXRateHz wire value (0-125) to the LFO rate in Hz.
func rateHz(wire int) float64 {
	switch {
	case wire <= 98: // 0.05..4.95 Hz in 0.05 Hz steps
		return 0.05 * float64(wire+1)
	case wire <= 118: // 5.0..6.9 Hz in 0.1 Hz steps
		return 5.0 + 0.1*float64(wire-99)
	default: // 7.0..10.0 Hz in 0.5 Hz steps
		return 7.0 + 0.5*float64(wire-119)
	}
}

// manualHz maps an EFXManualHz wire value (0-125) to the phaser manual
// frequency in Hz.
func manualHz(wire int) int {
	switch {
	case wire <= 19: // 100..290 Hz in 10 Hz steps
		return 100 + 10*wire
	case wire <= 54: // 300..980 Hz in 20 Hz steps
		return 300 + 20*(wire-20)
	default: // 1000..8000 Hz in 100 Hz steps
		return 1000 + 100*(wire-55)
	}
}

// preDelayMs maps an EFXPreDelay wire value (0-125) to milliseconds.
func preDelayMs(wire int) float64 {
	switch {
	case wire <= 49: // 0..4.9 ms in 0.1 ms steps
		return 0.1 * float64(wire)
	case wire <= 59: // 5.0..9.5 ms in 0.5 ms steps
		return 5.0 + 0.5*float64(wire-50)
	case wire <= 99: // 10..49 ms in 1 ms steps
		return float64(10 + (wire - 60))
	default: // 50..100 ms in 2 ms steps
		return float64(50 + 2*(wire-100))
	}
}

// delay500Ms maps an EFXDelay500 wire value (0-126) to milliseconds.
func delay500Ms(wire int) float64 {
	switch {
	case wire <= 49: // 0..4.9 ms in 0.1 ms steps
		return 0.1 * float64(wire)
	case wire <= 59: // 5.0..9.5 ms in 0.5 ms steps
		return 5.0 + 0.5*float64(wire-50)
	case wire <= 89: // 10..39 ms in 1 ms steps
		return float64(10 + (wire - 60))
	case wire <= 115: // 40..290 ms in 10 ms steps
		return float64(40 + 10*(wire-90))
	default: // 300..500 ms in 20 ms steps
		return float64(300 + 20*(wire-116))
	}
}

// delay1000Ms maps an EFXDelay1000 wire value (0-115) to milliseconds.
func delay1000Ms(wire int) int {
	if wire <= 69 { // 200..545 ms in 5 ms steps
		return 200 + 5*wire
	}
	return 550 + 10*(wire-70) // 550..1000 ms in 10 ms steps
}

// formatFixed2 renders a float display value with at most two digits
// after the decimal point (float artifacts like 4.9500000000000002 are
// rounded away).
func formatFixed2(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'g', -1, 64)
}

// Format renders a UI value as the display string of the parameter.
func (s EFXParamSpec) Format(ui int) string {
	umin, umax := s.UIRange()
	ui = clampInt(ui, umin, umax)
	switch s.Kind {
	case EFXGainDB:
		return EQGainDBString(ui)
	case EFXPan:
		switch {
		case ui == 0:
			return "C"
		case ui < 0:
			return fmt.Sprintf("L%d", -ui)
		default:
			return fmt.Sprintf("R%d", ui)
		}
	case EFXFeedback:
		pct := 2 * ui
		if pct == 0 {
			return "0%"
		}
		return fmt.Sprintf("%+d%%", pct)
	case EFXDev, EFXCoarse:
		if ui == 0 {
			return "0"
		}
		return fmt.Sprintf("%+d", ui)
	case EFXFINE:
		cents := 2 * ui
		if cents == 0 {
			return "0"
		}
		return fmt.Sprintf("%+d", cents)
	case EFXBalance:
		return fmt.Sprintf("D%d:%dE", 100-ui, ui)
	case EFXLvlBalance:
		return fmt.Sprintf("A%d:%dB", 100-ui, ui)
	case EFXRateHz:
		return formatFixed2(rateHz(ui))
	case EFXManualHz:
		return strconv.Itoa(manualHz(ui))
	case EFXPreDelay:
		return formatFixed2(preDelayMs(ui))
	case EFXDelay500:
		return formatFixed2(delay500Ms(ui))
	case EFXDelay1000:
		return strconv.Itoa(delay1000Ms(ui))
	case EFXPhase:
		return strconv.Itoa(2 * ui)
	case EFXGateTime:
		return strconv.Itoa(5 + (ui*495+63)/127)
	case EFXEnum:
		if ui >= len(s.Options) {
			ui = len(s.Options) - 1
		}
		return s.Options[ui]
	default: // EFXRaw
		return strconv.Itoa(ui)
	}
}

// enum option lists shared by several EFX types (manual p. 84-99).
var (
	efxLowFreqOpts  = []string{"200", "400"}
	efxHighFreqOpts = []string{"4000", "8000"}
	efxFreqOpts     = []string{"200", "250", "315", "400", "500", "630", "800", "1000", "1250", "1600", "2000", "2500", "3150", "4000", "5000", "6300", "8000"}
	efxQOpts        = []string{"0.5", "1.0", "2.0", "4.0", "9.0"}
	efxHFDampOpts   = []string{"200", "250", "315", "400", "500", "630", "800", "1000", "1250", "1600", "2000", "2500", "3150", "4000", "5000", "6300", "8000", "BYPASS"}
	efxAmpTypeOpts  = []string{"SMALL", "BUILT-IN", "2-STACK", "3-STACK"}
	efxWahFiltOpts  = []string{"LPF", "BPF"}
	efxFiltOpts     = []string{"OFF", "LPF", "HPF"}
	efxModeOpts     = []string{"NORMAL", "CROSS"}
	efxPhaseLROpts  = []string{"NORMAL", "INVERSE"}
	efxSpeedOpts    = []string{"SLOW", "FAST"}
	efxPostGainOpts = []string{"x1", "x2", "x4", "x8"}
	efxRatioOpts    = []string{"1.5:1", "2:1", "4:1", "100:1"}
	efxReverbOpts   = []string{"ROOM1", "ROOM2", "STAGE1", "STAGE2", "HALL1", "HALL2"}
	efxGateOpts     = []string{"NORMAL", "REVERSE", "SWEEP1", "SWEEP2"}
	efxWidthOpts    = []string{"1", "2", "3", "4", "5"}
	efxAccelOpts    = []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}
	efxDevOpts      = []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20"}
)

// spec constructors keeping the table below compact.
func prmRaw(name string, ctrl bool) EFXParamSpec    { return EFXParamSpec{Name: name, Kind: EFXRaw, Controllable: ctrl} }
func prmGain(name string) EFXParamSpec              { return EFXParamSpec{Name: name, Kind: EFXGainDB} }
func prmKind(name string, k EFXParamKind, ctrl bool) EFXParamSpec {
	return EFXParamSpec{Name: name, Kind: k, Controllable: ctrl}
}
func prmEnum(name string, opts []string, ctrl bool) EFXParamSpec {
	return EFXParamSpec{Name: name, Kind: EFXEnum, Options: opts, Controllable: ctrl}
}

// efxParamSpecs lists, per EFX type (index = wire value 0-39), the specs
// of the 12 EFX parameters PRM1..PRM12 in order, transcribed from the
// owner's manual parameter lists (JV-1080_OM.pdf, p. 84-99; see
// doc/efx-effect-guide.md). Slots left zero (Name "") are unused PRMs.
// The combined types 28-30 (DISTORTION->x) use the same layout as 25-27
// (OVERDRIVE->x) and 37-39 the same as 34-36, as noted in the manual
// ("the parameters that you can set are the same as for ...").
var efxParamSpecs = buildEFXParamSpecs()

func buildEFXParamSpecs() [40][12]EFXParamSpec {
	var t [40][12]EFXParamSpec
	set := func(efxType int, specs ...EFXParamSpec) { copy(t[efxType][:], specs) }

	// 0: STEREO-EQ
	set(0,
		prmEnum("LOW FREQ", efxLowFreqOpts, false),
		prmGain("LOW GAIN"),
		prmEnum("HI FREQ", efxHighFreqOpts, false),
		prmGain("HI GAIN"),
		prmEnum("P1 FREQ", efxFreqOpts, false),
		prmEnum("P1 Q", efxQOpts, false),
		prmGain("P1 GAIN"),
		prmEnum("P2 FREQ", efxFreqOpts, false),
		prmEnum("P2 Q", efxQOpts, false),
		prmGain("P2 GAIN"),
		prmRaw("LEVEL", true),
	)
	// 1: OVERDRIVE, 2: DISTORTION (identical parameter layout)
	od := []EFXParamSpec{
		prmRaw("DRIVE", true),
		prmRaw("LEVEL", false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmEnum("AMP TYPE", efxAmpTypeOpts, false),
		prmKind("PAN", EFXPan, true),
	}
	set(1, od...)
	set(2, od...)
	// 3: PHASER
	set(3,
		prmKind("MANUAL", EFXManualHz, true),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmRaw("RES", false),
		prmRaw("MIX", false),
		prmKind("PAN", EFXPan, false),
		prmRaw("LEVEL", false),
	)
	// 4: SPECTRUM
	set(4,
		prmGain("BAND1"), prmGain("BAND2"), prmGain("BAND3"), prmGain("BAND4"),
		prmGain("BAND5"), prmGain("BAND6"), prmGain("BAND7"), prmGain("BAND8"),
		prmEnum("WIDTH", efxWidthOpts, false),
		prmKind("PAN", EFXPan, true),
		prmRaw("LEVEL", true),
	)
	// 5: ENHANCER
	set(5,
		prmRaw("SENSITIVITY", true),
		prmRaw("MIX", true),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmRaw("LEVEL", false),
	)
	// 6: AUTO-WAH
	set(6,
		prmEnum("FILTER", efxWahFiltOpts, false),
		prmRaw("SENS", false),
		prmRaw("MANUAL", true),
		prmRaw("PEAK", false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmRaw("LEVEL", false),
	)
	// 7: ROTARY
	set(7,
		prmKind("LOW SLOW", EFXRateHz, false),
		prmKind("LOW FAST", EFXRateHz, false),
		prmEnum("LOW ACCL", efxAccelOpts, false),
		prmRaw("LOW LVL", false),
		prmKind("HI SLOW", EFXRateHz, false),
		prmKind("HI FAST", EFXRateHz, false),
		prmEnum("HI ACCL", efxAccelOpts, false),
		prmRaw("HI LVL", false),
		prmRaw("SEPARATION", false),
		prmEnum("SPEED", efxSpeedOpts, true),
		prmRaw("LEVEL", true),
	)
	// 8: COMPRESSOR
	set(8,
		prmRaw("ATTACK", false),
		prmRaw("SUSTAIN", false),
		prmEnum("POST GAIN", efxPostGainOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("PAN", EFXPan, true),
		prmRaw("LEVEL", true),
	)
	// 9: LIMITER
	set(9,
		prmRaw("THRESH", false),
		prmEnum("RATIO", efxRatioOpts, false),
		prmRaw("RELEASE", false),
		prmEnum("GAIN", efxPostGainOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("PAN", EFXPan, true),
		prmRaw("LEVEL", true),
	)
	// 10: HEXA-CHORUS
	set(10,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmEnum("DLY DEV", efxDevOpts, false),
		prmKind("DPT DEV", EFXDev, false),
		prmEnum("PAN DEV", efxDevOpts, false),
		prmKind("BALANCE", EFXBalance, false),
		prmRaw("LEVEL", false),
	)
	// 11: TREMOLO-CHORUS
	set(11,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("CHO RATE", EFXRateHz, false),
		prmRaw("CHO DPT", false),
		prmKind("PHASE", EFXPhase, false),
		prmKind("TRM RATE", EFXRateHz, true),
		prmRaw("TRM SEP", false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 12: SPACE-D
	set(12,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmKind("PHASE", EFXPhase, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 13: STEREO-CHORUS
	set(13,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmKind("PHASE", EFXPhase, false),
		prmEnum("FILTER TYPE", efxFiltOpts, false),
		prmEnum("CUTOFF", efxFreqOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 14: STEREO-FLANGER
	set(14,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmKind("FBK", EFXFeedback, true),
		prmKind("PHASE", EFXPhase, false),
		prmEnum("FILTER", efxFiltOpts, false),
		prmEnum("CUTOFF", efxFreqOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, false),
		prmRaw("LEVEL", false),
	)
	// 15: STEP-FLANGER
	set(15,
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, false),
		prmRaw("DEPTH", false),
		prmKind("FBK", EFXFeedback, true),
		prmKind("STEP RATE", EFXRateHz, true),
		prmKind("PHASE", EFXPhase, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 16: STEREO-DELAY
	set(16,
		prmEnum("MODE", efxModeOpts, false),
		prmKind("DELAY L", EFXDelay500, false),
		prmKind("DELAY R", EFXDelay500, false),
		prmEnum("PHASE L", efxPhaseLROpts, false),
		prmEnum("PHASE R", efxPhaseLROpts, false),
		prmKind("FBK", EFXFeedback, true),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 17: MODULATION-DELAY
	set(17,
		prmKind("DELAY L", EFXDelay500, false),
		prmKind("DELAY R", EFXDelay500, false),
		prmKind("FBK", EFXFeedback, false),
		prmEnum("MODE", efxModeOpts, false),
		prmKind("RATE", EFXRateHz, true),
		prmRaw("DEPTH", false),
		prmKind("PHASE", EFXPhase, false),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 18: TRIPLE-TAP-DELAY
	set(18,
		prmKind("DELAY C", EFXDelay1000, false),
		prmKind("DELAY L", EFXDelay1000, false),
		prmKind("DELAY R", EFXDelay1000, false),
		prmKind("FBK", EFXFeedback, false),
		prmRaw("LEVEL C", false),
		prmRaw("LEVEL L", false),
		prmRaw("LEVEL R", false),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 19: QUADRUPLE-TAP-DELAY
	set(19,
		prmKind("DELAY 1", EFXDelay1000, false),
		prmKind("DELAY 2", EFXDelay1000, false),
		prmKind("DELAY 3", EFXDelay1000, false),
		prmKind("DELAY 4", EFXDelay1000, false),
		prmRaw("LEVEL 1", false),
		prmRaw("LEVEL 2", false),
		prmRaw("LEVEL 3", false),
		prmRaw("LEVEL 4", false),
		prmKind("FBK", EFXFeedback, true),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 20: TIME-CONTROL-DELAY
	set(20,
		prmKind("DELAY", EFXDelay1000, true),
		prmEnum("ACCEL", efxAccelOpts, false),
		prmKind("FBK", EFXFeedback, true),
		prmKind("PAN", EFXPan, false),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, false),
		prmRaw("LEVEL", false),
	)
	// 21: 2VOICE-PITCH-SHIFTER
	set(21,
		prmKind("COARSE A", EFXCoarse, true),
		prmKind("FINE A", EFXFINE, false),
		prmKind("PAN A", EFXPan, false),
		prmKind("PRE DLY A", EFXDelay500, false),
		prmKind("COARSE B", EFXCoarse, true),
		prmKind("FINE B", EFXFINE, false),
		prmKind("PAN B", EFXPan, false),
		prmKind("PRE DLY B", EFXDelay500, false),
		prmEnum("MODE", efxWidthOpts, false), // pitch shift mode 1-5
		prmKind("LVL BAL", EFXLvlBalance, false),
		prmKind("BALANCE", EFXBalance, false),
		prmRaw("LEVEL", false),
	)
	// 22: FBK-PITCH-SHIFTER
	set(22,
		prmKind("COARSE", EFXCoarse, true),
		prmKind("FINE", EFXFINE, false),
		prmKind("PAN", EFXPan, false),
		prmKind("PRE DLY", EFXDelay500, false),
		prmEnum("MODE", efxWidthOpts, false), // pitch shift mode 1-5
		prmKind("FEEDBACK", EFXFeedback, true),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, false),
		prmRaw("LEVEL", false),
	)
	// 23: REVERB
	set(23,
		prmEnum("TYPE", efxReverbOpts, false),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmRaw("TIME", true),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 24: GATE-REVERB
	set(24,
		prmEnum("TYPE", efxGateOpts, false),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("GATE TIME", EFXGateTime, false),
		prmGain("LOW GAIN"),
		prmGain("HI GAIN"),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", true),
	)
	// 25: OVERDRIVE->CHORUS, 26: OVERDRIVE->FLANGER, 27: OVERDRIVE->DELAY
	odCho := []EFXParamSpec{
		prmRaw("DRIVE", false),
		prmKind("PAN", EFXPan, true),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, false),
		prmRaw("DEPTH", false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	}
	set(25, odCho...)
	set(26,
		prmRaw("DRIVE", false),
		prmKind("PAN", EFXPan, true),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, false),
		prmRaw("DEPTH", false),
		prmKind("FBK", EFXFeedback, false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	set(27,
		prmRaw("DRIVE", false),
		prmKind("PAN", EFXPan, true),
		prmKind("DELAY", EFXDelay500, false),
		prmKind("FBK", EFXFeedback, false),
		prmEnum("DELAY HF DAMP", efxHFDampOpts, false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 28-30: DISTORTION->x, same layout as 25-27
	t[28], t[29], t[30] = t[25], t[26], t[27]
	// 31: ENHANCER->CHORUS, 32: ENHANCER->FLANGER, 33: ENHANCER->DELAY
	enhCho := []EFXParamSpec{
		prmRaw("SENSITIVITY", true),
		prmRaw("MIX", false),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, false),
		prmRaw("DEPTH", false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	}
	set(31, enhCho...)
	set(32,
		prmRaw("SENSITIVITY", true),
		prmRaw("MIX", false),
		prmKind("PRE DLY", EFXPreDelay, false),
		prmKind("RATE", EFXRateHz, false),
		prmRaw("DEPTH", false),
		prmKind("FBK", EFXFeedback, false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	set(33,
		prmRaw("SENS", true),
		prmRaw("MIX", false),
		prmKind("DELAY", EFXDelay500, false),
		prmKind("FBK", EFXFeedback, false),
		prmEnum("DELAY HF DAMP", efxHFDampOpts, false),
		prmKind("BALANCE", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 34: CHORUS->DELAY, 35: FLANGER->DELAY, 36: CHORUS->FLANGER
	set(34,
		prmKind("CHO DLY", EFXPreDelay, false),
		prmKind("CHO RATE", EFXRateHz, false),
		prmRaw("CHO DPT", false),
		prmKind("CHO BAL", EFXBalance, true),
		prmKind("DELAY", EFXDelay500, false),
		prmKind("DLY FBK", EFXFeedback, false),
		prmEnum("DELAY HF DAMP", efxHFDampOpts, false),
		prmKind("DELAY BAL", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	set(35,
		prmKind("FLG DLY", EFXPreDelay, false),
		prmKind("FLG RATE", EFXRateHz, false),
		prmRaw("FLG DPT", false),
		prmKind("FLG FBK", EFXFeedback, false),
		prmKind("FLG BAL", EFXBalance, true),
		prmKind("DELAY", EFXDelay500, false),
		prmKind("DLY FBK", EFXFeedback, false),
		prmEnum("HF DAMP", efxHFDampOpts, false),
		prmKind("DELAY BAL", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	set(36,
		prmKind("CHO DLY", EFXPreDelay, false),
		prmKind("CHO RATE", EFXRateHz, false),
		prmRaw("CHO DPT", false),
		prmKind("CHO BAL", EFXBalance, true),
		prmKind("FLG DLY", EFXPreDelay, false),
		prmKind("FLG RATE", EFXRateHz, false),
		prmRaw("FLG DPT", false),
		prmKind("FLG FBK", EFXFeedback, false),
		prmKind("FLG BAL", EFXBalance, true),
		prmRaw("LEVEL", false),
	)
	// 37-39: parallel combinations, same layout as 34-36 (the second
	// balance then weighs dry vs. effect instead of first vs. second)
	t[37], t[38], t[39] = t[34], t[35], t[36]
	return t
}

// efxCtrlTargets maps each EFX type (index = wire value 0-39) to the PRM
// numbers (1-12) that EFX Control Source 1 and 2 control for that type
// (0 = none), from the ctrl-src chapter at the end of
// doc/efx-effect-guide.md ("EFXCTRL1/2 parameters per effect type").
var efxCtrlTargets = [40][2]int{
	0:  {11, 0},  // STEREO-EQ: Level, ---
	1:  {1, 6},   // OVERDRIVE: Drive, Pan
	2:  {1, 6},   // DISTORTION: Drive, Pan
	3:  {1, 2},   // PHASER: Manual, Rate
	4:  {10, 11}, // SPECTRUM: Pan, Level
	5:  {1, 2},   // ENHANCER: Sens, Mix
	6:  {5, 3},   // AUTO-WAH: Rate, Manual
	7:  {10, 11}, // ROTARY: Speed, Level
	8:  {6, 7},   // COMPRESSOR: Pan, Level
	9:  {7, 8},   // LIMITER: Pan, Level
	10: {2, 7},   // HEXA-CHORUS: Rate, Balance
	11: {5, 7},   // TREMOLO-CHORUS: TrmRate, Balance
	12: {2, 7},   // SPACE-D: Rate, Balance
	13: {2, 9},   // STEREO-CHORUS: Rate, Balance
	14: {2, 4},   // STEREO-FLANGER: Rate, Fbk
	15: {5, 4},   // STEP-FLANGER: StpRate, Fbk
	16: {6, 10},  // STEREO-DELAY: Fbk, Balance
	17: {5, 11},  // MODULATION-DELAY: Rate, Balance
	18: {4, 11},  // TRIPLE-TAP-DELAY: Fbk, Balance
	19: {9, 11},  // QUADRUPLE-TAP-DELAY: Fbk, Balance
	20: {1, 3},   // TIME-CONTROL-DELAY: Delay, Fbk
	21: {1, 5},   // 2VOICE-PITCH-SHIFTER: CoarseA, CoarseB
	22: {1, 6},   // FBK-PITCH-SHIFTER: Coarse, Fbk
	23: {3, 7},   // REVERB: Time, Balance
	24: {6, 7},   // GATE-REVERB: Balance, Level
	25: {2, 6},   // OVERDRIVE->CHORUS: Pan, Balance
	26: {2, 7},   // OVERDRIVE->FLANGER: Pan, Balance
	27: {2, 6},   // OVERDRIVE->DELAY: Pan, Balance
	28: {2, 6},   // DISTORTION->CHORUS: Pan, Balance
	29: {2, 7},   // DISTORTION->FLANGER: Pan, Balance
	30: {2, 6},   // DISTORTION->DELAY: Pan, Balance
	31: {1, 6},   // ENHANCER->CHORUS: Sens, Balance
	32: {1, 7},   // ENHANCER->FLANGER: Sens, Balance
	33: {1, 6},   // ENHANCER->DELAY: Sens, Balance
	34: {4, 8},   // CHORUS->DELAY: Cho Bal, Dly Bal
	35: {5, 9},   // FLANGER->DELAY: Flg Bal, Dly Bal
	36: {4, 9},   // CHORUS->FLANGER: Cho Bal, Flg Bal
	37: {4, 8},   // CHORUS/DELAY: Cho Bal, Dly Bal
	38: {5, 9},   // FLANGER/DELAY: Flg Bal, Dly Bal
	39: {4, 9},   // CHORUS/FLANGER: Cho Bal, Flg Bal
}

// EFXCtrlTarget returns the PRM number (1-12) that the given EFX Control
// Source (ctrl = 1 or 2) controls for an EFX type (wire value 0-39,
// clamped into range), or 0 if the source controls no parameter.
func EFXCtrlTarget(efxType, ctrl int) int {
	if efxType < 0 {
		efxType = 0
	}
	if efxType >= EFXTypeCount {
		efxType = EFXTypeCount - 1
	}
	i := 0
	if ctrl == 2 {
		i = 1
	}
	return efxCtrlTargets[efxType][i]
}

// EFXCtrlTargetName returns the display name of the PRM that the given
// EFX Control Source (ctrl = 1 or 2) controls for an EFX type, or "-"
// if the source controls no parameter of that type.
func EFXCtrlTargetName(efxType, ctrl int) string {
	prm := EFXCtrlTarget(efxType, ctrl)
	if prm == 0 {
		return "-"
	}
	return EFXParamSpecs(efxType)[prm-1].Name
}

// EFXParamSpecs returns the parameter specs PRM1..PRM12 of the given EFX
// type (wire value 0-39, clamped into range). Unused slots have an empty
// Name.
func EFXParamSpecs(efxType int) [12]EFXParamSpec {
	if efxType < 0 {
		efxType = 0
	}
	if efxType >= EFXTypeCount {
		efxType = EFXTypeCount - 1
	}
	return efxParamSpecs[efxType]
}

// EFXParamNames returns the display names of the 12 EFX parameters
// PRM1..PRM12 for the given EFX type (wire value 0-39, clamped into
// range). Unused parameters are returned as "".
func EFXParamNames(efxType int) [12]string {
	specs := EFXParamSpecs(efxType)
	var names [12]string
	for i, s := range specs {
		names[i] = s.Name
	}
	return names
}
