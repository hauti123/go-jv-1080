package jv1080

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// expansionBoardNames maps SR-JV80-xx expansion board models to their
// collection names. The patch contents of a board are fixed (they only
// change when a different board is installed), so the patch lists of the
// expansion slots are static data selected by the board configuration
// instead of being read from the device one by one.
var expansionBoardNames = map[string]string{
	"SR-JV80-01": "Pop Collection",
	"SR-JV80-02": "Orchestral Collection",
	"SR-JV80-03": "Piano Collection",
	"SR-JV80-04": "Vintage Synth Collection",
	"SR-JV80-05": "World Collection",
	"SR-JV80-06": "Dance Collection",
	"SR-JV80-07": "Super Sound Set",
	"SR-JV80-08": "Keyboards of the 60s & 70s Collection",
	"SR-JV80-09": "Session Collection",
	"SR-JV80-10": "Bass & Drums Collection",
	"SR-JV80-11": "Techno Collection",
	"SR-JV80-12": "Hip Hop Collection",
	"SR-JV80-13": "Vocal Collection",
	"SR-JV80-14": "Asia Collection",
	"SR-JV80-15": "Special FX Collection",
	"SR-JV80-16": "Orchestral II Collection",
}

// BoardName returns the collection name of an expansion board model
// (e.g. "SR-JV80-12" -> "Hip Hop Collection"). The second return value is
// false for unknown models; callers can then display the raw model string.
func BoardName(model string) (string, bool) {
	name, ok := expansionBoardNames[model]
	return name, ok
}

// boardModelRe matches the board model format, e.g. "SR-JV80-12".
var boardModelRe = regexp.MustCompile(`^SR-JV80-[0-9]{2}$`)

// IsBoardModel reports whether s has the board model format "SR-JV80-xx".
func IsBoardModel(s string) bool {
	return boardModelRe.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}

// ExpansionSlots lists the expansion slot banks (XP-A..XP-D) in order.
var ExpansionSlots = []Bank{BankExpA, BankExpB, BankExpC, BankExpD}

// IsExpansionBank reports whether b is an expansion slot bank (XP-A..XP-D).
func IsExpansionBank(b Bank) bool {
	return b >= BankExpA && b <= BankExpD
}

// ExpansionBank maps a slot label ("XP-A".."XP-D") to its bank.
func ExpansionBank(label string) (Bank, bool) {
	switch strings.ToUpper(strings.TrimSpace(label)) {
	case "XP-A":
		return BankExpA, true
	case "XP-B":
		return BankExpB, true
	case "XP-C":
		return BankExpC, true
	case "XP-D":
		return BankExpD, true
	}
	return 0, false
}

// ExpansionConfig maps an expansion slot bank (BankExpA..BankExpD) to the
// installed board model (e.g. "SR-JV80-12"). Slots without an entry have no
// board installed.
type ExpansionConfig map[Bank]string

// LoadExpansionConfig reads the YAML config file at path and returns the
// configured expansion boards. The file has one "expansion" mapping of
// slot labels to board models:
//
//	expansion:
//	  XP-A: SR-JV80-12   # Hip Hop Collection
//
// An empty or missing "expansion" section yields an empty config.
func LoadExpansionConfig(path string) (ExpansionConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Expansion map[string]string `yaml:"expansion"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("jv1080: parse config %s: %w", path, err)
	}
	cfg := ExpansionConfig{}
	for slot, model := range f.Expansion {
		bank, ok := ExpansionBank(slot)
		if !ok {
			return nil, fmt.Errorf("jv1080: config %s: unknown expansion slot %q (want XP-A..XP-D)", path, slot)
		}
		model = strings.ToUpper(strings.TrimSpace(model))
		if !IsBoardModel(model) {
			return nil, fmt.Errorf("jv1080: config %s: slot %s: invalid board model %q (want SR-JV80-xx)", path, slot, model)
		}
		cfg[bank] = model
	}
	return cfg, nil
}
