package widget

import (
	"math"
	"testing"

	"gioui.org/f32"
)

// eqPoints returns 4 EQ-like points bound to parameter keys, the way the
// patch editor binds the STEREO-EQ parameters: LOW/P1/P2/HIGH pairs of
// (freq, gain) with a Q on the peaking bands.
func eqPoints() []CurvePoint {
	return []CurvePoint{
		{Name: "LOW", XKey: "prm1", YKey: "prm2"},
		{Name: "P1", XKey: "prm5", YKey: "prm7", QKey: "prm6"},
		{Name: "P2", XKey: "prm8", YKey: "prm10", QKey: "prm9"},
		{Name: "HIGH", XKey: "prm3", YKey: "prm4"},
	}
}

// TestCurveDefaultsAndRoundTrip pins the initial state and the
// SetPoint/Point, SetQ/Q and SetByKey round-trips with range clamping.
func TestCurveDefaultsAndRoundTrip(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	if c.YZero != 64 {
		t.Errorf("YZero = %d, want 64 (mid of 0..127)", c.YZero)
	}
	for i := range c.Points {
		x, y := c.Point(i)
		if y != 64 {
			t.Errorf("point %d initial y = %d, want 64 (zero line)", i, y)
		}
		if c.Q(i) != 63 {
			t.Errorf("point %d initial q = %d, want 63 (mid of 0..127)", i, c.Q(i))
		}
		if x != 63 {
			t.Errorf("point %d initial x = %d, want 63 (mid of 0..127)", i, x)
		}
	}
	c.SetPoint(1, 30, 100)
	if x, y := c.Point(1); x != 30 || y != 100 {
		t.Errorf("Point(1) = (%d,%d), want (30,100)", x, y)
	}
	// clamping to the axis ranges
	c.SetPoint(1, 200, -5)
	if x, y := c.Point(1); x != 127 || y != 0 {
		t.Errorf("Point(1) after out-of-range set = (%d,%d), want (127,0)", x, y)
	}
	c.SetQ(2, 999)
	if c.Q(2) != 127 {
		t.Errorf("Q(2) = %d, want 127 (clamped)", c.Q(2))
	}
	// SetByKey routes x, y and q keys to the right point axis
	if !c.SetByKey("prm8", 55) || c.xs[2] != 55 {
		t.Errorf("SetByKey(prm8,55): x2 = %d, want 55", c.xs[2])
	}
	if !c.SetByKey("prm10", 90) || c.ys[2] != 90 {
		t.Errorf("SetByKey(prm10,90): y2 = %d, want 90", c.ys[2])
	}
	if !c.SetByKey("prm6", 12) || c.qs[1] != 12 {
		t.Errorf("SetByKey(prm6,12): q1 = %d, want 12", c.qs[1])
	}
	if c.SetByKey("nope", 1) {
		t.Error("SetByKey(nope,1) = true, want false")
	}
}

// curveDragSeq simulates a drag on point i: anchor at the first drag
// position, then apply the given per-event pixel deltas (mirrors the
// envelope tests).
func curveDragSeq(c *Curve, i int, iw, ih float32, deltas ...f32.Point) {
	c.beginDrag(i, 1)
	for _, d := range deltas {
		c.lastDrag = c.lastDrag.Add(d)
		c.dragBy(i, d.X, d.Y, iw, ih)
	}
}

// TestCurveDragMovesDeviceValues pins dragBy: with an inner screen of
// 127x127 px and a device range of 0..127, 1 px = 1 device unit; a drag
// right grows x, a drag up grows y, and OnChange fires with the point's
// x/y keys.
func TestCurveDragMovesDeviceValues(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(0, 10, 64)
	c.SetPoint(1, 60, 64)
	c.SetPoint(2, 100, 64)
	c.SetPoint(3, 120, 64)
	var got [][2]any
	c.OnChange = func(key string, value int) { got = append(got, [2]any{key, value}) }
	iw, ih := float32(127), float32(127)
	curveDragSeq(c, 1, iw, ih, f32.Pt(30, -10)) // 30px right, 10px up
	if x, y := c.Point(1); x != 90 || y != 74 {
		t.Errorf("Point(1) after drag = (%d,%d), want (90,74)", x, y)
	}
	want := [][2]any{{"prm5", 90}, {"prm7", 74}}
	if len(got) != len(want) {
		t.Fatalf("OnChange calls = %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("OnChange call %d = %v, want %v", i, got[i], w)
		}
	}
}

// TestCurveFixedXOnlyMovesY pins FixedX points (SPECTRUM bands): dragging
// moves the point only up/down in y; x stays fixed at the band frequency
// and no XKey OnChange fires (XKey is empty).
func TestCurveFixedXOnlyMovesY(t *testing.T) {
	points := []CurvePoint{
		{Name: "250", YKey: "prm1", FixedX: true, XDisp: 250},
		{Name: "8000", YKey: "prm8", FixedX: true, XDisp: 8000},
	}
	c := NewCurve("SPECTRUM", points, 0, 0, 0, 30)
	c.LogX = true
	c.DispMin, c.DispMax = 200, 8000
	c.SetPoint(0, 0, 15)
	c.SetPoint(1, 0, 15)
	var got []string
	c.OnChange = func(key string, value int) { got = append(got, key) }
	iw, ih := float32(127), float32(127)
	curveDragSeq(c, 0, iw, ih, f32.Pt(60, -20)) // far right + up
	// y: 15 + round(30*20/127) = 20; x must stay fixed
	if x, y := c.Point(0); x != 0 || y != 20 {
		t.Errorf("Point(0) after drag = (%d,%d), want (0,20): x fixed, y moved", x, y)
	}
	for _, k := range got {
		if k == "" {
			t.Errorf("OnChange fired with empty key (x moved on a FixedX point)")
		}
	}
	if len(got) != 1 || got[0] != "prm1" {
		t.Errorf("OnChange calls = %v, want [prm1] only", got)
	}
	// the fixed x position sits at the band frequency on the log axis:
	// 250 Hz of 200..8000 Hz vs the 8000 Hz point at the right edge
	n0 := c.normX(0, 0)
	n1 := c.normX(1, 0)
	want0 := (math.Log(250) - math.Log(200)) / (math.Log(8000) - math.Log(200))
	if math.Abs(n0-want0) > 1e-9 {
		t.Errorf("normX(0) = %v, want %v (250 Hz on the 200..8000 log axis)", n0, want0)
	}
	if n1 != 1 {
		t.Errorf("normX(1) = %v, want 1 (8000 Hz = right edge)", n1)
	}
}

// TestCurveDragXFree pins that a dragged point moves freely in x (it may
// pass its neighbours, like the knobs allow) and is clamped only to the
// axis ranges.
func TestCurveDragXFree(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(0, 20, 64)
	c.SetPoint(1, 60, 64)
	c.SetPoint(2, 100, 64)
	c.SetPoint(3, 120, 64)
	iw, ih := float32(127), float32(127)
	// drag point 1 far right past its neighbours: only XMax clamps
	curveDragSeq(c, 1, iw, ih, f32.Pt(200, 0))
	if x, _ := c.Point(1); x != 127 {
		t.Errorf("x1 after far-right drag = %d, want 127 (XMax, neighbours may be passed)", x)
	}
	// drag point 1 far left past its neighbours: only XMin clamps
	curveDragSeq(c, 1, iw, ih, f32.Pt(-400, 0))
	if x, _ := c.Point(1); x != 0 {
		t.Errorf("x1 after far-left drag = %d, want 0 (XMin)", x)
	}
	// y is clamped to the y range
	c.SetPoint(1, 60, 64)
	curveDragSeq(c, 1, iw, ih, f32.Pt(0, -200))
	if _, y := c.Point(1); y != 127 {
		t.Errorf("y1 after far-up drag = %d, want 127 (YMax)", y)
	}
}

// TestCurvePassesThroughPoints pins that the spline interpolates the
// points exactly: curveY at each point's x equals the point's y.
func TestCurvePassesThroughPoints(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(0, 10, 20)
	c.SetPoint(1, 50, 120)
	c.SetPoint(2, 80, 30)
	c.SetPoint(3, 120, 90)
	for i := range c.Points {
		x, y := c.Point(i)
		got := c.curveY(c.normX(i, x))
		if d := got - c.normY(y); d < -1e-9 || d > 1e-9 {
			t.Errorf("curveY at point %d = %.6f, want %.6f (point y)", i, got, c.normY(y))
		}
	}
}

// TestCurveEdgesFlat pins that outside the outermost points the curve
// runs flat at the edge point's y.
func TestCurveEdgesFlat(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(0, 30, 10)
	c.SetPoint(3, 100, 110)
	if got, want := c.curveY(-0.5), c.normY(10); got != want {
		t.Errorf("curveY(-0.5) = %v, want %v (flat left edge)", got, want)
	}
	if got, want := c.curveY(0), c.normY(10); got != want {
		t.Errorf("curveY(0) = %v, want %v", got, want)
	}
	if got, want := c.curveY(1.5), c.normY(110); got != want {
		t.Errorf("curveY(1.5) = %v, want %v (flat right edge)", got, want)
	}
}

// TestCurveQSteeperAroundPoint pins the Q semantics: the curve passes
// through every point, but the slope at a point grows with its Q — the
// higher Q, the steeper and sharper the curve around the point.
func TestCurveQSteeperAroundPoint(t *testing.T) {
	newC := func(q int) *Curve {
		c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
		c.SetPoint(0, 10, 10)
		c.SetPoint(1, 60, 120)
		c.SetPoint(2, 110, 100) // neighbours at different y so the tangent is non-zero
		c.SetPoint(3, 125, 60)
		c.SetQ(1, q)
		return c
	}
	// numeric slope of the curve at point 1
	slopeAt := func(c *Curve) float64 {
		nx := c.normX(1, c.xs[1])
		const e = 0.002
		return (c.curveY(nx+e) - c.curveY(nx-e)) / (2 * e)
	}
	low, high := newC(0), newC(127)
	sl, sh := slopeAt(low), slopeAt(high)
	if sl <= 0 || sh <= sl {
		t.Errorf("slope at P1: low Q = %.4f, high Q = %.4f, want 0 < low < high", sl, sh)
	}
	// the steepness scale itself maps QMin..QMax onto SteepMin..SteepMax
	if s := low.steep(1); s < 0.24 || s > 0.26 {
		t.Errorf("steep at QMin = %v, want ~0.25", s)
	}
	if s := high.steep(1); s < 1.49 || s > 1.51 {
		t.Errorf("steep at QMax = %v, want ~1.5", s)
	}
}

// TestCurveQSharpensPeak pins that Q shapes the curve around a peaking
// point even when its neighbours sit symmetrically below it (where a
// plain Catmull-Rom tangent would vanish): the slope at the peak grows
// with Q, and the curve still passes through the point.
func TestCurveQSharpensPeak(t *testing.T) {
	newC := func(q int) *Curve {
		c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
		c.SetPoint(0, 30, 64)
		c.SetPoint(1, 64, 127) // peak
		c.SetPoint(2, 100, 64)
		c.SetPoint(3, 120, 64)
		c.SetQ(1, q)
		return c
	}
	low, high := newC(0), newC(127)
	nx := low.normX(1, low.xs[1])
	const e = 0.02
	slope := func(c *Curve) float64 { return (c.curveY(nx+e) - c.curveY(nx-e)) / (2 * e) }
	sl, sh := slope(low), slope(high)
	if sl <= 0 || sh <= sl {
		t.Errorf("peak slope: low Q = %.4f, high Q = %.4f, want 0 < low < high", sl, sh)
	}
	if got, want := high.curveY(nx), high.normY(127); math.Abs(got-want) > 1e-9 {
		t.Errorf("curveY at peak = %v, want %v (passes through the point)", got, want)
	}
}

// TestCurveHitTestSelectsPressedHandle pins the press hit-test: a press
// at a handle's pixel position must select exactly that handle.
func TestCurveHitTestSelectsPressedHandle(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(0, 10, 20)
	c.SetPoint(1, 50, 120)
	c.SetPoint(2, 80, 30)
	c.SetPoint(3, 120, 90)
	g := curveGeomOf(smokeGtx(400, 200), c.zeroN())
	for i := range c.Points {
		press := g.px(c.normX(i, c.xs[i]), c.normY(c.ys[i]))
		if best := c.nearestHandle(g, press); best != i {
			t.Errorf("press at handle %d selected %d", i, best)
		}
	}
}

// TestCurveNudgeQ pins the scroll interaction: nudgeQ steps the Q device
// value of a point with a Q key, clamped to the Q range, and reports it
// through OnChange; points without a Q key are ignored.
func TestCurveNudgeQ(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetQ(1, 63)
	var got [][2]any
	c.OnChange = func(key string, value int) { got = append(got, [2]any{key, value}) }
	c.nudgeQ(1, 5)
	if c.Q(1) != 68 {
		t.Errorf("Q(1) after +5 = %d, want 68", c.Q(1))
	}
	if len(got) != 1 || got[0] != [2]any{"prm6", 68} {
		t.Errorf("OnChange = %v, want [[prm6 68]]", got)
	}
	c.nudgeQ(1, 1000)
	if c.Q(1) != 127 {
		t.Errorf("Q(1) after +1000 = %d, want 127 (clamped)", c.Q(1))
	}
	c.nudgeQ(0, 1) // LOW has no Q key
	if c.Q(0) != 63 {
		t.Errorf("Q(0) changed to %d, want 63 (no Q key)", c.Q(0))
	}
}

// TestCurveLogXMapping pins the logarithmic frequency axis: with LogX and
// an axis of 20..20000 Hz, a point whose device range maps geometrically
// onto 200..1000 Hz sits at log(200/20)/log(20000/20) at value 0 and at
// log(1000/20)/log(20000/20) at value 127, and denormX inverts normX.
func TestCurveLogXMapping(t *testing.T) {
	pts := []CurvePoint{
		{Name: "LOW", XKey: "lf", YKey: "lg", XDispMin: 200, XDispMax: 1000},
		{Name: "P1", XKey: "p1f", YKey: "p1g", QKey: "p1q", XDispMin: 20, XDispMax: 20000},
		{Name: "HIGH", XKey: "hf", YKey: "hg", XDispMin: 1250, XDispMax: 8000},
	}
	c := NewCurve("EQ", pts, 0, 127, 0, 127)
	c.LogX = true
	c.DispMin, c.DispMax = 20, 20000
	axis := math.Log(20000.0/20.0)
	at := func(disp float64) float64 { return math.Log(disp/20.0) / axis }
	if got, want := c.normX(0, 0), at(200); math.Abs(got-want) > 1e-12 {
		t.Errorf("normX(LOW, 0) = %v, want %v (200 Hz)", got, want)
	}
	if got, want := c.normX(0, 127), at(1000); math.Abs(got-want) > 1e-12 {
		t.Errorf("normX(LOW, 127) = %v, want %v (1000 Hz)", got, want)
	}
	// the peaking band spans the whole axis
	if got, want := c.normX(1, 0), 0.0; math.Abs(got-want) > 1e-12 {
		t.Errorf("normX(P1, 0) = %v, want 0 (20 Hz)", got)
	}
	if got, want := c.normX(1, 127), 1.0; math.Abs(got-want) > 1e-12 {
		t.Errorf("normX(P1, 127) = %v, want 1 (20 kHz)", got)
	}
	// the high shelf sits right of the low shelf on the axis
	if c.normX(2, 0) <= c.normX(0, 127) {
		t.Errorf("HIGH at 1250 Hz (%.3f) not right of LOW at 1000 Hz (%.3f)", c.normX(2, 0), c.normX(0, 127))
	}
	// round-trip through denormX
	for _, v := range []int{0, 1, 7, 63, 64, 100, 127} {
		got := c.denormX(0, c.normX(0, v))
		if math.Abs(float64(got-v)) > 1 {
			t.Errorf("denormX(normX(LOW, %d)) = %d, want ~%d", v, got, v)
		}
	}
	// points are drawn in x order even if their indices are not sorted by x
	c.SetPoint(0, 127, 64) // LOW at 1000 Hz
	c.SetPoint(1, 0, 64)   // P1 at 20 Hz
	if o := c.sorted(); o[0] != 1 || o[1] != 0 {
		t.Errorf("sorted() = %v, want P1 before LOW", o)
	}
}

// TestCurveXTicksSnap pins the discrete x positions: with XTicks, each
// wire value sits exactly at its tick's axis position, denormX snaps to
// the nearest tick, and dragging a point in x jumps between the discrete
// wire values.
func TestCurveXTicksSnap(t *testing.T) {
	pts := []CurvePoint{
		{Name: "LOW", XKey: "lf", YKey: "lg", XMin: 0, XMax: 1, XTicks: []float64{200, 400}},
		{Name: "P1", XKey: "pf", YKey: "pg", QKey: "pq", XMin: 0, XMax: 2, XTicks: []float64{200, 1000, 8000}, QTicks: []float64{0.5, 2, 9}},
	}
	c := NewCurve("EQ", pts, 0, 2, 0, 30)
	c.LogX = true
	c.DispMin, c.DispMax = 200, 8000
	// wire 0 -> 200 Hz = left edge, wire 2 -> 8000 Hz = right edge
	if got := c.normX(1, 0); got != 0 {
		t.Errorf("normX(P1, 0) = %v, want 0 (200 Hz at left edge)", got)
	}
	if got := c.normX(1, 2); got != 1 {
		t.Errorf("normX(P1, 2) = %v, want 1 (8 kHz at right edge)", got)
	}
	// LOW wire 1 -> 400 Hz sits at log(2)/log(40) of the axis
	want := math.Log(400.0/200.0) / math.Log(8000.0/200.0)
	if got := c.normX(0, 1); math.Abs(got-want) > 1e-12 {
		t.Errorf("normX(LOW, 1) = %v, want %v (400 Hz)", got, want)
	}
	// denormX snaps to the nearest tick: 0.45 of the axis is closest to
	// 1000 Hz (log(5)/log(40) = 0.436)
	if got := c.denormX(1, 0.45); got != 1 {
		t.Errorf("denormX(P1, 0.45) = %d, want 1 (nearest tick 1000 Hz)", got)
	}
	// dragging in x jumps to the discrete wire values
	c.SetPoint(0, 0, 15)
	c.SetPoint(1, 0, 15)
	curveDragSeq(c, 1, 100, 100, f32.Pt(40, 0)) // nx 0 -> 0.4, snaps to tick 1 (1000 Hz)
	if c.xs[1] != 1 {
		t.Errorf("x after drag = %d, want 1 (snapped to 1000 Hz tick)", c.xs[1])
	}
	// QTicks: steepness interpolates logarithmically between the Q factors
	c.SetQ(1, 0)
	if s := c.steep(1); math.Abs(s-0.25) > 1e-9 {
		t.Errorf("steep at Q=0.5 = %v, want 0.25", s)
	}
	c.SetQ(1, 2)
	if s := c.steep(1); math.Abs(s-1.5) > 1e-9 {
		t.Errorf("steep at Q=9 = %v, want 1.5", s)
	}
}

// TestCurveDragAccumulates pins that consecutive small deltas
// accumulate to the same result as one big delta.
func TestCurveDragAccumulates(t *testing.T) {
	c := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c.SetPoint(1, 60, 64)
	iw, ih := float32(818), float32(224) // 1px < 1 device unit
	curveDragSeq(c, 1, iw, ih,
		f32.Pt(10, 0), f32.Pt(10, 0), f32.Pt(10, 0),
	)
	c2 := NewCurve("EQ", eqPoints(), 0, 127, 0, 127)
	c2.SetPoint(1, 60, 64)
	curveDragSeq(c2, 1, iw, ih, f32.Pt(30, 0))
	if c.xs[1] != c2.xs[1] {
		t.Errorf("3x10px drag x = %d, 1x30px drag x = %d, want equal", c.xs[1], c2.xs[1])
	}
}
