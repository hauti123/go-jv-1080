package jv1080

// Factory patch names of the JV-1080 preset banks, transcribed from the
// official "JV-1080 Patch Listing" (USER / PRESET A / PRESET B / PRESET C /
// PRESET D (GM)). The USER bank is user programmable and therefore has no
// factory names. Index 0 of each slice is patch 1.

// PresetPatchName returns the factory name of a patch in a preset bank
// (number 1-128). The second return value is false for user, card and
// expansion banks, which have no factory names.
func PresetPatchName(bank Bank, number int) (string, bool) {
	var names []string
	switch bank {
	case BankPresetA:
		names = presetANames
	case BankPresetB:
		names = presetBNames
	case BankPresetC:
		names = presetCNames
	case BankGM:
		names = presetDNames
	default:
		return "", false
	}
	if number < 1 || number > len(names) {
		return "", false
	}
	return names[number-1], true
}

// BankPatchName returns the display name of a patch in a bank: the factory
// name for preset banks, or an empty string for user/card/expansion banks
// (their names are read from the device).
func BankPatchName(bank Bank, number int) string {
	if name, ok := PresetPatchName(bank, number); ok {
		return name
	}
	return ""
}
