package jv1080

import "testing"

func TestEFXTypes(t *testing.T) {
	if len(EFXTypes) != EFXTypeCount || EFXTypeCount != 40 {
		t.Fatalf("EFXTypes len = %d, EFXTypeCount = %d, want 40/40", len(EFXTypes), EFXTypeCount)
	}
	if EFXTypes[0] != "STEREO-EQ" || EFXTypes[1] != "OVERDRIVE" || EFXTypes[39] != "CHORUS/FLANGER" {
		t.Errorf("boundary names wrong: %q %q %q", EFXTypes[0], EFXTypes[1], EFXTypes[39])
	}
	// clamped access
	if EFXTypeName(-5) != EFXTypes[0] || EFXTypeName(99) != EFXTypes[39] {
		t.Errorf("EFXTypeName clamping broken: %q %q", EFXTypeName(-5), EFXTypeName(99))
	}
}

func TestEFXParamNames(t *testing.T) {
	// type 0 STEREO-EQ: 11 used params
	names := EFXParamNames(0)
	if names[0] != "LOW FREQ" || names[10] != "LEVEL" || names[11] != "" {
		t.Errorf("STEREO-EQ params = %q..%q, last %q", names[0], names[10], names[11])
	}
	// type 17 MODULATION-DELAY uses all 12
	names = EFXParamNames(17)
	for i, n := range names {
		if n == "" {
			t.Errorf("MODULATION-DELAY PRM%d empty, want all 12 used", i+1)
		}
	}
	if names[11] != "LEVEL" {
		t.Errorf("MODULATION-DELAY PRM12 = %q, want LEVEL", names[11])
	}
	// referred combined types match their base types: 28 = 25, 37 = 34, 39 = 36
	if EFXParamNames(28) != EFXParamNames(25) {
		t.Errorf("DISTORTION->CHORUS params differ from OVERDRIVE->CHORUS")
	}
	if EFXParamNames(37) != EFXParamNames(34) {
		t.Errorf("CHORUS/DELAY params differ from CHORUS->DELAY")
	}
	if EFXParamNames(39) != EFXParamNames(36) {
		t.Errorf("CHORUS/FLANGER params differ from CHORUS->FLANGER")
	}
	// clamping
	if EFXParamNames(99) != EFXParamNames(39) {
		t.Errorf("EFXParamNames(99) not clamped to type 39")
	}
}
