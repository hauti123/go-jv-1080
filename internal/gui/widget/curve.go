package widget

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"go-jv-1080/internal/util"
)

// CurvePoint binds one point of a Curve to device parameters: the pair
// XKey/YKey — one parameter on the x axis (e.g. a frequency), one on the
// y axis (e.g. the gain at that frequency) — and the optional QKey
// ("" = none), the "quality" parameter that sets the steepness of the
// curve around this point: the higher Q, the steeper and sharper the
// curve bends at the point.
type CurvePoint struct {
	Name string // handle label; empty = "P<n>"
	XKey string // device parameter key of the x value
	YKey string // device parameter key of the y value
	QKey string // optional device parameter key of the steepness value

	// XMin/XMax optionally override the curve's x device range for this
	// point (e.g. a shelf frequency with only two valid wire values);
	// zero means the curve's XMin/XMax.
	XMin, XMax int

	// XTicks optionally lists the discrete display values (e.g. Hz) of the
	// point's x wire steps: wire value XMin+i sits at XTicks[i] on the
	// axis, and dragging snaps to the nearest tick. Takes precedence over
	// XDispMin/XDispMax.
	XTicks []float64

	// XDispMin/XDispMax optionally map the device x range of this point
	// onto a display range (e.g. 200..1000 Hz for a low shelf frequency):
	// geometrically when the curve's x axis is logarithmic (LogX), linearly
	// otherwise. Zero means the point uses the axis display range itself.
	XDispMin, XDispMax float64

	// QTicks optionally lists the actual Q factors of the point's Q wire
	// steps (e.g. 0.5, 1, 2, 4, 9); the steepness scale then interpolates
	// logarithmically between the first and last factor. Empty means a
	// linear mapping of the wire value.
	QTicks []float64

	// FixedX locks the point to a fixed x position on the display axis
	// (XDisp, e.g. the fixed center frequency of a SPECTRUM band): the
	// point then only moves up/down in y. XKey should be "" for such
	// points.
	FixedX bool
	XDisp  float64 // display x value (e.g. Hz) of a FixedX point
}

// Curve is a generic multi-point curve editor in the style of Envelope: a
// green-on-black screen with a grid, draggable points whose positions are
// pairs of device parameters (x, y), connected by smooth curved lines.
// Each point may carry a third parameter (Q) that scales the tangent of
// the curve at the point, so a high Q produces a steep, sharp bend around
// it. Beyond the outermost points the curve runs flat at the edge point's
// y value.
//
// By default both axes map device values linearly onto the normalized
// screen position 0..1 (x: [XMin..XMax], y: [YMin..YMax], the device y
// value YZero drawn as the zero line). With LogX set, the x axis is a
// logarithmic display axis spanning DispMin..DispMax (e.g. 20..20000 Hz)
// and each point's device x range maps geometrically onto its
// XDispMin..XDispMax display range, so e.g. EQ shelf frequencies sit at
// their actual position on the frequency axis.
//
// Interaction (same as Envelope): drag a point freely in x/y (points may
// cross each other; the curve is drawn in x-sorted order), scroll over a
// point to step its Q value.
type Curve struct {
	Title  string       // mandatory, written below the screen
	Points []CurvePoint // the draggable points, left to right

	XMin, XMax int // device value range of the x axis (default 0..127)
	YMin, YMax int // device value range of the y axis (default 0..127)
	YZero      int // device y value drawn as the zero line (default mid range)
	QMin, QMax int // device value range of the Q parameters (default 0..127)

	// LogX makes the x axis a logarithmic display axis spanning
	// DispMin..DispMax (e.g. 20..20000 Hz).
	LogX             bool
	DispMin, DispMax float64

	// SteepMin/SteepMax scale the curve tangent at QMin/QMax; the higher
	// Q, the steeper the curve around the point (defaults 0.25..1.5; the
	// cap keeps the spline from overshooting below the neighbour points).
	SteepMin, SteepMax float64

	// OnChange is called with the changed parameter key and its new
	// device value whenever the user drags a point or scrolls its Q.
	// It is not called for programmatic Set calls.
	OnChange func(key string, value int)

	xs, ys, qs []int // device values per point

	active    int
	dragging  bool
	pointerID pointer.ID
	lastDrag  f32.Point
	haveLast  bool
	accX      float32 // accumulated x delta since press, normalized 0..1
	accY      float32 // accumulated y delta since press, normalized 0..1
	startX    int
	startY    int
}

// NewCurve returns a curve widget with the given points. The x/y device
// ranges are given explicitly; the points start spread evenly across the
// x range at the zero line, with mid-range Q.
func NewCurve(title string, points []CurvePoint, xMin, xMax, yMin, yMax int) *Curve {
	if xMax < xMin {
		xMin, xMax = xMax, xMin
	}
	if yMax < yMin {
		yMin, yMax = yMax, yMin
	}
	c := &Curve{
		Title:    title,
		Points:   points,
		XMin:     xMin,
		XMax:     xMax,
		YMin:     yMin,
		YMax:     yMax,
		YZero:    (yMin + yMax + 1) / 2, // 64 for 0..127: the device's center (0 dB) value
		QMin:     0,
		QMax:     127,
		SteepMin: 0.25,
		SteepMax: 1.5,
		active:   -1,
	}
	n := len(points)
	c.xs = make([]int, n)
	c.ys = make([]int, n)
	c.qs = make([]int, n)
	for i := 0; i < n; i++ {
		x0, x1 := c.pointXRange(i)
		c.xs[i] = x0 + (x1-x0)/2 // mid of the point's own x range
		c.ys[i] = c.YZero
		c.qs[i] = (c.QMin + c.QMax) / 2
	}
	return c
}

// pointXRange returns the device x range of point i (its own override, or
// the curve's default).
func (c *Curve) pointXRange(i int) (int, int) {
	p := c.Points[i]
	if p.XMax > p.XMin {
		return p.XMin, p.XMax
	}
	return c.XMin, c.XMax
}

// SetPoint sets the device values of point i programmatically (clamped to
// the axis ranges) without calling OnChange.
func (c *Curve) SetPoint(i, x, y int) {
	if i < 0 || i >= len(c.Points) {
		return
	}
	x0, x1 := c.pointXRange(i)
	c.xs[i] = util.Clamp(x, x0, x1)
	c.ys[i] = util.Clamp(y, c.YMin, c.YMax)
}

// Point returns the device values of point i.
func (c *Curve) Point(i int) (x, y int) {
	return c.xs[i], c.ys[i]
}

// SetQ sets the Q device value of point i (clamped to [QMin..QMax]).
func (c *Curve) SetQ(i, q int) {
	if i < 0 || i >= len(c.Points) {
		return
	}
	c.qs[i] = util.Clamp(q, c.QMin, c.QMax)
}

// Q returns the Q device value of point i.
func (c *Curve) Q(i int) int { return c.qs[i] }

// SetByKey applies a device-originated update to whichever point axis
// (x, y or q) is bound to key, and reports whether the key was found.
func (c *Curve) SetByKey(key string, value int) bool {
	for i := range c.Points {
		switch key {
		case c.Points[i].XKey:
			c.SetPoint(i, value, c.ys[i])
			return true
		case c.Points[i].YKey:
			c.SetPoint(i, c.xs[i], value)
			return true
		case c.Points[i].QKey:
			if key != "" {
				c.SetQ(i, value)
				return true
			}
		}
	}
	return false
}

// devNorm maps a device x value of point i to 0..1 within the point's own
// x range.
func (c *Curve) devNorm(i, v int) float64 {
	x0, x1 := c.pointXRange(i)
	span := x1 - x0
	if span <= 0 {
		return 0
	}
	return float64(util.Clamp(v, x0, x1)-x0) / float64(span)
}

// xDispRange returns the display range the device x range of point i
// maps onto: the point's own XDispMin..XDispMax, or the axis range.
func (c *Curve) xDispRange(i int) (float64, float64) {
	p := c.Points[i]
	if p.XDispMax > p.XDispMin {
		return p.XDispMin, p.XDispMax
	}
	return c.DispMin, c.DispMax
}

// axisNorm maps a display value (e.g. Hz) to the normalized axis position
// 0..1: logarithmically when LogX, linearly otherwise.
func (c *Curve) axisNorm(disp float64) float64 {
	if c.LogX {
		if disp <= 0 || c.DispMin <= 0 || c.DispMax <= c.DispMin {
			return 0
		}
		return (math.Log(disp) - math.Log(c.DispMin)) / (math.Log(c.DispMax) - math.Log(c.DispMin))
	}
	if c.DispMax <= c.DispMin {
		return 0
	}
	return (disp - c.DispMin) / (c.DispMax - c.DispMin)
}

// normX maps the device x value v of point i to the normalized screen
// position 0..1. With XTicks the wire value selects a discrete tick
// position; otherwise without display ranges this is linear in device
// units, and with a display range (log axis: geometric) the device range
// maps onto the point's display range on the axis.
func (c *Curve) normX(i, v int) float64 {
	x0, _ := c.pointXRange(i)
	p := c.Points[i]
	if p.FixedX {
		return util.Clamp(c.axisNorm(p.XDisp), 0, 1)
	}
	if len(p.XTicks) > 0 {
		idx := util.Clamp(v-x0, 0, len(p.XTicks)-1)
		return c.axisNorm(p.XTicks[idx])
	}
	t := c.devNorm(i, v)
	dMin, dMax := c.xDispRange(i)
	if dMax <= dMin || dMin <= 0 {
		return t // plain linear device mapping
	}
	var disp float64
	if c.LogX {
		disp = dMin * math.Pow(dMax/dMin, t)
	} else {
		disp = dMin + t*(dMax-dMin)
	}
	return c.axisNorm(disp)
}

// denormX maps a normalized screen position 0..1 back to the device x
// value of point i (inverse of normX; with XTicks it snaps to the nearest
// tick).
func (c *Curve) denormX(i int, nx float64) int {
	nx = util.Clamp(nx, 0, 1)
	x0, x1 := c.pointXRange(i)
	p := c.Points[i]
	if len(p.XTicks) > 0 {
		best, bestD := 0, math.MaxFloat64
		for k, tick := range p.XTicks {
			d := math.Abs(c.axisNorm(tick) - nx)
			if d < bestD {
				best, bestD = k, d
			}
		}
		return x0 + best
	}
	t := nx
	dMin, dMax := c.xDispRange(i)
	if dMax > dMin && dMin > 0 {
		if c.LogX {
			disp := math.Pow(c.DispMin, 1-nx) * math.Pow(c.DispMax, nx)
			t = (math.Log(disp) - math.Log(dMin)) / (math.Log(dMax) - math.Log(dMin))
		} else {
			disp := c.DispMin + nx*(c.DispMax-c.DispMin)
			t = (disp - dMin) / (dMax - dMin)
		}
	}
	return x0 + int(math.Round(util.Clamp(t, 0, 1)*float64(x1-x0)))
}

// normY maps a device y value to the normalized position 0..1 (top = max).
func (c *Curve) normY(v int) float64 {
	span := c.YMax - c.YMin
	if span <= 0 {
		return 0
	}
	return float64(util.Clamp(v, c.YMin, c.YMax)-c.YMin) / float64(span)
}

// denormY maps a normalized position 0..1 back to a device y value.
func (c *Curve) denormY(ny float64) int {
	return c.YMin + int(math.Round(ny*float64(c.YMax-c.YMin)))
}

// zeroN is the normalized position of the zero line.
func (c *Curve) zeroN() float64 { return c.normY(c.YZero) }

// NormX returns the current normalized axis position (0..1) of point i.
func (c *Curve) NormX(i int) float64 { return c.normX(i, c.xs[i]) }

// steep returns the tangent scale of point i. With QTicks the actual Q
// factor interpolates logarithmically between the first and last factor;
// otherwise the Q wire value maps linearly from [QMin..QMax] onto
// [SteepMin..SteepMax].
func (c *Curve) steep(i int) float64 {
	p := c.Points[i]
	if len(p.QTicks) >= 2 && p.QTicks[0] > 0 && p.QTicks[len(p.QTicks)-1] > p.QTicks[0] {
		q0, q1 := c.QMin, c.QMax
		if q1 <= q0 {
			q1 = q0 + 1
		}
		q := p.QTicks[util.Clamp(c.qs[i]-q0, 0, len(p.QTicks)-1)]
		t := (math.Log(q) - math.Log(p.QTicks[0])) / (math.Log(p.QTicks[len(p.QTicks)-1]) - math.Log(p.QTicks[0]))
		return c.SteepMin + (c.SteepMax-c.SteepMin)*t
	}
	span := c.QMax - c.QMin
	if span <= 0 {
		return c.SteepMin
	}
	t := float64(util.Clamp(c.qs[i], c.QMin, c.QMax)-c.QMin) / float64(span)
	return c.SteepMin + (c.SteepMax-c.SteepMin)*t
}

// name returns the handle label of point i.
func (c *Curve) name(i int) string {
	if c.Points[i].Name != "" {
		return c.Points[i].Name
	}
	return fmt.Sprintf("P%d", i+1)
}

// sorted returns the point indices ordered by normalized x position.
func (c *Curve) sorted() []int {
	order := make([]int, len(c.xs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return c.normX(order[a], c.xs[order[a]]) < c.normX(order[b], c.xs[order[b]])
	})
	return order
}

// sortedXY returns the points sorted by normalized x as parallel arrays
// of normalized positions and tangent scales.
func (c *Curve) sortedXY() (px, py, st []float64) {
	order := c.sorted()
	n := len(order)
	px = make([]float64, n)
	py = make([]float64, n)
	st = make([]float64, n)
	for j, i := range order {
		px[j] = c.normX(i, c.xs[i])
		py[j] = c.normY(c.ys[i])
		st[j] = c.steep(i)
	}
	return px, py, st
}

// slopeAtSorted returns the curve slope (dy/dx in normalized coordinates)
// at sorted position j, scaled by the point's steepness so that a higher
// Q makes the curve steeper and sharper around the point. The tangent is
// derived from the point's deviation from the chord between its
// neighbours — non-zero also at peaks, where the plain Catmull-Rom
// difference of the neighbour y values vanishes — so Q shapes the curve
// exactly around the peaking points.
func slopeAtSorted(px, py, st []float64, j int) float64 {
	n := len(px)
	if n < 2 {
		return 0
	}
	if j == 0 || j == n-1 {
		// one-sided tangent at the edges (mirrored neighbour)
		var x1, y1 float64
		if j == 0 {
			x1, y1 = px[1], py[1]
		} else {
			x1, y1 = px[n-2], py[n-2]
		}
		dx := math.Abs(x1 - px[j])
		if dx <= 1e-9 {
			return 0
		}
		return st[j] * (py[j] - y1) / dx
	}
	dx := px[j+1] - px[j-1]
	if dx <= 1e-9 {
		return 0
	}
	dev := py[j] - (py[j-1]+py[j+1])/2
	return st[j] * 2 * dev / dx
}

// curveY returns the normalized y of the curve at normalized x: outside
// the outermost points the curve runs flat at the edge point's y,
// between points it is a cubic Hermite spline through the points (sorted
// by x) with the Q-scaled tangents.
func (c *Curve) curveY(nx float64) float64 {
	n := len(c.xs)
	if n == 0 {
		return c.zeroN()
	}
	px, py, st := c.sortedXY()
	if n == 1 || nx <= px[0] {
		return py[0]
	}
	if nx >= px[n-1] {
		return py[n-1]
	}
	i := 0
	for i < n-2 && nx > px[i+1] {
		i++
	}
	dx := px[i+1] - px[i]
	if dx <= 1e-9 {
		return (py[i] + py[i+1]) / 2
	}
	m0 := slopeAtSorted(px, py, st, i)
	m1 := slopeAtSorted(px, py, st, i+1)
	t := (nx - px[i]) / dx
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	return h00*py[i] + h10*dx*m0 + h01*py[i+1] + h11*dx*m1
}

// curveDp is the nominal height of the curve screen in dp (like the
// envelope's envDp).
const curveDp = 150

// curveGeom holds the pixel geometry of the curve widget.
type curveGeom struct {
	w, h, total      int
	padX, padT, padB float32
	iw, ih, zeroY    float32
}

// px maps a normalized point (x: 0..1 left to right, y: 0..1 bottom to
// top) to screen pixels.
func (g curveGeom) px(nx, ny float64) f32.Point {
	return f32.Pt(g.padX+float32(nx)*g.iw, g.padT+(1-float32(ny))*g.ih)
}

// Measure returns the curve dimensions without drawing or handling input.
func (c *Curve) Measure(gtx layout.Context) image.Point {
	w, _, total := curveDimensions(gtx)
	return image.Pt(w, total)
}

func curveDimensions(gtx layout.Context) (w, h, total int) {
	w = gtx.Constraints.Max.X
	h = gtx.Dp(curveDp)
	if w < gtx.Dp(120) {
		w = gtx.Dp(120)
	}
	return w, h, h + gtx.Dp(10)
}

// curveGeomOf computes the pixel geometry from the current constraints.
func curveGeomOf(gtx layout.Context, zeroN float64) curveGeom {
	w, h, total := curveDimensions(gtx)
	g := curveGeom{
		w: w, h: h, total: total,
		padX: float32(gtx.Dp(8)),
		padT: float32(gtx.Dp(8)),
		padB: float32(gtx.Dp(14)),
	}
	g.iw = float32(w) - 2*g.padX
	g.ih = float32(h) - g.padT - g.padB
	g.zeroY = g.padT + (1-float32(zeroN))*g.ih
	return g
}

// Layout lays out the curve editor and handles its input.
func (c *Curve) Layout(gtx layout.Context, th *Theme) layout.Dimensions {
	g := curveGeomOf(gtx, c.zeroN())
	gtx.Constraints = layout.Exact(image.Pt(g.w, g.total))

	c.drawScreen(gtx, g)
	c.processEvents(gtx, g)
	c.drawHandles(gtx, g)

	// Mandatory title below the screen.
	cell := gtx.Dp(FontCellDp)
	ts := PixelTextSize(c.Title, cell)
	Offset(gtx, (g.w-ts.X)/2, g.h+1, func() { DrawPixelText(gtx, c.Title, cell) })

	return layout.Dimensions{Size: image.Pt(g.w, g.total)}
}

// drawScreen draws the screen chrome, the grid, the zero line, the area
// fill and the curve itself.
func (c *Curve) drawScreen(gtx layout.Context, g curveGeom) {
	// Screen chrome (same as the envelope screen).
	fillRect(gtx, 0, 0, float32(g.w), float32(g.h), rgb(0x6F6D66))
	fillRect(gtx, 2, 2, float32(g.w)-4, float32(g.h)-4, rgb(0x030503))

	// Grid.
	for i := 0; i <= 8; i++ {
		x := g.padX + g.iw*float32(i)/8
		strokeLine(gtx, f32.Pt(x, g.padT), f32.Pt(x, g.padT+g.ih), 1, rgb(ledDim))
	}
	for i := 0; i <= 4; i++ {
		y := g.padT + g.ih*float32(i)/4
		strokeLine(gtx, f32.Pt(g.padX, y), f32.Pt(g.padX+g.iw, y), 1, rgb(ledDim))
	}

	// Zero line, brighter than the grid.
	strokeLine(gtx, f32.Pt(g.padX, g.zeroY), f32.Pt(g.padX+g.iw, g.zeroY), 1, rgb(0x2F7F3A))

	// X axis scale (logarithmic display axis, e.g. frequency).
	if c.LogX {
		c.drawXScale(gtx, g)
	}

	// The curve: flat at the edge points' y outside their x range,
	// sampled through the points between (24 samples per segment).
	const samples = 24
	var line []f32.Point
	line = append(line, g.px(0, c.curveY(0)))
	order := c.sorted()
	for j, i := range order {
		nx := c.normX(i, c.xs[i])
		var prevX float64
		if j == 0 {
			prevX = 0
		} else {
			prevX = c.normX(order[j-1], c.xs[order[j-1]])
		}
		for s := 1; s <= samples; s++ {
			x := prevX + (nx-prevX)*float64(s)/samples
			line = append(line, g.px(x, c.curveY(x)))
		}
	}
	line = append(line, g.px(1, c.curveY(1)))

	// Area fill between the curve and the zero line.
	area := append([]f32.Point{}, line...)
	area = append(area, f32.Pt(line[len(line)-1].X, g.zeroY), f32.Pt(line[0].X, g.zeroY))
	areaCol := rgb(ledLit)
	areaCol.A = 18
	fillPolygon(gtx, area, areaCol)
	strokePolyline(gtx, line, 2.5, rgb(ledLit))
}

// drawXScale draws the scale of a logarithmic x axis along the bottom of
// the screen: tick marks at the standard display values within
// [DispMin..DispMax] and their LED labels in the bottom padding.
func (c *Curve) drawXScale(gtx layout.Context, g curveGeom) {
	cell := gtx.Dp(FontCellDp)
	ticks := []struct {
		f   float64
		lbl string
	}{
		{100, "100"}, {200, "200"}, {500, "500"}, {1000, "1K"}, {2000, "2K"},
		{5000, "5K"}, {8000, "8K"}, {10000, "10K"}, {20000, "20K"},
	}
	baseY := g.padT + g.ih
	dim := rgb(0x2F7F3A)
	lastRight := -1 << 30
	for _, tk := range ticks {
		if tk.f < c.DispMin || tk.f > c.DispMax {
			continue
		}
		nx := c.axisNorm(tk.f)
		x := g.padX + float32(nx)*g.iw
		strokeLine(gtx, f32.Pt(x, baseY-4), f32.Pt(x, baseY), 1, dim)
		sz := PixelTextSize(tk.lbl, cell)
		lx := int(x) - sz.X/2
		if lx < int(g.padX) {
			lx = int(g.padX)
		}
		if lx+sz.X > int(g.padX+g.iw) {
			lx = int(g.padX+g.iw) - sz.X
		}
		if lx < lastRight+3 { // skip labels that would overlap the previous one
			continue
		}
		lastRight = lx + sz.X
		Offset(gtx, lx, int(baseY)+2, func() {
			DrawPixelTextColor(gtx, tk.lbl, cell, rgb(0x2F9F4A), color.NRGBA{})
		})
	}
}

// processEvents declares the screen tag and handles press/drag/release
// and scroll (Q stepping), like the envelope editor.
func (c *Curve) processEvents(gtx layout.Context, g curveGeom) {
	screen := clip.Rect{Max: image.Pt(g.w, g.h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, c)
	screen.Pop()

	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  c,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Scroll,
			ScrollX: scrollAll,
			ScrollY: scrollAll,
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
			best := c.nearestHandle(g, pe.Position)
			c.beginDrag(best, pe.PointerID)
			gtx.Execute(pointer.GrabCmd{Tag: c, ID: pe.PointerID})
			c.active = best
		case pointer.Drag:
			if !c.dragging || pe.PointerID != c.pointerID {
				continue
			}
			if !c.haveLast {
				// first drag event: anchor only, no value change
				c.lastDrag = pe.Position
				c.haveLast = true
				continue
			}
			dx, dy := pe.Position.X-c.lastDrag.X, pe.Position.Y-c.lastDrag.Y
			// event positions are logical (dp); geometry is physical px
			dx *= gtx.Metric.PxPerDp
			dy *= gtx.Metric.PxPerDp
			// a one-time coordinate-frame switch (e.g. when the pointer
			// grab takes effect) shows up as an implausibly large delta;
			// skip it and re-anchor
			if float32(math.Abs(float64(dx))) > float32(g.w) || float32(math.Abs(float64(dy))) > float32(g.h) {
				c.lastDrag = pe.Position
				continue
			}
			c.lastDrag = pe.Position
			c.dragBy(c.active, dx, dy, g.iw, g.ih)
		case pointer.Release, pointer.Cancel:
			if pe.PointerID == c.pointerID {
				c.dragging = false
			}
		case pointer.Scroll:
			// scroll over a point steps its Q value (up = higher Q =
			// steeper curve around the point)
			i := c.nearestHandle(g, pe.Position)
			if c.Points[i].QKey == "" {
				continue
			}
			n := int(math.Round(float64(-pe.Scroll.Y) / 120))
			if n == 0 {
				if pe.Scroll.Y < 0 {
					n = 1
				} else if pe.Scroll.Y > 0 {
					n = -1
				}
			}
			c.nudgeQ(i, n)
		}
	}
}

// nearestHandle returns the index of the point whose handle is closest
// to pos (widget-local pixels).
func (c *Curve) nearestHandle(g curveGeom, pos f32.Point) int {
	best, bestD := 0, float32(1<<30)
	for i := range c.xs {
		p := g.px(c.normX(i, c.xs[i]), c.normY(c.ys[i]))
		d := (pos.X-p.X)*(pos.X-p.X) + (pos.Y-p.Y)*(pos.Y-p.Y)
		if d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// drawHandles draws the draggable handles with their LED labels.
func (c *Curve) drawHandles(gtx layout.Context, g curveGeom) {
	for i := range c.xs {
		p := g.px(c.normX(i, c.xs[i]), c.normY(c.ys[i]))
		fillRect(gtx, p.X-6, p.Y-6, 12, 12, rgb(0x0A0F0A))
		col := rgb(ledLit)
		if i == c.active {
			col = rgb(0xB6FFCF)
		}
		fillRect(gtx, p.X-4.5, p.Y-4.5, 9, 9, col)
		// LED label above the point (below when near the top edge).
		cell := gtx.Dp(FontCellDp)
		lbl := c.name(i)
		lsz := PixelTextSize(lbl, cell)
		ty := int(p.Y) - lsz.Y - 3
		if c.normY(c.ys[i]) > 0.8 {
			ty = int(p.Y) + 8
		}
		Offset(gtx, int(p.X)-lsz.X/2, ty, func() { DrawPixelText(gtx, lbl, cell) })
	}
}

// beginDrag starts dragging point i: records the pointer and the device
// values at press time.
func (c *Curve) beginDrag(i int, id pointer.ID) {
	c.dragging = true
	c.pointerID = id
	c.haveLast = false
	c.accX, c.accY = 0, 0
	c.startX, c.startY = c.xs[i], c.ys[i]
	debugf("CURVE drag-begin: point=%d pointer=%v x=%d y=%d", i, id, c.startX, c.startY)
}

// dragBy moves point i by a drag delta (dx, dy) in screen pixels, given
// the inner screen size (iw, ih). The delta is accumulated in normalized
// units and applied to the values captured at press time; x and y are
// clamped to the axis ranges (x snaps to the point's XTicks if set).
func (c *Curve) dragBy(i int, dx, dy float32, iw, ih float32) {
	if iw <= 0 || ih <= 0 || i < 0 || i >= len(c.xs) {
		return
	}
	c.accX += dx / iw
	c.accY += -dy / ih
	// free movement in x (like the knobs allow): clamped only to the axis;
	// the curve is drawn in x-sorted order, so points may cross. FixedX
	// points (e.g. SPECTRUM bands) only move in y.
	ny := util.Clamp(c.normY(c.startY)+float64(c.accY), 0, 1)
	y := c.denormY(ny)
	if !c.Points[i].FixedX {
		nx := util.Clamp(c.normX(i, c.startX)+float64(c.accX), 0, 1)
		x := c.denormX(i, nx)
		if x != c.xs[i] {
			c.xs[i] = x
			c.emit(c.Points[i].XKey, x)
		}
	}
	if y != c.ys[i] {
		c.ys[i] = y
		c.emit(c.Points[i].YKey, y)
	}
	debugf("CURVE drag: point=%d delta=(%.1f,%.1f) -> x=%d y=%d", i, dx, dy, c.xs[i], c.ys[i])
}

// nudgeQ steps the Q device value of point i by delta (clamped) and
// reports the change through OnChange.
func (c *Curve) nudgeQ(i, delta int) {
	if i < 0 || i >= len(c.Points) || c.Points[i].QKey == "" {
		return
	}
	q := util.Clamp(c.qs[i]+delta, c.QMin, c.QMax)
	if q == c.qs[i] {
		return
	}
	c.qs[i] = q
	c.emit(c.Points[i].QKey, q)
}

// emit reports a changed device value through OnChange.
func (c *Curve) emit(key string, value int) {
	if c.OnChange == nil || key == "" {
		return
	}
	c.OnChange(key, value)
}
