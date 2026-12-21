package jv1080

import "fmt"

// Wave names of the JV-1080 wave groups. The internal groups INT-A/INT-B
// are transcribed from doc/preset-names.md ("Waveform List - Internal A
// (INT-A, 255 waves)" and "Waveform List - Internal B (INT-B, 193 waves)")
// and live in waves_int_a.go / waves_int_b.go; index 0 of each slice is
// wave number 1. Expansion boards (EXP) have no factory names in the
// JV-1080 documentation, only wave numbers; wave lists transcribed from
// the board's own listing PDF live in one file per board model,
// waves_sr_jv80_XX.go, and are selected by the board number (the wire
// wave group ID of an EXP tone), see ExpansionWaveNames.

// WaveSource is one selectable wave group of a tone: the wave group
// (0 = INT, 1 = PCM card, 2 = EXP). For INT the wave group ID (tone
// offset 0x02) is 1 = INT-A, 2 = INT-B. For EXP the wire wave group ID is
// the SR-JV80 board number (e.g. 12 for an SR-JV80-12), per
// doc/patch-edit-mode-structure.md ("expansion board no."); the slot
// letter EXP-A..D shown in the UI is the slot the config assigns to that
// board model.
type WaveSource struct {
	Label   string // display label, e.g. "INT-A"
	Group   int    // wave group (tone offset 0x01): 0 = INT, 2 = EXP
	Slot    int    // for EXP (Group 2): slot index 0-3 = XP-A..XP-D
}

// WaveSources are the six wave sources selectable on the patch editor:
// the two internal groups and the four expansion slots.
var WaveSources = [6]WaveSource{
	{Label: "INT-A", Group: 0},
	{Label: "INT-B", Group: 0},
	{Label: "EXP-A", Group: 2, Slot: 0},
	{Label: "EXP-B", Group: 2, Slot: 1},
	{Label: "EXP-C", Group: 2, Slot: 2},
	{Label: "EXP-D", Group: 2, Slot: 3},
}

// WaveSourceIndex returns the index of the wave source for a device wave
// group / wave group ID pair, or -1 if it is not one of the six selectable
// sources (e.g. a PCM card group). For EXP tones the wire group ID is the
// board number; the slot is looked up in the expansion config, so an EXP
// wave only resolves when its board is configured (e.g. groupID 12 with
// XP-C: SR-JV80-12 configured -> index 4 "EXP-C").
func WaveSourceIndex(cfg ExpansionConfig, group, groupID int) int {
	switch group {
	case 0:
		if groupID == 1 {
			return 0
		}
		if groupID == 2 {
			return 1
		}
	case 2:
		model := BoardModelForNumber(groupID)
		for i, slot := range ExpansionSlots {
			if cfg[slot] == model {
				return 2 + i
			}
		}
	}
	return -1
}

// DeviceWaveSource returns the wave group / wave group ID pair to send to
// the device for the wave source at position pos (0-5) of WaveSources.
// For EXP slots the group ID is the configured board's number (e.g.
// "SR-JV80-12" -> 12); for an unconfigured slot it falls back to the slot
// index.
func DeviceWaveSource(cfg ExpansionConfig, pos int) (group, groupID int) {
	if pos < 0 || pos >= len(WaveSources) {
		return 0, 1
	}
	src := WaveSources[pos]
	if src.Group != 2 {
		return 0, pos + 1 // INT-A = 1, INT-B = 2
	}
	if model, ok := cfg[ExpansionSlots[src.Slot]]; ok {
		if n := BoardNumber(model); n != 0 {
			return 2, n
		}
	}
	return 2, src.Slot
}

// WaveSourceAt returns the wave source at index i (0-5).
func WaveSourceAt(i int) WaveSource { return WaveSources[i] }

// WaveCount returns the number of waves in the wave group: 255 for the
// internal groups and the expansion boards, 193 for INT-B.
func WaveCount(group, groupID int) int {
	if group == 0 && groupID == 2 {
		return len(waveNamesIntB)
	}
	return 255
}

// ExpansionWaveNames returns the wave name list of the expansion board
// with the given wire wave group ID (the board number, e.g. 12 for
// SR-JV80-12). It returns nil when the board is unknown or its wave list
// has not been transcribed yet. Add a new board by dropping its
// waves_sr_jv80_XX.go file into this package and setting Waves in its
// board_sr_jv80_XX.go entry.
func ExpansionWaveNames(groupID int) []string {
	b, ok := Board(BoardModelForNumber(groupID))
	if !ok {
		return nil
	}
	return b.Waves
}

// WaveName returns the factory name of a wave (number 1-255) in the
// given wave group. For EXP tones the group ID is the board number and
// resolves through the board registry. The second return value is false
// when the group has no documented names (PCM card, unknown EXP board)
// or the number is out of range.
func WaveName(group, groupID, number int) (string, bool) {
	var names []string
	switch {
	case group == 0 && groupID == 1:
		names = waveNamesIntA
	case group == 0 && groupID == 2:
		names = waveNamesIntB
	case group == 2:
		names = ExpansionWaveNames(groupID)
	default:
		return "", false
	}
	if len(names) == 0 || number < 1 || number > len(names) {
		return "", false
	}
	return names[number-1], true
}

// WaveOptions returns the dropdown entries for a wave group: one entry
// per wave, "001 Ac Piano1 A" style with the zero-padded wave number
// followed by the factory name (number only for groups without
// documented names, e.g. unknown EXP boards).
func WaveOptions(group, groupID int) []string {
	count := WaveCount(group, groupID)
	opts := make([]string, count)
	for i := 1; i <= count; i++ {
		num := fmt.Sprintf("%03d", i)
		if name, ok := WaveName(group, groupID, i); ok {
			opts[i-1] = num + " " + name
		} else {
			opts[i-1] = num
		}
	}
	return opts
}
