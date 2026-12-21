package jv1080

import "fmt"

// Wave names of the JV-1080 wave groups. The internal groups INT-A/INT-B
// are transcribed from doc/preset-names.md ("Waveform List - Internal A
// (INT-A, 255 waves)" and "Waveform List - Internal B (INT-B, 193 waves)")
// and live in waves_int_a.go / waves_int_b.go; index 0 of each slice is
// wave number 1. Expansion boards (EXP-A..D) have no factory names in the
// JV-1080 documentation, only wave numbers; wave lists transcribed from
// the board's own listing PDF live in one file per board model,
// waves_sr_jv80_XX.go, and are selected via the expansion config
// (see ExpansionWaveNames).

// WaveSource is one selectable wave group of a tone: the wave group
// (0 = INT, 1 = PCM card, 2 = EXP) and the wave group ID (for INT:
// 1 = INT-A, 2 = INT-B; for EXP: the expansion board number 0-3 = A-D,
// per doc/patch-edit-mode-structure.md and the bank table in
// doc/jv-1080-midi.md, where Expansion A starts at LSB 0).
type WaveSource struct {
	Label   string // display label, e.g. "INT-A"
	Group   int    // wave group (tone offset 0x01): 0 = INT, 2 = EXP
	GroupID int    // wave group ID (tone offset 0x02)
}

// WaveSources are the six wave sources selectable on the patch editor:
// the two internal groups and the four expansion boards.
var WaveSources = [6]WaveSource{
	{Label: "INT-A", Group: 0, GroupID: 1},
	{Label: "INT-B", Group: 0, GroupID: 2},
	{Label: "EXP-A", Group: 2, GroupID: 0},
	{Label: "EXP-B", Group: 2, GroupID: 1},
	{Label: "EXP-C", Group: 2, GroupID: 2},
	{Label: "EXP-D", Group: 2, GroupID: 3},
}

// WaveSourceIndex returns the index of the wave source with the given
// group and group ID, or -1 if it is not one of the six selectable
// sources (e.g. a PCM card group).
func WaveSourceIndex(group, groupID int) int {
	for i, s := range WaveSources {
		if s.Group == group && s.GroupID == groupID {
			return i
		}
	}
	return -1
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
// installed in the given expansion slot per the config (wave group 2,
// groupID 0-3 = slots XP-A..XP-D). It returns nil when the slot has no
// configured board or the board's wave list has not been transcribed yet.
// Add a new board by dropping its waves_sr_jv80_XX.go file into this
// package and setting Waves in its board_sr_jv80_XX.go entry.
func ExpansionWaveNames(cfg ExpansionConfig, groupID int) []string {
	if cfg == nil || groupID < 0 || groupID >= len(ExpansionSlots) {
		return nil
	}
	model, ok := cfg[ExpansionSlots[groupID]]
	if !ok {
		return nil
	}
	b, ok := Board(model)
	if !ok {
		return nil
	}
	return b.Waves
}

// WaveName returns the factory name of a wave (number 1-255) in the
// given wave group. Expansion slots resolve their wave list through cfg.
// The second return value is false when the group has no documented names
// (PCM card, unconfigured/unknown EXP slots) or the number is out of range.
func WaveName(cfg ExpansionConfig, group, groupID, number int) (string, bool) {
	var names []string
	switch {
	case group == 0 && groupID == 1:
		names = waveNamesIntA
	case group == 0 && groupID == 2:
		names = waveNamesIntB
	case group == 2:
		names = ExpansionWaveNames(cfg, groupID)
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
// documented names, e.g. unconfigured EXP slots). Expansion slots
// resolve their wave list through cfg.
func WaveOptions(cfg ExpansionConfig, group, groupID int) []string {
	count := WaveCount(group, groupID)
	opts := make([]string, count)
	for i := 1; i <= count; i++ {
		num := fmt.Sprintf("%03d", i)
		if name, ok := WaveName(cfg, group, groupID, i); ok {
			opts[i-1] = num + " " + name
		} else {
			opts[i-1] = num
		}
	}
	return opts
}
