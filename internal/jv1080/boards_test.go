package jv1080

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBoardName(t *testing.T) {
	if name, ok := BoardName("SR-JV80-12"); !ok || name != "Hip Hop Collection" {
		t.Errorf("BoardName(SR-JV80-12) = %q, %v, want %q, true", name, ok, "Hip Hop Collection")
	}
	if name, ok := BoardName("SR-JV80-01"); !ok || name != "Pop Collection" {
		t.Errorf("BoardName(SR-JV80-01) = %q, %v, want %q, true", name, ok, "Pop Collection")
	}
	if _, ok := BoardName("SR-JV80-42"); ok {
		t.Error("BoardName(SR-JV80-42) ok = true, want false (unknown model)")
	}
	if _, ok := BoardName("SR-JV80-1"); ok {
		t.Error("BoardName(SR-JV80-1) ok = true, want false (bad format)")
	}
	if name, ok := BoardName("SR-JV80-99"); !ok || name != "Experience III" {
		t.Errorf("BoardName(SR-JV80-99) = %q, %v, want %q, true", name, ok, "Experience III")
	}
}

func TestBoardRegistry(t *testing.T) {
	if len(expansionBoards) != 22 {
		t.Errorf("registered boards = %d, want 22 (SR-JV80-01..19, 97..99)", len(expansionBoards))
	}
	for model, b := range expansionBoards {
		if b.Model != model {
			t.Errorf("board %q has Model %q", model, b.Model)
		}
		if b.Name == "" {
			t.Errorf("board %q has empty Name", model)
		}
		if len(b.Patches) > ExpansionPatchCount {
			t.Errorf("board %q has %d patches, want at most %d", model, len(b.Patches), ExpansionPatchCount)
		}
		if len(b.Waves) != 0 && len(b.Waves) != 255 {
			t.Errorf("board %q has %d waves, want 0 or 255", model, len(b.Waves))
		}
	}
	if _, ok := Board("SR-JV80-42"); ok {
		t.Error("Board(SR-JV80-42) ok = true, want false (unknown model)")
	}
}

func TestBoardPatches(t *testing.T) {
	p := BoardPatches("SR-JV80-12")
	if len(p) != ExpansionPatchCount {
		t.Fatalf("BoardPatches(SR-JV80-12) len = %d, want %d", len(p), ExpansionPatchCount)
	}
	for i, name := range p {
		if name == "" {
			t.Errorf("SR-JV80-12 patch %03d has empty name", i+1)
		}
	}
	want := map[int]string{
		1: "Phat Boyz", 136: "Happy Piano", 151: "Arrpy Synth", 152: "JUNO Pluck",
		193: "1234 x4", 226: "Mr.Underhill", 255: "Tom Menu", 256: "Perc. Menu",
	}
	for n, w := range want {
		if p[n-1] != w {
			t.Errorf("SR-JV80-12 patch %03d = %q, want %q", n, p[n-1], w)
		}
	}
	// SR-JV80-08 holds 255 patches (verified on the device), not 256.
	p8 := BoardPatches("SR-JV80-08")
	if len(p8) != 255 {
		t.Fatalf("BoardPatches(SR-JV80-08) len = %d, want 255", len(p8))
	}
	for i, name := range p8 {
		if name == "" {
			t.Errorf("SR-JV80-08 patch %03d has empty name", i+1)
		}
	}
	want8 := map[int]string{1: "Blues Perc", 152: "Tramp Wurly", 255: "33 RPM"}
	for n, w := range want8 {
		if p8[n-1] != w {
			t.Errorf("SR-JV80-08 patch %03d = %q, want %q", n, p8[n-1], w)
		}
	}
	// boards without a transcribed listing have no patch names
	for _, m := range []string{"SR-JV80-01", "SR-JV80-19", "SR-JV80-99"} {
		if got := BoardPatches(m); got != nil {
			t.Errorf("BoardPatches(%s) = %d entries, want nil", m, len(got))
		}
	}
	if got := BoardPatches("SR-JV80-42"); got != nil {
		t.Errorf("BoardPatches(unknown) = %v, want nil", got)
	}
}

func TestBoardPatchCount(t *testing.T) {
	cases := map[string]int{
		"SR-JV80-08": 255,                 // transcribed, 255 patches
		"SR-JV80-12": ExpansionPatchCount, // transcribed, 256 patches
		"SR-JV80-01": ExpansionPatchCount, // not transcribed -> fallback
		"SR-JV80-42": ExpansionPatchCount, // unknown model -> fallback
	}
	for model, want := range cases {
		if got := BoardPatchCount(model); got != want {
			t.Errorf("BoardPatchCount(%q) = %d, want %d", model, got, want)
		}
	}
}

func TestBoardWaves(t *testing.T) {
	b, ok := Board("SR-JV80-12")
	if !ok {
		t.Fatal("Board(SR-JV80-12) not found")
	}
	if len(b.Waves) != 255 {
		t.Fatalf("SR-JV80-12 waves len = %d, want 255", len(b.Waves))
	}
	want := map[int]string{1: "Phrase MENU1", 46: "108:Gargle", 152: "Hip Kick", 255: "TR727Quijada"}
	for n, w := range want {
		if b.Waves[n-1] != w {
			t.Errorf("SR-JV80-12 wave %03d = %q, want %q", n, b.Waves[n-1], w)
		}
	}
	b8, ok := Board("SR-JV80-08")
	if !ok {
		t.Fatal("Board(SR-JV80-08) not found")
	}
	if len(b8.Waves) != 255 {
		t.Fatalf("SR-JV80-08 waves len = %d, want 255", len(b8.Waves))
	}
	// 166 and 169 pin the corrections of the PDF's typos (see
	// waves_sr_jv80_08.go).
	want8 := map[int]string{1: "B3 1 A", 166: "Wurly 1 f C", 169: "Wurly 2 p C", 255: "RecordNoise"}
	for n, w := range want8 {
		if b8.Waves[n-1] != w {
			t.Errorf("SR-JV80-08 wave %03d = %q, want %q", n, b8.Waves[n-1], w)
		}
	}
	// boards without a transcribed wave listing have no wave names
	for _, m := range []string{"SR-JV80-01", "SR-JV80-19", "SR-JV80-99"} {
		if b, _ := Board(m); len(b.Waves) != 0 {
			t.Errorf("board %s has %d waves, want 0", m, len(b.Waves))
		}
	}
}

func TestBoardNumber(t *testing.T) {
	cases := map[string]int{"SR-JV80-01": 1, "SR-JV80-12": 12, "sr-jv80-16": 16, "SR-JV80-99": 99, "SR-JV80-42": 42, "": 0, "JV-80": 0}
	for model, want := range cases {
		if got := BoardNumber(model); got != want {
			t.Errorf("BoardNumber(%q) = %d, want %d", model, got, want)
		}
	}
	if got := BoardModelForNumber(12); got != "SR-JV80-12" {
		t.Errorf("BoardModelForNumber(12) = %q, want SR-JV80-12", got)
	}
	if n := BoardNumber(BoardModelForNumber(97)); n != 97 {
		t.Errorf("BoardNumber(BoardModelForNumber(97)) = %d, want 97", n)
	}
}

func TestIsBoardModel(t *testing.T) {
	for _, s := range []string{"SR-JV80-01", "sr-jv80-12", " SR-JV80-16 "} {
		if !IsBoardModel(s) {
			t.Errorf("IsBoardModel(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "SR-JV80-1", "SR-JV80-123", "SR-XP-01", "JV-80"} {
		if IsBoardModel(s) {
			t.Errorf("IsBoardModel(%q) = true, want false", s)
		}
	}
}

func TestExpansionBank(t *testing.T) {
	want := map[string]Bank{
		"XP-A": BankExpA, "XP-B": BankExpB, "XP-C": BankExpC, "XP-D": BankExpD,
		"xp-c": BankExpC, // case-insensitive
	}
	for label, bank := range want {
		got, ok := ExpansionBank(label)
		if !ok || got != bank {
			t.Errorf("ExpansionBank(%q) = %v, %v, want %v, true", label, got, ok, bank)
		}
	}
	if _, ok := ExpansionBank("XP-E"); ok {
		t.Error("ExpansionBank(XP-E) ok = true, want false")
	}
	for _, b := range ExpansionSlots {
		if !IsExpansionBank(b) {
			t.Errorf("IsExpansionBank(%v) = false, want true", b)
		}
	}
	for _, b := range []Bank{BankUser, BankPresetA, BankGM, BankCardA, BankCardB} {
		if IsExpansionBank(b) {
			t.Errorf("IsExpansionBank(%v) = true, want false", b)
		}
	}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadExpansionConfig(t *testing.T) {
	path := writeTempConfig(t, "# comment\nexpansion:\n  XP-A: SR-JV80-12\n  xp-c: sr-jv80-04\n")
	cfg, err := LoadExpansionConfig(path)
	if err != nil {
		t.Fatalf("LoadExpansionConfig: %v", err)
	}
	if len(cfg) != 2 {
		t.Fatalf("config = %v, want 2 entries", cfg)
	}
	if cfg[BankExpA] != "SR-JV80-12" {
		t.Errorf("XP-A = %q, want SR-JV80-12", cfg[BankExpA])
	}
	if cfg[BankExpC] != "SR-JV80-04" {
		t.Errorf("XP-C = %q, want SR-JV80-04 (normalized to upper case)", cfg[BankExpC])
	}
}

func TestLoadExpansionConfigEmpty(t *testing.T) {
	cfg, err := LoadExpansionConfig(writeTempConfig(t, "# nothing configured\n"))
	if err != nil {
		t.Fatalf("LoadExpansionConfig: %v", err)
	}
	if len(cfg) != 0 {
		t.Errorf("config = %v, want empty", cfg)
	}
}

func TestLoadExpansionConfigIgnoresMidiSection(t *testing.T) {
	// Config files also carry a "midi" section (see internal/midi/config.go);
	// the expansion loader must ignore it.
	path := writeTempConfig(t, "midi:\n  out: JV1080\n  synthdevid: \"0x10\"\nexpansion:\n  XP-C: SR-JV80-12\n")
	cfg, err := LoadExpansionConfig(path)
	if err != nil {
		t.Fatalf("LoadExpansionConfig: %v", err)
	}
	if len(cfg) != 1 || cfg[BankExpC] != "SR-JV80-12" {
		t.Errorf("config = %v, want only XP-C: SR-JV80-12", cfg)
	}
}

func TestLoadExpansionConfigErrors(t *testing.T) {
	if _, err := LoadExpansionConfig(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("missing file: err = nil, want error")
	}
	if _, err := LoadExpansionConfig(writeTempConfig(t, "expansion: [not, a, map]\n")); err == nil {
		t.Error("invalid YAML: err = nil, want error")
	}
	if _, err := LoadExpansionConfig(writeTempConfig(t, "expansion:\n  XP-E: SR-JV80-01\n")); err == nil {
		t.Error("unknown slot XP-E: err = nil, want error")
	}
	if _, err := LoadExpansionConfig(writeTempConfig(t, "expansion:\n  XP-A: SOMETHING-ELSE\n")); err == nil {
		t.Error("invalid model: err = nil, want error")
	}
}
