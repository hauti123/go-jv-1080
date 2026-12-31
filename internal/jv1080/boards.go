package jv1080

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ExpansionPatchCount is the number of patch slots per SR-JV80 expansion
// board bank: 256 slots, selected in two halves of 128 via bank select
// LSB 0/1 (see the bank select table in doc/jv-1080-midi.md). A board may
// hold fewer patches than slots (the SR-JV80-08 has 255 patches, verified
// on the device); this count is the upper bound and the fallback for boards
// whose patch list has not been transcribed.
const ExpansionPatchCount = 256

// ExpansionBoard describes an SR-JV80 expansion board: the model string,
// the collection name and — once transcribed from Roland's patch listing —
// the patch names (index 0 = patch 001). The patch contents of a
// board are fixed (they only change when a different board is installed),
// so the patch lists of the expansion slots are static data selected by
// the board configuration instead of being read from the device.
//
// Waves holds the board's 255 wave names (index 0 = wave 001) once
// transcribed from the board's wave listing PDF; the list lives in its
// own file, waves_sr_jv80_XX.go. It is nil for boards whose wave listing
// has not been transcribed yet.
type ExpansionBoard struct {
	Model   string
	Name    string
	Patches []string // patch names (index 0 = patch 001), nil when not transcribed
	Waves   []string // len 255 when transcribed, nil otherwise
}

// expansionBoards registers all known boards by model string. Each board
// table lives in its own file, board_sr_jv80_XX.go.
var expansionBoards = map[string]ExpansionBoard{
	"SR-JV80-01": boardSRJV8001,
	"SR-JV80-02": boardSRJV8002,
	"SR-JV80-03": boardSRJV8003,
	"SR-JV80-04": boardSRJV8004,
	"SR-JV80-05": boardSRJV8005,
	"SR-JV80-06": boardSRJV8006,
	"SR-JV80-07": boardSRJV8007,
	"SR-JV80-08": boardSRJV8008,
	"SR-JV80-09": boardSRJV8009,
	"SR-JV80-10": boardSRJV8010,
	"SR-JV80-11": boardSRJV8011,
	"SR-JV80-12": boardSRJV8012,
	"SR-JV80-13": boardSRJV8013,
	"SR-JV80-14": boardSRJV8014,
	"SR-JV80-15": boardSRJV8015,
	"SR-JV80-16": boardSRJV8016,
	"SR-JV80-17": boardSRJV8017,
	"SR-JV80-18": boardSRJV8018,
	"SR-JV80-19": boardSRJV8019,
	"SR-JV80-97": boardSRJV8097,
	"SR-JV80-98": boardSRJV8098,
	"SR-JV80-99": boardSRJV8099,
}

// Board returns the expansion board for a model string (e.g. "SR-JV80-12").
// The second return value is false for unknown models.
func Board(model string) (ExpansionBoard, bool) {
	b, ok := expansionBoards[model]
	return b, ok
}

// BoardName returns the collection name of an expansion board model
// (e.g. "SR-JV80-12" -> "Hip Hop Collection"). The second return value is
// false for unknown models; callers can then display the raw model string.
func BoardName(model string) (string, bool) {
	b, ok := Board(model)
	return b.Name, ok
}

// BoardPatches returns the patch names of an expansion board (index 0 =
// patch 001), or nil when the board is unknown or its patch list has not
// been transcribed yet. A board may hold fewer patches than
// ExpansionPatchCount slots (the SR-JV80-08 has 255 patches).
func BoardPatches(model string) []string {
	b, ok := Board(model)
	if !ok || len(b.Patches) == 0 {
		return nil
	}
	return b.Patches
}

// BoardPatchCount returns the number of patches of the expansion board with
// the given model: the length of its transcribed patch list, or
// ExpansionPatchCount when the board is unknown or its patch list has not
// been transcribed yet.
func BoardPatchCount(model string) int {
	if p := BoardPatches(model); p != nil {
		return len(p)
	}
	return ExpansionPatchCount
}

// boardModelRe matches the board model format, e.g. "SR-JV80-12".
var boardModelRe = regexp.MustCompile(`^SR-JV80-[0-9]{2}$`)

// IsBoardModel reports whether s has the board model format "SR-JV80-xx".
func IsBoardModel(s string) bool {
	return boardModelRe.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}

// BoardNumber returns the trailing number of a board model string
// ("SR-JV80-12" -> 12), or 0 if s is not a board model. This number is
// the wave group ID the device sends for waves of that board (wave
// group 2 = EXP, wave group ID = board no., see
// doc/patch-edit-mode-structure.md).
func BoardNumber(model string) int {
	n, err := strconv.Atoi(strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(model)), "SR-JV80-"))))
	if err != nil {
		return 0
	}
	return n
}

// BoardModelForNumber returns the board model string for a board number
// (12 -> "SR-JV80-12"); the wave group ID of an EXP wave on the wire.
func BoardModelForNumber(n int) string {
	return fmt.Sprintf("SR-JV80-%02d", n)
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
