package jv1080

import (
	"fmt"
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

// efxParamNames lists, per EFX type (index = wire value 0-39), the
// display names of the 12 EFX parameters PRM1..PRM12 in order, transcribed
// from the owner's manual parameter lists (JV-1080_OM.pdf, p. 105 ff.,
// "EFX Parameters"). Types with fewer than 12 entries leave the rest
// empty (those PRMs are unused). The combined types 28-30
// (DISTORTION->x) use the same parameter layout as 25-27
// (OVERDRIVE->x), and 37-39 the same as 34-36, as noted in the manual
// ("Refer to ...").
var efxParamNames = [40][12]string{
	// 0: STEREO-EQ
	{"LOW FREQ", "LOW GAIN", "HI FREQ", "HI GAIN", "P1 FREQ", "P1 Q", "P1 GAIN", "P2 FREQ", "P2 Q", "P2 GAIN", "LEVEL", ""},
	// 1: OVERDRIVE
	{"DRIVE", "LEVEL", "LOW GAIN", "HI GAIN", "AMP TYPE", "PAN", "", "", "", "", "", ""},
	// 2: DISTORTION
	{"DRIVE", "LEVEL", "LOW GAIN", "HI GAIN", "AMP TYPE", "PAN", "", "", "", "", "", ""},
	// 3: PHASER
	{"MANUAL", "RATE", "DEPTH", "RES", "MIX", "PAN", "LEVEL", "", "", "", "", ""},
	// 4: SPECTRUM
	{"BAND1", "BAND2", "BAND3", "BAND4", "BAND5", "BAND6", "BAND7", "BAND8", "WIDTH", "PAN", "LEVEL", ""},
	// 5: ENHANCER
	{"SENSITIVITY", "MIX", "LOW GAIN", "HI GAIN", "LEVEL", "", "", "", "", "", "", ""},
	// 6: AUTO-WAH
	{"FILTER", "SENS", "MANUAL", "PEAK", "RATE", "DEPTH", "LEVEL", "", "", "", "", ""},
	// 7: ROTARY
	{"LOW SLOW", "LOW FAST", "LOW ACCL", "LOW LVL", "HI SLOW", "HI FAST", "HI ACCL", "HI LVL", "SEPARATION", "SPEED", "LEVEL", ""},
	// 8: COMPRESSOR
	{"ATTACK", "SUSTAIN", "POST GAIN", "LOW GAIN", "HI GAIN", "PAN", "LEVEL", "", "", "", "", ""},
	// 9: LIMITER
	{"THRESH", "RATIO", "RELEASE", "GAIN", "LOW GAIN", "HI GAIN", "PAN", "LEVEL", "", "", "", ""},
	// 10: HEXA-CHORUS
	{"PRE DLY", "RATE", "DEPTH", "DLY DIV", "DPT DIV", "PAN DIV", "BALANCE", "LEVEL", "", "", "", ""},
	// 11: TREMOLO-CHORUS
	{"PRE DLY", "CHO RATE", "CHO DPT", "PHASE", "TRM RATE", "TRM SEP", "BALANCE", "LEVEL", "", "", "", ""},
	// 12: SPACE-D
	{"PRE DLY", "RATE", "DEPTH", "PHASE", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", "", "", ""},
	// 13: STEREO-CHORUS
	{"PRE DLY", "RATE", "DEPTH", "PHASE", "FILTER TYPE", "CUTOFF", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", ""},
	// 14: STEREO-FLANGER
	{"PRE DLY", "RATE", "DEPTH", "FBK", "PHASE", "FILTER", "CUTOFF", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", ""},
	// 15: STEP-FLANGER
	{"PRE DLY", "RATE", "DEPTH", "FBK", "PHASE", "STEP RATE", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", ""},
	// 16: STEREO-DELAY
	{"DELAY L", "DELAY R", "FBK", "MODE", "PHASE L", "PHASE R", "HF DAMP", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", ""},
	// 17: MODULATION-DELAY
	{"DELAY L", "DELAY R", "FBK", "MODE", "RATE", "DEPTH", "PHASE", "HF DAMP", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL"},
	// 18: TRIPLE-TAP-DELAY
	{"DELAY C", "DELAY L", "DELAY R", "FBK", "LEVEL C", "LEVEL L", "LEVEL R", "HF DAMP", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL"},
	// 19: QUADRUPLE-TAP-DELAY
	{"DELAY 1", "DELAY 2", "DELAY 3", "DELAY 4", "LEVEL 1", "LEVEL 2", "LEVEL 3", "LEVEL 4", "FBK", "HF DAMP", "BALANCE", "LEVEL"},
	// 20: TIME-CONTROL-DELAY
	{"DELAY", "ACCEL", "FBK", "PAN", "HF DAMP", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", "", ""},
	// 21: 2VOICE-PITCH-SHIFTER
	{"COARSE A", "FINE A", "PAN A", "PRE DLY A", "COARSE B", "PAN B", "PRE DLY B", "MODE", "LVL BAL", "BALANCE", "LEVEL", ""},
	// 22: FBK-PITCH-SHIFTER
	{"COARSE", "FINE", "PAN", "PRE DLY", "MODE", "FEEDBACK", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", ""},
	// 23: REVERB
	{"TYPE", "PRE DLY", "TIME", "HF DAMP", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", "", "", ""},
	// 24: GATE-REVERB
	{"TYPE", "PRE DLY", "GATE TIME", "LOW GAIN", "HI GAIN", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 25: OVERDRIVE->CHORUS
	{"DRIVE", "PAN", "PRE DLY", "RATE", "DEPTH", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 26: OVERDRIVE->FLANGER
	{"DRIVE", "PAN", "PRE DLY", "RATE", "DEPTH", "FBK", "BALANCE", "LEVEL", "", "", "", ""},
	// 27: OVERDRIVE->DELAY
	{"DRIVE", "PAN", "DELAY", "FBK", "DELAY HF DAMP", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 28: DISTORTION->CHORUS (same layout as OVERDRIVE->CHORUS)
	{"DRIVE", "PAN", "PRE DLY", "RATE", "DEPTH", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 29: DISTORTION->FLANGER (same as OVERDRIVE->FLANGER)
	{"DRIVE", "PAN", "PRE DLY", "RATE", "DEPTH", "FBK", "BALANCE", "LEVEL", "", "", "", ""},
	// 30: DISTORTION->DELAY (same as OVERDRIVE->DELAY)
	{"DRIVE", "PAN", "DELAY", "FBK", "DELAY HF DAMP", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 31: ENHANCER->CHORUS
	{"SENSITIVITY", "MIX", "PRE DLY", "RATE", "DEPTH", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 32: ENHANCER->FLANGER
	{"SENSITIVITY", "MIX", "PRE DLY", "RATE", "DEPTH", "FBK", "BALANCE", "LEVEL", "", "", "", ""},
	// 33: ENHANCER->DELAY
	{"SENS", "MIX", "DELAY", "FBK", "DELAY HF DAMP", "BALANCE", "LEVEL", "", "", "", "", ""},
	// 34: CHORUS->DELAY
	{"CHO DLY", "CHO RATE", "CHO DPT", "CHO BAL", "DELAY", "DLY FBK", "DELAY HF DAMP", "DELAY BAL", "LEVEL", "", "", ""},
	// 35: FLANGER->DELAY
	{"FLG DLY", "FLG RATE", "FLG DPT", "FLG FBK", "FLG BAL", "DELAY", "DLY FBK", "HF DAMP", "DELAY BAL", "LEVEL", "", ""},
	// 36: CHORUS->FLANGER
	{"CHO DLY", "CHO RATE", "CHO DPT", "CHO BAL", "FLG DLY", "FLG RATE", "FLG DPT", "FLG FBK", "FLG BAL", "LEVEL", "", ""},
	// 37: CHORUS/DELAY (same layout as CHORUS->DELAY)
	{"CHO DLY", "CHO RATE", "CHO DPT", "CHO BAL", "DELAY", "DLY FBK", "DELAY HF DAMP", "DELAY BAL", "LEVEL", "", "", ""},
	// 38: FLANGER/DELAY (same as FLANGER->DELAY)
	{"FLG DLY", "FLG RATE", "FLG DPT", "FLG FBK", "FLG BAL", "DELAY", "DLY FBK", "HF DAMP", "DELAY BAL", "LEVEL", "", ""},
	// 39: CHORUS/FLANGER (same as CHORUS->FLANGER)
	{"CHO DLY", "CHO RATE", "CHO DPT", "CHO BAL", "FLG DLY", "FLG RATE", "FLG DPT", "FLG FBK", "FLG BAL", "LEVEL", "", ""},
}

// EFXTypeCount is the number of EFX types (wire values 0-39).
const EFXTypeCount = 40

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

// EFXParamNames returns the display names of the 12 EFX parameters
// PRM1..PRM12 for the given EFX type (wire value 0-39, clamped into
// range). Unused parameters are returned as "".
func EFXParamNames(efxType int) [12]string {
	if efxType < 0 {
		efxType = 0
	}
	if efxType >= EFXTypeCount {
		efxType = EFXTypeCount - 1
	}
	return efxParamNames[efxType]
}
