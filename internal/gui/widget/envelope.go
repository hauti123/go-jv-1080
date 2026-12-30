package widget

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"go-jv-1080/internal/util"
)

// Envelope is the 4-point envelope editor of the gui-proto ENV-4 GENERATOR
// panel: a green-on-black screen with a grid, the envelope line with area
// fill and four draggable handles. Each handle i is bound to a time key
// TimeKeys[i] and a level key LevelKeys[i] (path-like device parameter keys,
// e.g. "patch/temp/tone/1/pitch/t1" and ".../l1"); dragging a handle sends
// both values through OnChange.
//
// Issue #45 rework — the curve model follows the JV-1080 envelope
// (doc/patch-edit-mode.md: "T2 controls the time from L1 until L2 is
// reached"):
//
//	KEY ON                                        KEY OFF
//	  |                                              |
//	  v                                              v
//	  0 ──T1──> L1 ──T2──> L2 ──T3──> L3 ══ sustain ══┐
//	 (t=0, level 0)                  (fixed length,   └──T4──> L4
//	                                   level held)        (or 0)
//
// The curve starts at t=0 at UI level 0 (key on), reaches L1/L2/L3 over
// T1/T2/T3, holds L3 for a fixed-length sustain segment (the time the
// player holds the key — display only, the device has no parameter for
// it), and runs the T4 release to L4 after key off. An empty LevelKeys[i]
// leaves point i's level unbound: it is fixed at the release target 0
// (the TVA has no L4 parameter, its release returns to 0). Vertical
// KEY ON / KEY OFF marker lines sit at t=0 and at the end of the sustain
// segment.
//
// The x position of a point encodes the cumulative time (0-127 per segment
// plus the fixed sustain) over the total span envMaxTime, the y position
// the level in the configurable range LevelMin..LevelMax (pitch: -63..+63,
// tvf/tva: 0..127; default -63..+63).
//
// Interaction (same as gui-proto): drag the points freely in x/y (x order
// is preserved), double-click a point resets it to its default. Points
// with an unbound level key move in x only.
type Envelope struct {
	Title string // mandatory, written below the screen

	// TimeKeys and LevelKeys bind the 4 points to device parameters;
	// both must have length 4. An empty LevelKeys[i] leaves the level
	// of point i unbound (fixed at the release target 0).
	TimeKeys  [4]string
	LevelKeys [4]string

	// LevelMin and LevelMax are the UI level range (default -63..+63;
	// set with SetLevelRange, e.g. 0..127 for the tvf/tva envelopes).
	LevelMin, LevelMax int

	// OnChange is called with (timeKey, timeVal, levelKey, levelVal)
	// whenever the user moves a point. Time values are 0-127, level
	// values are in the LevelMin..LevelMax range. levelKey is "" for
	// points with an unbound level.
	OnChange func(timeKey string, timeVal int, levelKey string, levelVal int)

	// times/levels are the device values (relative times 0-127, levels
	// in the level range); points holds the derived pixel positions.
	times    [4]int
	levels   [4]int
	points   [4]f32.Point // x: cumulative time 0..1, y: level 0..1 (top = LevelMax)
	keyOff   f32.Point    // end of the sustain segment (KEY OFF marker)
	defaults [4]f32.Point
	active   int

	dragging    bool
	dragIdx     int
	pointerID   pointer.ID
	lastDrag    f32.Point // position of the previous drag event (same frame as current)
	haveLast    bool
	accTF       float32 // accumulated time delta since press, in device units (float; rounded only when applied)
	accLF       float32 // accumulated level delta since press, in device units
	startTimes  [4]int
	startLevels [4]int
}

const (
	envMinX = 0.02
	envMaxX = 0.98
)

var envNames = [4]string{"T1", "T2", "T3", "T4"}

// NewEnvelope returns an envelope widget with the given title and
// parameter key bindings, starting at the proto defaults
// (attack peak, decay to sustain, release).
func NewEnvelope(title string, timeKeys, levelKeys [4]string) *Envelope {
	e := &Envelope{Title: title, TimeKeys: timeKeys, LevelKeys: levelKeys, LevelMin: -63, LevelMax: 63}
	// defaults (proto shape): attack peak, decay to sustain, release
	e.times = [4]int{71, 81, 152, 122} // cumulative 71/152/304/426 of 508
	e.levels = [4]int{63, 19, 19, -63}
	e.relayout()
	e.defaults = e.points
	return e
}

// envMaxSum is the maximum sum of the four relative envelope times (each
// 0-127); the setTime clamp keeps the sum within this span.
const envMaxSum = 4 * 127

// envSustainTime is the fixed length of the sustain segment (issue #45):
// the segment at level L3 between the end of T3 and the start of the T4
// release represents the time the player holds the key. It is display
// only — the device has no parameter for it.
const envSustainTime = 64

// envMaxTime is the total time span of the envelope screen: the four time
// parameters plus the fixed sustain segment.
const envMaxTime = envMaxSum + envSustainTime

// SetLevelRange sets the UI level range of the envelope (default
// -63..+63) and re-derives the point positions. Stored levels outside the
// new range are clamped.
func (e *Envelope) SetLevelRange(min, max int) {
	if max < min {
		min, max = max, min
	}
	e.LevelMin, e.LevelMax = min, max
	for i := range e.levels {
		if e.levelBound(i) {
			e.levels[i] = e.clampLevel(e.levels[i])
		}
	}
	e.relayout()
}

// clampLevel clamps l into the envelope's level range.
func (e *Envelope) clampLevel(l int) int {
	return util.Clamp(l, e.LevelMin, e.LevelMax)
}

// levelY maps a UI level to the normalized y (0 = LevelMin at the bottom,
// 1 = LevelMax at the top).
func (e *Envelope) levelY(l int) float32 {
	span := e.LevelMax - e.LevelMin
	if span <= 0 {
		return 0
	}
	return util.Clamp(float32(e.clampLevel(l)-e.LevelMin)/float32(span), 0, 1)
}

// levelBound reports whether point i has a device level parameter (a
// non-empty LevelKeys[i]).
func (e *Envelope) levelBound(i int) bool {
	return e.LevelKeys[i] != ""
}

// fixedLevel returns the level of an unbound point: the release target 0
// clamped into the level range (the TVA release returns to 0).
func (e *Envelope) fixedLevel() int {
	return e.clampLevel(0)
}

// SetPoint sets point i programmatically from device values (time 0-127
// relative to the previous point, level in the level range) without
// calling OnChange. The level of an unbound point is forced to the
// release target.
func (e *Envelope) SetPoint(i int, timeVal, levelVal int) {
	if i < 0 || i > 3 {
		return
	}
	e.times[i] = util.Clamp(timeVal, 0, 127)
	if e.levelBound(i) {
		e.levels[i] = e.clampLevel(levelVal)
	} else {
		e.levels[i] = e.fixedLevel()
	}
	e.relayout()
}

// SetAll sets all four points at once from device values (relative times
// t1..t4, levels l1..l4 in the level range).
func (e *Envelope) SetAll(times, levels [4]int) {
	for i := 0; i < 4; i++ {
		e.times[i] = util.Clamp(times[i], 0, 127)
		if e.levelBound(i) {
			e.levels[i] = e.clampLevel(levels[i])
		} else {
			e.levels[i] = e.fixedLevel()
		}
	}
	e.relayout()
}

// Point returns the device values of point i (relative time 0-127, level
// in the level range; the release target for unbound points).
func (e *Envelope) Point(i int) (timeVal, levelVal int) {
	return e.times[i], e.levels[i]
}

// relayout recomputes the pixel positions from times/levels: x is the
// cumulative time (sum of t1..ti, plus the fixed sustain segment before
// the release point) over the full envMaxTime span, y is the level mapped
// from LevelMin..LevelMax to 0..1 (top = LevelMax). The level of an
// unbound point is forced to the release target.
func (e *Envelope) relayout() {
	cum := 0
	for i := 0; i < 4; i++ {
		cum += util.Clamp(e.times[i], 0, 127)
		if i == 3 {
			// the fixed sustain segment sits between the L3 point and
			// the release point (issue #45)
			cum += envSustainTime
		}
		e.points[i].X = util.Clamp(float32(cum)/envMaxTime, 0, 1)
		if !e.levelBound(i) {
			e.levels[i] = e.fixedLevel()
		}
		e.points[i].Y = e.levelY(e.levels[i])
		debugf("ENV relayout: point %d cum=%d -> x=%.4f (%.1f px of %d), level=%d -> y=%.4f",
			i, cum, e.points[i].X, e.points[i].X*envMaxTime, envMaxTime, e.levels[i], e.points[i].Y)
	}
	// key-off marker: end of the sustain segment (after T3, at level L3)
	kcum := util.Clamp(e.times[0], 0, 127) + util.Clamp(e.times[1], 0, 127) + util.Clamp(e.times[2], 0, 127) + envSustainTime
	e.keyOff.X = util.Clamp(float32(kcum)/envMaxTime, 0, 1)
	e.keyOff.Y = e.points[2].Y
}

// Active returns the index of the last touched point.
func (e *Envelope) Active() int { return e.active }

// envDp is the nominal height of the envelope screen in dp (gui-proto 170).
const envDp = 150

// envGeom holds the pixel geometry of the envelope widget: the total size
// (w, h, total) and the inner screen rectangle (pads, iw, ih, baseY).
// Everything is in physical pixels.
type envGeom struct {
	w, h, total      int
	padX, padT, padB float32
	iw, ih, baseY    float32
}

// px maps a normalized point (x: cumulative time 0..1, y: level 0..1 with
// top = LevelMax) to screen pixels.
func (g envGeom) px(p f32.Point) f32.Point {
	return f32.Pt(g.padX+p.X*g.iw, g.padT+(1-p.Y)*g.ih)
}

// Measure returns the envelope dimensions without drawing or handling input.
func (e *Envelope) Measure(gtx layout.Context) image.Point {
	w, _, total := envDimensions(gtx)
	return image.Pt(w, total)
}

func envDimensions(gtx layout.Context) (w, h, total int) {
	w = gtx.Constraints.Max.X
	h = gtx.Dp(envDp)
	if w < gtx.Dp(120) {
		w = gtx.Dp(120)
	}
	return w, h, h + gtx.Dp(10)
}

// envGeomOf computes the pixel geometry from the current constraints.
func envGeomOf(gtx layout.Context) envGeom {
	w, h, total := envDimensions(gtx)

	// Everything below (drawing and pointer events) is in physical pixels.
	// pxPerDp > 1 on HiDPI means 1 logical dp is several physical px; pointer
	// deltas arrive in logical units (dp) after the router's inverse scale,
	// so convert drag deltas dp->px with PxPerDp to match the pixel geometry.
	debugf("ENV layout: w=%d h=%d total=%d pxPerDp=%.2f", w, h, total, gtx.Metric.PxPerDp)
	g := envGeom{
		w: w, h: h, total: total,
		padX: float32(gtx.Dp(8)),
		padT: float32(gtx.Dp(8)),
		padB: float32(gtx.Dp(14)),
	}
	g.iw = float32(w) - 2*g.padX
	g.ih = float32(h) - g.padT - g.padB
	g.baseY = g.padT + g.ih
	return g
}

// Layout lays out the envelope editor and handles its input.
func (e *Envelope) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	g := envGeomOf(gtx)
	gtx.Constraints = layout.Exact(image.Pt(g.w, g.total))

	e.drawScreen(gtx, g)
	e.processEvents(gtx, g)
	e.drawHandles(gtx, g)

	// Mandatory title below the screen.
	cell := gtx.Dp(FontCellDp)
	ts := PixelTextSize(e.Title, cell)
	Offset(gtx, (g.w-ts.X)/2, g.h+1, func() { DrawPixelText(gtx, e.Title, cell) })

	return layout.Dimensions{Size: image.Pt(g.w, g.total)}
}

// drawScreen draws the screen chrome, the grid, the key on/off markers,
// the area fill, the envelope line and the origin marker.
func (e *Envelope) drawScreen(gtx layout.Context, g envGeom) {
	// Screen chrome (gui-proto ENV-4 screen).
	fillRect(gtx, 0, 0, float32(g.w), float32(g.h), rgb(0x6F6D66))
	fillRect(gtx, 2, 2, float32(g.w)-4, float32(g.h)-4, rgb(0x030503))

	// Grid.
	for i := 0; i <= 8; i++ {
		x := g.padX + g.iw*float32(i)/8
		strokeLine(gtx, f32.Pt(x, g.padT), f32.Pt(x, g.baseY), 1, rgb(ledDim))
	}
	for i := 0; i <= 4; i++ {
		y := g.padT + g.ih*float32(i)/4
		strokeLine(gtx, f32.Pt(g.padX, y), f32.Pt(g.padX+g.iw, y), 1, rgb(ledDim))
	}

	// Key on/off markers (issue #45): vertical dashed lines at t=0 and
	// at the end of the fixed sustain segment.
	e.drawMarker(gtx, g, g.padX, "KEY ON")
	e.drawMarker(gtx, g, g.px(e.keyOff).X, "KEY OFF")

	// Area fill + envelope line: start at (t=0, level 0), through the
	// four points, with the fixed sustain segment between the L3 point
	// and the release point (issue #45).
	start := g.px(f32.Pt(0, e.levelY(0)))
	coords := []f32.Point{start, g.px(e.points[0]), g.px(e.points[1]), g.px(e.points[2]), g.px(e.keyOff), g.px(e.points[3])}
	area := append([]f32.Point{}, coords...)
	area = append(area, f32.Pt(coords[len(coords)-1].X, g.baseY), f32.Pt(coords[0].X, g.baseY))
	areaCol := rgb(ledLit)
	areaCol.A = 18
	fillPolygon(gtx, area, areaCol)
	strokePolyline(gtx, coords, 2.5, rgb(ledLit))

	// Origin marker at the curve start (t=0, level 0).
	fillRect(gtx, start.X-3, start.Y-3, 6, 6, rgb(0x2F7F3A))
}

// drawMarker draws a vertical dashed marker line at x (screen pixels,
// from the top of the grid to its bottom) with its label centered in the
// bottom strip of the screen (issue #45).
func (e *Envelope) drawMarker(gtx layout.Context, g envGeom, x float32, label string) {
	col := rgb(0x2F7F3A)
	for y := g.padT; y < g.baseY; y += 7 {
		strokeLine(gtx, f32.Pt(x, y), f32.Pt(x, min(y+4, g.baseY)), 1, col)
	}
	cell := gtx.Dp(FontCellDp)
	lsz := PixelTextSize(label, cell)
	lx := max(2, min(int(x)-lsz.X/2, g.w-lsz.X-2))
	Offset(gtx, lx, int(g.baseY)+2, func() {
		DrawPixelTextColor(gtx, label, cell, col, rgb(0x030503))
	})
}

// processEvents declares the screen tag and handles press/drag/release.
func (e *Envelope) processEvents(gtx layout.Context, g envGeom) {
	// One tag for the whole screen, declared over the full area. All
	// events (press/drag/release) are received on this single tag, whose
	// coordinate system is the envelope's own, so pe.Position is directly
	// comparable with the handle positions.
	screen := clip.Rect{Max: image.Pt(g.w, g.h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, e)
	screen.Pop()

	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: e,
			Kinds:  pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel,
		})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons != pointer.ButtonPrimary {
				continue
			}
			// pick the nearest handle
			best, bestD := 0, float32(1<<30)
			for i := range e.points {
				p := g.px(e.points[i])
				d := (pe.Position.X-p.X)*(pe.Position.X-p.X) + (pe.Position.Y-p.Y)*(pe.Position.Y-p.Y)
				if d < bestD {
					best, bestD = i, d
				}
			}
			debugf("ENV press: pos=(%.1f,%.1f) -> handle %d (dist %.1f), handle px=%v",
				pe.Position.X, pe.Position.Y, best, bestD, g.px(e.points[best]))
			e.beginDrag(best, pe.PointerID, pe.Position)
			gtx.Execute(pointer.GrabCmd{Tag: e, ID: pe.PointerID})
			e.active = best
		case pointer.Drag:
			if !e.dragging || pe.PointerID != e.pointerID {
				continue
			}
			if !e.haveLast {
				// first drag event: anchor only, no value change
				e.lastDrag = pe.Position
				e.haveLast = true
				continue
			}
			dx, dy := pe.Position.X-e.lastDrag.X, pe.Position.Y-e.lastDrag.Y
			// event positions are logical (dp); geometry is physical px
			dx *= gtx.Metric.PxPerDp
			dy *= gtx.Metric.PxPerDp
			// A one-time coordinate-frame switch (e.g. when the pointer grab
			// takes effect) shows up as an implausibly large delta; skip it
			// and re-anchor instead of applying it.
			if float32(math.Abs(float64(dx))) > float32(g.w) || float32(math.Abs(float64(dy))) > float32(g.h) {
				debugf("ENV drag: handle=%d frame-switch skipped delta=(%.1f,%.1f)", e.dragIdx, dx, dy)
				e.lastDrag = pe.Position
				continue
			}
			e.lastDrag = pe.Position
			e.dragBy(e.dragIdx, dx, dy, g.iw, g.ih)
			e.emit(e.dragIdx)
		case pointer.Release, pointer.Cancel:
			debugf("ENV release: pos=(%.1f,%.1f) dragging=%v", pe.Position.X, pe.Position.Y, e.dragging)
			if pe.PointerID == e.pointerID {
				e.dragging = false
			}
		}
	}
}

// drawHandles draws the four draggable handles with their LED labels.
func (e *Envelope) drawHandles(gtx layout.Context, g envGeom) {
	for i := range e.points {
		p := g.px(e.points[i])
		fillRect(gtx, p.X-6, p.Y-6, 12, 12, rgb(0x0A0F0A))
		col := rgb(ledLit)
		if i == e.active {
			col = rgb(0xB6FFCF)
		}
		fillRect(gtx, p.X-4.5, p.Y-4.5, 9, 9, col)
		// LED label above the point (below when near the top edge).
		cell := gtx.Dp(FontCellDp)
		lbl := envNames[i]
		lsz := PixelTextSize(lbl, cell)
		ty := int(p.Y) - lsz.Y - 3
		if e.points[i].Y > 0.8 {
			ty = int(p.Y) + 8
		}
		Offset(gtx, int(p.X)-lsz.X/2, ty, func() { DrawPixelText(gtx, lbl, cell) })
	}
}

// beginDrag starts dragging handle i: records the pointer and the press
// position plus the device values at press time.
func (e *Envelope) beginDrag(i int, id pointer.ID, pos f32.Point) {
	e.dragging = true
	e.dragIdx = i
	e.pointerID = id
	e.haveLast = false
	e.accTF, e.accLF = 0, 0
	e.startTimes = e.times
	e.startLevels = e.levels
	debugf("ENV drag-begin: handle=%d pointer=%v press=(%.1f,%.1f) times=%v levels=%v",
		i, id, pos.X, pos.Y, e.times, e.levels)
}

// dragBy moves point i by a drag delta (dx, dy) in screen pixels, given
// the inner screen size (iw, ih). The delta is the difference between two
// consecutive drag events, which share the same coordinate frame, so the
// result is independent of the absolute frame (local vs. global after a
// grab). The delta is converted into device units (time: full span
// envMaxTime over iw px; level: the LevelMin..LevelMax span over ih px)
// and accumulated onto the values captured at press time, then applied to
// the relative time/level of point i. The segment time is clamped to
// 0..127 and the time sum to envMaxSum; dragging in x shifts all following
// segments along so their lengths stay unchanged. Y (level) is clamped to
// the level range independently; points with an unbound level key move in
// x only.
func (e *Envelope) dragBy(i int, dx, dy float32, iw, ih float32) {
	if iw <= 0 || ih <= 0 {
		return
	}
	// accumulate in float so sub-unit fractions of small per-event deltas
	// are not lost to rounding; round only when applying to the value
	e.accTF += dx / iw * envMaxTime
	oldT, oldL := e.times[i], e.levels[i]
	e.setTime(i, e.startTimes[i]+int(float32(math.Round(float64(e.accTF)))))
	if e.levelBound(i) {
		e.accLF += -dy / ih * float32(e.LevelMax-e.LevelMin)
		e.levels[i] = e.clampLevel(e.startLevels[i] + int(float32(math.Round(float64(e.accLF)))))
	}
	e.relayout()
	debugf("ENV drag: handle=%d delta=(%.1f,%.1f) acc=(%.2f,%.2f)->(%d,%d) iw=%.1f ih=%.1f | t%d %d->%d l%d %d->%d | times=%v levels=%v | points=%v",
		i, dx, dy, e.accTF, e.accLF, int(float32(math.Round(float64(e.accTF)))), int(float32(math.Round(float64(e.accLF)))), iw, ih,
		i, oldT, e.times[i], i, oldL, e.levels[i], e.times, e.levels, e.points)
}

// setTime sets the relative time (segment length) of point i to v,
// clamped to 0..127. The point's absolute position is the cumulative sum
// of t1..ti (plus the fixed sustain segment for the release point), so
// changing segment i shifts every following point by the same delta
// (their own segments keep their length). The time sum is kept within
// envMaxSum by clamping v against the sum of the others.
func (e *Envelope) setTime(i, v int) {
	v = util.Clamp(v, 0, 127)
	others := 0
	for j := 0; j < 4; j++ {
		if j != i {
			others += e.times[j]
		}
	}
	v = util.Clamp(v, 0, envMaxSum-others)
	debugf("ENV setTime: handle=%d requested=%d clamped=%d (others sum=%d) old=%d", i, v, v, others, e.times[i])
	e.times[i] = v
	// following segments are untouched, so relayout() shifts their
	// cumulative pixel positions by the same delta automatically
}

// emit reports the current device values of point i through OnChange.
func (e *Envelope) emit(i int) {
	if e.OnChange == nil {
		return
	}
	t, l := e.Point(i)
	debugf("ENV emit: handle=%d -> %s=%d %s=%d", i, e.TimeKeys[i], t, e.LevelKeys[i], l)
	e.OnChange(e.TimeKeys[i], t, e.LevelKeys[i], l)
}
