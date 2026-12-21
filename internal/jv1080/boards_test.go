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
	if _, ok := BoardName("SR-JV80-99"); ok {
		t.Error("BoardName(SR-JV80-99) ok = true, want false (unknown model)")
	}
	if _, ok := BoardName("SR-JV80-1"); ok {
		t.Error("BoardName(SR-JV80-1) ok = true, want false (bad format)")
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
