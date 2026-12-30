package widget

import (
	"image"
	"math"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// ScrollbarWidthDp is the total width reserved for a ScrollList's
// scrollbar. The whole width is used by the track and handle so the handle
// is easy to grab with a mouse.
const ScrollbarWidthDp = 16

// scrollbarHandleMinDp keeps the handle usable even when only a small
// fraction of the content is visible.
const scrollbarHandleMinDp = 32

const scrollbarHandleRadiusDp = 4

// ScrollList is a layout.List with a visible, mouse-draggable scrollbar.
// The embedded List keeps the usual Position field and scrolling state
// available to callers.
type ScrollList struct {
	layout.List
	bar            scrollbarState
	itemHeights    map[int]int
	contentChanged bool
	metrics        *scrollMetrics
}

// scrollMetrics contains exact main-axis item heights and their prefix sums.
// A nil metrics pointer preserves layout.List's estimated-length behavior.
type scrollMetrics struct {
	heights []int
	prefix  []int
	total   int
}

// scrollbarState is both the persistent input state and the event tag of
// the scrollbar track. Its address remains stable while the list is used.
type scrollbarState struct {
	dragging        bool
	pointerID       pointer.ID
	grabOffset      float32
	lastHandleStart float32
	hovered         bool
	handleStart     float32
	handleLength    float32
	scrollRemainder float32
	frozenLength    float32
	lastScrollPx    float32
}

// scrollbarGeometry describes the handle in track pixels. fraction is the
// visible fraction of the content, before applying the minimum handle size.
type scrollbarGeometry struct {
	start        float32
	length       float32
	travel       float32
	fraction     float32
	scrollRange  float32
	viewportSize float32
}

// NewScrollList returns an empty scrollable list on axis.
func NewScrollList(axis layout.Axis) ScrollList {
	var l ScrollList
	l.List.Axis = axis
	return l
}

// SetExactItemHeights supplies exact main-axis heights for every list item.
// Exact prefix sums replace layout.List's changing average-length estimate in
// scrollbar geometry and offset calculations. Nil restores estimated mode.
// The slice is copied. Its length must match the length passed to Layout.
func (l *ScrollList) SetExactItemHeights(heights []int) {
	if heights == nil {
		l.metrics = nil
		l.bar.frozenLength = 0
		return
	}
	for _, h := range heights {
		if h < 0 {
			panic("widget.ScrollList: negative exact item height")
		}
	}
	m := &scrollMetrics{heights: append([]int(nil), heights...)}
	l.rebuildMetrics(m)
	l.metrics = m
	l.bar.frozenLength = 0
}

// ScrollOffsetPx returns the current absolute main-axis scroll offset.
func (l *ScrollList) ScrollOffsetPx(length int) int {
	return int(math.Round(float64(l.actualScrollPx(length))))
}

func (l *ScrollList) rebuildMetrics(m *scrollMetrics) {
	m.prefix = make([]int, len(m.heights)+1)
	for i, h := range m.heights {
		m.prefix[i+1] = m.prefix[i] + h
		if i+1 < len(m.heights) {
			m.prefix[i+1] += l.List.Gap
		}
	}
	m.total = m.prefix[len(m.heights)]
}

// contentContext reserves the scrollbar's cross-axis space, following Gio's
// material.Occupy anchoring strategy.
func (l *ScrollList) contentContext(gtx layout.Context) (layout.Context, int) {
	barWidth := gtx.Dp(ScrollbarWidthDp)
	maxCs := l.Axis.Convert(gtx.Constraints.Max)
	minCs := l.Axis.Convert(gtx.Constraints.Min)
	maxCs.Y = max(0, maxCs.Y-barWidth)
	minCs.Y = max(0, minCs.Y-barWidth)
	gtx.Constraints.Max = l.Axis.Convert(maxCs)
	gtx.Constraints.Min = l.Axis.Convert(minCs)
	return gtx, barWidth
}

// MeasureItemHeights measures every item with the same post-scrollbar
// constraints used by Layout. Each call receives scratch ops and disabled
// input; the element must not mutate application state.
func (l *ScrollList) MeasureItemHeights(gtx layout.Context, length int, element layout.ListElement) []int {
	if length <= 0 {
		return nil
	}
	content, _ := l.contentContext(gtx)
	minCross := l.Axis.Convert(content.Constraints.Min).Y
	maxCross := l.Axis.Convert(content.Constraints.Max).Y
	heights := make([]int, length)
	for i := 0; i < length; i++ {
		child := content
		child.Constraints.Min = l.Axis.Convert(image.Pt(0, minCross))
		child.Constraints.Max = l.Axis.Convert(image.Pt(1e6, maxCross))
		child.Ops = new(op.Ops)
		child.Source = child.Source.Disabled()
		dims := element(child, i)
		heights[i] = l.Axis.Convert(dims.Size).X
	}
	return heights
}

// Layout lays out the list and its scrollbar. The scrollbar occupies space
// beside the list rather than covering its contents, and is drawn only when
// the content is scrollable.
func (l *ScrollList) Layout(gtx layout.Context, th *Theme, length int, element layout.ListElement) layout.Dimensions {
	l.contentChanged = false
	if l.metrics != nil {
		if len(l.metrics.heights) != length {
			panic("widget.ScrollList: exact item height count does not match list length")
		}
		l.rebuildMetrics(l.metrics)
		l.Position.Length = l.metrics.total
		l.itemHeights = make(map[int]int, length)
	}
	if length <= 0 {
		l.bar = scrollbarState{}
		l.itemHeights = nil
		return l.List.Layout(gtx, length, element)
	}

	// Reserve the scrollbar's cross-axis space before laying out the list.
	original := gtx.Constraints
	content, barWidth := l.contentContext(gtx)
	listDims := l.List.Layout(content, length, func(gtx layout.Context, i int) layout.Dimensions {
		dims := element(gtx, i)
		if l.metrics != nil {
			l.itemHeights[i] = l.Axis.Convert(dims.Size).X
			return dims
		}
		if l.itemHeights == nil {
			l.itemHeights = make(map[int]int)
		}
		h := l.Axis.Convert(dims.Size).X
		if old, ok := l.itemHeights[i]; ok && old != h {
			l.contentChanged = true
		}
		l.itemHeights[i] = h
		return dims
	})
	if l.metrics != nil {
		changed := false
		for i, h := range l.itemHeights {
			if l.metrics.heights[i] != h {
				l.metrics.heights[i] = h
				changed = true
			}
		}
		if changed {
			l.rebuildMetrics(l.metrics)
			gtx.Execute(op.InvalidateCmd{})
		}
		l.Position.Length = l.metrics.total
	}
	gtx.Constraints = original
	l.syncFrozenLength(length)

	majorSize := l.Axis.Convert(listDims.Size).X
	viewStart, viewEnd := l.scrollViewport(length, majorSize)

	// Anchor the bar to the trailing edge: east for a vertical list, south
	// for a horizontal one. Include the reserved space in the minimum size.
	gtx.Constraints.Min = listDims.Size
	minCs := l.Axis.Convert(gtx.Constraints.Min)
	minCs.Y += barWidth
	gtx.Constraints.Min = l.Axis.Convert(minCs)
	anchoring := layout.E
	if l.Axis == layout.Horizontal {
		anchoring = layout.S
	}
	anchoring.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return l.layoutScrollbar(gtx, th, length, majorSize, viewStart, viewEnd)
	})

	cross := l.Axis.Convert(listDims.Size)
	cross.Y += barWidth
	listDims.Size = l.Axis.Convert(cross)
	return listDims
}

// layoutScrollbar draws the track and handle and processes their input.
// Drawing and dragging share the same geometry, including the minimum
// handle length, so every visible part of the handle can be grabbed.
func (l *ScrollList) layoutScrollbar(gtx layout.Context, th *Theme, length, majorSize int, viewStart, viewEnd float32) layout.Dimensions {
	maxMajor := l.Axis.Convert(gtx.Constraints.Max).X
	if maxMajor <= 0 {
		return layout.Dimensions{}
	}

	// Set exact axis-independent constraints, then convert them to the
	// list's axis, as Gio's material scrollbar does.
	gtx.Constraints.Min.X = maxMajor
	gtx.Constraints.Min.Y = gtx.Dp(ScrollbarWidthDp)
	gtx.Constraints.Min = l.Axis.Convert(gtx.Constraints.Min)
	gtx.Constraints.Max = gtx.Constraints.Min
	size := gtx.Constraints.Min
	trackLen := float32(l.Axis.Convert(size).X)
	geom, ok := l.newGeometry(length, majorSize, viewStart, viewEnd, trackLen, float32(gtx.Dp(scrollbarHandleMinDp)))
	if !ok {
		l.bar = scrollbarState{}
		return layout.Dimensions{}
	}

	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &l.bar)
	area.Pop()
	l.processScrollbarEvents(gtx, length, geom)

	// Input may have changed the list position. Recompute the geometry so
	// the handle is drawn at its new position in the same frame.
	viewStart, viewEnd = l.scrollViewport(length, majorSize)
	if updated, ok := l.newGeometry(length, majorSize, viewStart, viewEnd, trackLen, float32(gtx.Dp(scrollbarHandleMinDp))); ok {
		geom = updated
	}
	l.bar.handleStart = geom.start
	l.bar.handleLength = geom.length

	fillRect(gtx, 0, 0, float32(size.X), float32(size.Y), th.PanelBot)
	handleColor := th.Sub
	if l.bar.hovered || l.bar.dragging {
		handleColor = th.Lit
	}
	handleSize := l.Axis.Convert(image.Pt(int(math.Round(float64(geom.length))), gtx.Dp(ScrollbarWidthDp)))
	offset := l.Axis.Convert(image.Pt(int(math.Round(float64(geom.start))), 0))
	stack := op.Offset(offset).Push(gtx.Ops)
	radius := gtx.Dp(scrollbarHandleRadiusDp)
	paint.FillShape(gtx.Ops, handleColor, clip.RRect{
		Rect: image.Rectangle{Max: handleSize},
		SW:   radius,
		NW:   radius,
		NE:   radius,
		SE:   radius,
	}.Op(gtx.Ops))
	stack.Pop()
	l.bar.lastScrollPx = l.actualScrollPx(length)
	return layout.Dimensions{Size: size}
}

// processScrollbarEvents implements Windows-style scrollbar input: handle
// presses do not move the handle, drags preserve the grab offset, and track
// presses page by one viewport instead of warping the handle to the pointer.
func (l *ScrollList) processScrollbarEvents(gtx layout.Context, length int, geom scrollbarGeometry) {
	trackLen := geom.travel + geom.length
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: &l.bar,
			Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel |
				pointer.Enter | pointer.Move | pointer.Leave | pointer.Scroll,
			ScrollX: scrollAll,
			ScrollY: scrollAll,
		})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		pos := l.Axis.FConvert(e.Position).X
		switch e.Kind {
		case pointer.Scroll:
			// Wheel input is an external scroll, so release the frozen drag
			// estimate before applying the delta with the usual list direction.
			l.bar.frozenLength = 0
			geom.scrollRange = max(0, l.contentLength(length)-geom.viewportSize)
			l.scrollPixelsClamped(gtx, length, l.Axis.FConvert(e.Scroll).X, geom)
		case pointer.Enter, pointer.Move:
			l.bar.hovered = pos >= geom.start && pos <= geom.start+geom.length
		case pointer.Leave:
			l.bar.hovered = false
		case pointer.Press:
			if e.Buttons != pointer.ButtonPrimary && e.Source != pointer.Touch {
				continue
			}
			pos = clampScrollFloat(pos, 0, trackLen)
			if pos >= geom.start && pos <= geom.start+geom.length {
				l.bar.dragging = true
				l.bar.pointerID = e.PointerID
				l.bar.hovered = true
				l.bar.grabOffset = pos - geom.start
				l.bar.lastHandleStart = geom.start
				l.bar.scrollRemainder = 0
				// Keep the content-length estimate stable during the drag so
				// newly measured variable-height items cannot move the handle
				// out from under the pointer.
				l.bar.frozenLength = float32(l.Position.Length)
				// Normal pressed-pointer delivery is sufficient for dragging;
				// do not execute an additional GrabCmd during Press.
				continue
			}

			// Track click: page up/down once. Do not grab or warp the handle.
			// Like dragging, this is our own scroll, so keep the estimate frozen.
			l.bar.dragging = false
			l.bar.hovered = false
			l.bar.scrollRemainder = 0
			if pos < geom.start {
				l.scrollPixelsClamped(gtx, length, -geom.viewportSize, geom)
			} else if pos > geom.start+geom.length {
				l.scrollPixelsClamped(gtx, length, geom.viewportSize, geom)
			}
		case pointer.Drag:
			if !l.bar.dragging || e.PointerID != l.bar.pointerID {
				continue
			}
			pos = clampScrollFloat(pos, 0, trackLen)
			desired := clampScrollFloat(pos-l.bar.grabOffset, 0, geom.travel)
			l.scrollHandle(gtx, length, desired-l.bar.lastHandleStart, geom)
			l.bar.lastHandleStart = desired
		case pointer.Release, pointer.Cancel:
			if e.PointerID == l.bar.pointerID {
				l.bar.dragging = false
				l.bar.scrollRemainder = 0
				// Keep frozenLength until an external scroll or content
				// change; releasing must not move the handle either.
			}
		}
	}
}

// scrollHandle converts handle movement to content pixels and applies it
// directly to Position.Offset. Unlike ScrollBy's item-count conversion, this
// remains accurate when items have different heights.
func (l *ScrollList) scrollHandle(gtx layout.Context, length int, deltaHandle float32, geom scrollbarGeometry) {
	if deltaHandle == 0 || geom.travel <= 0 {
		return
	}
	deltaPixels := deltaHandle / geom.travel * geom.scrollRange
	l.scrollPixelsClamped(gtx, length, deltaPixels, geom)
}

// scrollPixelsClamped scrolls by content pixels, limited to the current
// scroll range, and lets layout.List normalize Offset using actual heights.
func (l *ScrollList) scrollPixelsClamped(gtx layout.Context, length int, deltaPixels float32, geom scrollbarGeometry) {
	current := l.actualScrollPx(length)
	target := clampScrollFloat(current+deltaPixels, 0, geom.scrollRange)
	l.scrollPixels(gtx, target-current)
}

func (l *ScrollList) scrollPixels(gtx layout.Context, deltaPixels float32) {
	deltaPixels += l.bar.scrollRemainder
	pixels := int(math.Round(float64(deltaPixels)))
	l.bar.scrollRemainder = deltaPixels - float32(pixels)
	if pixels != 0 {
		l.Position.Offset += pixels
		l.Position.BeforeEnd = true
		if l.metrics != nil {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

// newGeometry returns the handle geometry for a viewport. Handle start and
// content scroll offset use the same linear mapping in both directions.
func (l *ScrollList) newGeometry(length, majorSize int, viewStart, viewEnd, trackLen, minHandle float32) (scrollbarGeometry, bool) {
	fraction := viewEnd - viewStart
	scrollRange := max(0, l.contentLength(length)-float32(majorSize))
	if trackLen <= 0 || scrollRange <= 0 || !(fraction > 0 && fraction < 1) {
		return scrollbarGeometry{}, false
	}
	maxViewStart := 1 - fraction
	viewStart = clampScrollFloat(viewStart, 0, maxViewStart)
	handleLen := max(fraction*trackLen, minHandle)
	handleLen = min(handleLen, trackLen)
	travel := trackLen - handleLen
	handleStart := float32(0)
	if travel > 0 && maxViewStart > 0 {
		handleStart = viewStart / maxViewStart * travel
	}
	handleStart = clampScrollFloat(handleStart, 0, travel)
	return scrollbarGeometry{
		start:        handleStart,
		length:       handleLen,
		travel:       travel,
		fraction:     fraction,
		scrollRange:  scrollRange,
		viewportSize: float32(majorSize),
	}, true
}

// syncFrozenLength releases the frozen estimate after an external scroll or
// a real item-height change. Offset normalization from our own pixel scroll
// preserves actualScrollPx and therefore does not release it.
func (l *ScrollList) syncFrozenLength(length int) {
	if l.metrics != nil {
		return
	}
	if l.bar.frozenLength <= 0 || l.bar.dragging {
		return
	}
	if l.contentChanged || math.Abs(float64(l.actualScrollPx(length)-l.bar.lastScrollPx)) > 1 {
		l.bar.frozenLength = 0
	}
}

// contentLength returns the current estimated content height in pixels.
// The estimate stays frozen during and after a handle drag until an external
// scroll or content change, so neither dragging nor releasing moves the handle.
func (l *ScrollList) contentLength(length int) float32 {
	if l.metrics != nil {
		return float32(l.metrics.total)
	}
	if l.bar.frozenLength > 0 {
		return l.bar.frozenLength
	}
	if length <= 0 {
		return 0
	}
	return float32(l.Position.Length)
}

// scrollViewport converts the actual pixel scroll offset and viewport size
// to normalized start/end values.
func (l *ScrollList) scrollViewport(length, majorSize int) (start, end float32) {
	total := l.contentLength(length)
	if length <= 0 || total <= 0 || majorSize <= 0 {
		return 0, 1
	}
	scrollPx := clampScrollFloat(l.actualScrollPx(length), 0, total)
	start = scrollPx / total
	end = clampScrollFloat((scrollPx+float32(majorSize))/total, 0, 1)
	return start, end
}

// actualScrollPx returns the content pixel offset represented by Position.
// Items skipped by Offset normalization have been laid out and measured, so
// their recorded heights give an exact offset even for variable-height items.
// The average is only a fallback for items not measured yet.
func (l *ScrollList) actualScrollPx(length int) float32 {
	if length <= 0 {
		return 0
	}
	if l.metrics != nil {
		first := l.Position.First
		if first < 0 {
			first = 0
		} else if first > length {
			first = length
		}
		return float32(l.Position.Offset + l.metrics.prefix[first])
	}
	first := l.Position.First
	if first < 0 {
		first = 0
	} else if first > length {
		first = length
	}
	average := l.contentLength(length) / float32(length)
	px := float32(l.Position.Offset)
	for i := 0; i < first; i++ {
		if h, ok := l.itemHeights[i]; ok {
			px += float32(h)
		} else {
			px += average
		}
	}
	return px
}

func clampScrollFloat(v, min, max float32) float32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
