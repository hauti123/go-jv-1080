package jv1080

import "fmt"

// Display names of the wire values of parameters that have known
// value names (instead of plain numbers), transcribed from the parameter
// address maps in doc/jv-1080-midi.md (*1-3-1 patch common, *1-3-2 patch
// tone and the abbreviation lists *C/*D/*M/*R at the top of that file).
// The index in the slice is the wire value.
var (
	// *C controller destinations (0-18).
	ctrlDestNames = []string{
		"OFF", "PCH", "CUT", "RES", "LEV", "PAN", "MIX", "CHO", "REV",
		"PL1", "PL2", "FL1", "FL2", "AL1", "AL2", "PNL1", "PNL2", "L1R", "L2R",
	}
	// *D HF damp (0-17) — same list as the EFX HF DAMP enum.
	hfDampNames = efxHFDampOpts
	// *M tone delay mode (0-6).
	delayModeNames = []string{
		"NORMAL", "HOLD", "KEY-INTERVAL", "CLOCK-SYNC", "TAP-SYNC",
		"KEY-OFF-NORMAL", "KEY-OFF-DECAY",
	}
	// *R reverb types (0-7).
	reverbTypeNames = []string{
		"ROOM1", "ROOM2", "STAGE1", "STAGE2", "HALL1", "HALL2", "DELAY", "PAN-DLY",
	}
	// LFO waveform (0-7).
	lfoWaveNames = []string{"TRI", "SIN", "SAW", "SQR", "TRP", "S&H", "RND", "CHS"}
	// LFO offset (0-4).
	lfoOffsetNames = []string{"-100", "-50", "0", "+50", "+100"}
	// LFO fade mode (0-3).
	lfoFadeNames = []string{"KEY-ON-IN", "KEY-ON-OUT", "KEY-OFF-IN", "KEY-OFF-OUT"}
	// LFO external sync (0-2).
	lfoSyncNames = []string{"OFF", "CLOCK", "TAP"}
)

// noteNames returns the 128 note names (C-1..G9) for wire values 0-127.
func noteNames() []string {
	notes := []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	out := make([]string, 128)
	for v := 0; v < 128; v++ {
		out[v] = fmt.Sprintf("%s%d", notes[v%12], v/12-1)
	}
	return out
}

// rangeNames returns ["1".."n"] for a 0-based wire range displayed as 1..n.
func rangeNames(n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = fmt.Sprintf("%d", i+1)
	}
	return out
}

// valueNames maps "block/name" of a parameter to the display names of
// its wire values (index = wire value). Keys use the tone/0 template
// block for per-tone parameters.
var valueNames = map[string][]string{
	// patch common (*1-3-1)
	"common/chorusout":  {"MIX", "REV", "MIX+REV"},
	"common/reverbtype": reverbTypeNames,
	"common/hfdamp":     hfDampNames,
	"common/stretch":    {"OFF", "1", "2", "3"},
	"common/priority":   {"LAST", "LOUDEST"},
	"common/struct12":   rangeNames(10),
	"common/struct34":   rangeNames(10),
	"common/booster12":  {"0", "-6", "+12", "+18"},
	"common/booster34":  {"0", "-6", "+12", "+18"},
	// patch tone root (*1-3-2)
	"tone/0/gain":      {"-6", "0", "+6", "+12"},
	"tone/0/fxmcolor":  rangeNames(4),
	"tone/0/fxmdepth":  rangeNames(16),
	"tone/0/delaymode": delayModeNames,
	"tone/0/rxpan":     {"OFF", "CONTINUOUS", "KEY-ON"},
	"tone/0/keylower":  noteNames(),
	"tone/0/keyupper":  noteNames(),
	// controller destinations (0-18 *C)
	"tone/0/ctrl1/dst1": ctrlDestNames, "tone/0/ctrl1/dst2": ctrlDestNames,
	"tone/0/ctrl1/dst3": ctrlDestNames, "tone/0/ctrl1/dst4": ctrlDestNames,
	"tone/0/ctrl2/dst1": ctrlDestNames, "tone/0/ctrl2/dst2": ctrlDestNames,
	"tone/0/ctrl2/dst3": ctrlDestNames, "tone/0/ctrl2/dst4": ctrlDestNames,
	"tone/0/ctrl3/dst1": ctrlDestNames, "tone/0/ctrl3/dst2": ctrlDestNames,
	"tone/0/ctrl3/dst3": ctrlDestNames, "tone/0/ctrl3/dst4": ctrlDestNames,
	// LFO1/2
	"tone/0/lfo1/wave": lfoWaveNames, "tone/0/lfo2/wave": lfoWaveNames,
	"tone/0/lfo1/keytrig": {"OFF", "ON"}, "tone/0/lfo2/keytrig": {"OFF", "ON"},
	"tone/0/lfo1/offset": lfoOffsetNames, "tone/0/lfo2/offset": lfoOffsetNames,
	"tone/0/lfo1/fade": lfoFadeNames, "tone/0/lfo2/fade": lfoFadeNames,
	"tone/0/lfo1/sync": lfoSyncNames, "tone/0/lfo2/sync": lfoSyncNames,
	// TVF / TVA
	"tone/0/tvf/filtertype": {"OFF", "LPF", "BPF", "HPF", "PKG"},
	"tone/0/tvf/velcurve":   rangeNames(7),
	"tone/0/tva/envcurve":   rangeNames(7),
	"tone/0/tva/biasdir":    {"LOWER", "UPPER", "LOWER&UPPER", "ALL"},
	"tone/0/tva/biaspoint":  noteNames(),
	// per-tone EFX output assign (0-3)
	"tone/0/efx/output": {"MIX", "EFX", "OUTPUT1", "OUTPUT2"},
}
