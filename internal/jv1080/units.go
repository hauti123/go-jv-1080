package jv1080

// Units of the parameters whose unit is known from the documentation
// (doc/param-docs.md, doc/patch-edit-mode.md, doc/jv-1080-midi.md *1-3-1/*1-3-2
// and lists *D/*RP/*V; see doc/param-units.md for the full table). The unit is
// rendered below the knob in the GUI; parameters not listed here have no
// unit (enums like OFF/HOLD, note names, pan positions, plain 0-127 values
// whose unit is not documented).
//
// Keys use the same "block/name" form as valueNames, with the tone/0 template
// block for per-tone parameters (normalized by valueNamesKey). Short unit
// labels: dB, %, Hz, ms, bpm, st (semitone), cent, oct (octave), deg.
var paramUnits = map[string]string{
	// patch common (*1-3-1)
	"common/tempo":     "bpm", // "20 to 250 bpm"
	"common/bendup":    "st",  // semitones, 0..+12
	"common/benddown":  "st",  // semitones, 0..-48
	"common/octave":    "oct", // one-octave steps, -3..+3
	"common/hfdamp":    "Hz",  // *D: 200..8000 Hz, BYPASS
	"common/booster12": "dB", // 0 / -6 / +12 / +18 dB
	"common/booster34": "dB",
	// patch tone (*1-3-2), template tone/0
	"tone/0/gain":             "dB",   // wave gain -6/0/+6/+12, "displayed in decibels (dB)"
	"tone/0/pitch/coarse":     "st",   // -48..+48 semitones
	"tone/0/pitch/fine":       "cent", // -50..+50 cents
	"tone/0/pitch/random":     "cent", // *RP: hundredths of a half-step, 0..1200
	"tone/0/pitch/velsense":   "%",    // *V: -100..+150 %
	"tone/0/tvf/velres":       "%",    // *V
	"tone/0/tvf/velsens":      "%",    // *V
	"tone/0/tva/envvel":       "%",    // *V
}
