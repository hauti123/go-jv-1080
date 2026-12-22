package widget

import (
	"testing"

	"gioui.org/f32"
)

func TestFaderSetClamps(t *testing.T) {
	f := NewFader(FaderVertical, "LEV", "patch/temp/common/level", 0, 127)
	f.Set(200)
	if f.Value() != 127 {
		t.Fatalf("Set(200) = %d, want 127", f.Value())
	}
	f.Set(-5)
	if f.Value() != 0 {
		t.Fatalf("Set(-5) = %d, want 0", f.Value())
	}
	f.Set(64)
	if f.Value() != 64 {
		t.Fatalf("Set(64) = %d, want 64", f.Value())
	}
}

func TestFaderSetDoesNotCallOnChange(t *testing.T) {
	f := NewFader(FaderVertical, "", "", 0, 127)
	called := false
	f.OnChange = func(v int) { called = true }
	f.Set(10)
	if called {
		t.Fatal("Set must not call OnChange")
	}
}

func TestFaderSetCallsOnChange(t *testing.T) {
	f := NewFader(FaderVertical, "", "", 0, 127)
	var got int
	f.OnChange = func(v int) { got = v }
	f.set(42)
	if got != 42 || f.Value() != 42 {
		t.Fatalf("set(42): OnChange got %d, value %d", got, f.Value())
	}
	// same value again: no second call
	got = -1
	f.set(42)
	if got != -1 {
		t.Fatalf("set with unchanged value called OnChange(%d)", got)
	}
	// clamped through set
	f.set(1000)
	if f.Value() != 127 || got != 127 {
		t.Fatalf("set(1000): value %d, OnChange %d, want 127/127", f.Value(), got)
	}
}

func TestFaderValueAtVertical(t *testing.T) {
	f := NewFader(FaderVertical, "", "", 0, 127)
	w, h := 20, 104 // groove spans y = 3..101
	cases := []struct {
		y    float32
		want int
	}{
		{3, 127},   // top = max
		{101, 0},   // bottom = min
		{52, 64},   // middle: frac 0.5, round(0.5*127) = 64
		{0, 127},   // above the groove clamps to max
		{200, 0},   // below the groove clamps to min
	}
	for _, c := range cases {
		if got := f.valueAt(f32.Pt(10, c.y), w, h); got != c.want {
			t.Errorf("valueAt(y=%v) = %d, want %d", c.y, got, c.want)
		}
	}
}

func TestFaderValueAtHorizontal(t *testing.T) {
	f := NewFader(FaderHorizontal, "", "", -64, 63)
	w, h := 104, 12 // groove spans x = 3..101
	cases := []struct {
		x    float32
		want int
	}{
		{3, -64},   // left = min
		{101, 63},  // right = max
		{52, 0},    // middle: frac 0.5, -64 + round(0.5*127) = 0
		{0, -64},   // left of the groove clamps to min
		{200, 63},  // right of the groove clamps to max
	}
	for _, c := range cases {
		if got := f.valueAt(f32.Pt(c.x, 6), w, h); got != c.want {
			t.Errorf("valueAt(x=%v) = %d, want %d", c.x, got, c.want)
		}
	}
}

func TestFaderNewSwapsRange(t *testing.T) {
	f := NewFader(FaderVertical, "", "", 127, 0)
	if f.Min != 0 || f.Max != 127 {
		t.Fatalf("NewFader(min=127, max=0) = %d..%d, want 0..127", f.Min, f.Max)
	}
}
