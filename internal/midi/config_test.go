package midi

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	path := writeTempConfig(t, "# comment\nmidi:\n  out: JV1080\n  in: JV1080\n  outnum: 1\n  innum: 2\n  synthdevid: \"0x10\"\nexpansion:\n  XP-C: SR-JV80-12\n")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	want := Config{Out: "JV1080", In: "JV1080", OutNum: 1, InNum: 2, SynthDevID: "0x10"}
	if cfg != want {
		t.Errorf("LoadConfig = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigNoMidiSection(t *testing.T) {
	// A config file with only other sections (e.g. expansion) yields
	// the zero Config and no error.
	cfg, err := LoadConfig(writeTempConfig(t, "expansion:\n  XP-C: SR-JV80-12\n"))
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg != (Config{}) {
		t.Errorf("LoadConfig = %+v, want zero Config", cfg)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("missing file: err = nil, want error")
	}
	if _, err := LoadConfig(writeTempConfig(t, "midi: [not, a, map]\n")); err == nil {
		t.Error("invalid YAML: err = nil, want error")
	}
}
