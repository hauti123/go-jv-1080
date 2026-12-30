package widget

import (
	"testing"

	"gioui.org/f32"
)

func TestEnvelopePointRoundTrip(t *testing.T) {
	e := NewEnvelope("PITCH ENV T1",
		[4]string{"patch/temp/tone/1/pitch/t1", "patch/temp/tone/1/pitch/t2", "patch/temp/tone/1/pitch/t3", "patch/temp/tone/1/pitch/t4"},
		[4]string{"patch/temp/tone/1/pitch/l1", "patch/temp/tone/1/pitch/l2", "patch/temp/tone/1/pitch/l3", "patch/temp/tone/1/pitch/l4"})
	// ordered values round-trip exactly
	e.SetAll([4]int{10, 40, 80, 120}, [4]int{-63, -10, 20, 63})
	for i := 0; i < 4; i++ {
		gt, gl := e.Point(i)
		wantT := [4]int{10, 40, 80, 120}[i]
		wantL := [4]int{-63, -10, 20, 63}[i]
		if gt != wantT || gl != wantL {
			t.Errorf("point %d: got (%d,%d), want (%d,%d)", i, gt, gl, wantT, wantL)
		}
	}
	// single SetPoint also round-trips when it does not cross a neighbour
	e.SetPoint(2, 90, 30)
	if gt, gl := e.Point(2); gt != 90 || gl != 30 {
		t.Errorf("SetPoint(2,90,30) -> (%d,%d)", gt, gl)
	}
}

func TestEnvelopeXOrderPreserved(t *testing.T) {
	e := NewEnvelope("ENV", [4]string{"a", "b", "c", "d"}, [4]string{"e", "f", "g", "h"})
	e.SetAll([4]int{100, 10, 10, 10}, [4]int{0, 0, 0, 0})
	// cumulative x positions must be non-decreasing
	for i := 1; i < 4; i++ {
		if e.points[i].X < e.points[i-1].X {
			t.Errorf("x order violated: p[%d].X=%v < p[%d].X=%v", i, e.points[i].X, i-1, e.points[i-1].X)
		}
	}
	// and the relative times decode to the clamped segments
	got := e.times
	if got[0] != 100 || got[1] != 10 {
		t.Errorf("times() = %v, want first segments [100 10 ...]", got)
	}
}

func TestEnvelopeOnChangeKeys(t *testing.T) {
	e := NewEnvelope("ENV", [4]string{"tk0", "tk1", "tk2", "tk3"}, [4]string{"lk0", "lk1", "lk2", "lk3"})
	var gotT, gotL string
	var tv, lv int
	e.OnChange = func(timeKey string, timeVal int, levelKey string, levelVal int) {
		gotT, tv, gotL, lv = timeKey, timeVal, levelKey, levelVal
	}
	e.SetPoint(2, 90, 30)
	e.emit(2)
	if gotT != "tk2" || gotL != "lk2" || tv != 90 || lv != 30 {
		t.Errorf("emit(2) = %q %d %q %d, want tk2 90 lk2 30", gotT, tv, gotL, lv)
	}
}

// TestEnvelopeLevelRange pins the configurable level range (issue #45):
// levels clamp into LevelMin..LevelMax and the y mapping spans the range
// (default -63..+63: level 0 at mid height; 0..127: level 0 at the bottom).
func TestEnvelopeLevelRange(t *testing.T) {
	e := NewEnvelope("ENV", [4]string{"t0", "t1", "t2", "t3"}, [4]string{"l0", "l1", "l2", "l3"})
	// default range -63..+63: level 0 maps to mid height
	if y := e.levelY(0); y < 0.49 || y > 0.51 {
		t.Errorf("default range levelY(0) = %v, want ~0.5", y)
	}
	e.SetLevelRange(0, 127)
	if y := e.levelY(0); y != 0 {
		t.Errorf("0..127 range levelY(0) = %v, want 0 (bottom)", y)
	}
	if y := e.levelY(127); y != 1 {
		t.Errorf("0..127 range levelY(127) = %v, want 1 (top)", y)
	}
	// levels clamp into the new range on write
	e.SetPoint(0, 10, 200)
	if _, lv := e.Point(0); lv != 127 {
		t.Errorf("SetPoint level 200 in 0..127 = %d, want 127", lv)
	}
	e.SetPoint(0, 10, -5)
	if _, lv := e.Point(0); lv != 0 {
		t.Errorf("SetPoint level -5 in 0..127 = %d, want 0", lv)
	}
	// SetLevelRange clamps already stored levels
	e.SetLevelRange(-63, 63)
	e.SetPoint(1, 10, 100)
	e.SetLevelRange(0, 127)
	if _, lv := e.Point(1); lv != 63 {
		t.Errorf("stored level after range change = %d, want 63 (clamped)", lv)
	}
}

// TestEnvelopeUnboundLevel pins the unbound level key (issue #45): an empty
// LevelKeys[i] fixes the point's level at the release target 0 (clamped into
// the level range); the point moves in x only and emits an empty level key.
func TestEnvelopeUnboundLevel(t *testing.T) {
	e := NewEnvelope("ENV", [4]string{"t0", "t1", "t2", "t3"}, [4]string{"l0", "l1", "l2", ""})
	e.SetLevelRange(0, 127) // TVA range; release target 0
	// SetPoint/SetAll cannot move the unbound level
	e.SetPoint(3, 50, 99)
	if tv, lv := e.Point(3); tv != 50 || lv != 0 {
		t.Errorf("Point(3) = (%d,%d), want (50,0) — unbound level fixed at 0", tv, lv)
	}
	e.SetAll([4]int{10, 20, 30, 40}, [4]int{5, 6, 7, 100})
	if _, lv := e.Point(3); lv != 0 {
		t.Errorf("SetAll unbound level = %d, want 0", lv)
	}
	// y-drag does not move the unbound level, x-drag still changes the time
	e.beginDrag(3, 1, f32.Pt(0, 0))
	e.dragBy(3, 10, -50, float32(envMaxTime), 126)
	if tv, lv := e.Point(3); tv != 50 || lv != 0 {
		t.Errorf("after drag Point(3) = (%d,%d), want (50,0)", tv, lv)
	}
	// emit passes the empty level key through
	var gotL string
	e.OnChange = func(timeKey string, timeVal int, levelKey string, levelVal int) {
		gotL = levelKey
	}
	e.emit(3)
	if gotL != "" {
		t.Errorf("emit(3) level key = %q, want empty", gotL)
	}
}
