package widget

import (
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
)

// Icon is a small vector glyph for the player controls, drawn in the
// MK-II style with the existing primitives (the usual media-control
// symbols: play, pause, stop, skip back/forward, folder, gear).
type Icon int

const (
	IconPlay Icon = iota
	IconPause
	IconStop
	IconBack10
	IconFwd10
	IconFolder
	IconGear
	IconConfig
)

// DrawIcon draws icon centered in the square (x, y, size x size) in col.
func DrawIcon(gtx layout.Context, icon Icon, x, y, size int, col color.NRGBA) {
	s := float32(size)
	cx := float32(x) + s/2
	cy := float32(y) + s/2
	m := s * 0.18 // margin
	w := s - 2*m  // glyph width
	h := s - 2*m
	switch icon {
	case IconPlay:
		fillPolygon(gtx, []f32.Point{
			f32.Pt(float32(x)+m, float32(y)+m),
			f32.Pt(float32(x)+m, float32(y)+m+h),
			f32.Pt(float32(x)+m+w, cy),
		}, col)
	case IconPause:
		bw := w * 0.3
		fillRect(gtx, float32(x)+m, float32(y)+m, bw, h, col)
		fillRect(gtx, float32(x)+m+w-bw, float32(y)+m, bw, h, col)
	case IconStop:
		fillRect(gtx, float32(x)+m, float32(y)+m, w, h, col)
	case IconBack10:
		// double triangle pointing left with a "10" below
		tri := func(x0 float32) {
			fillPolygon(gtx, []f32.Point{
				f32.Pt(x0+w*0.55, cy-h*0.28),
				f32.Pt(x0+w*0.55, cy+h*0.28),
				f32.Pt(x0, cy),
			}, col)
		}
		tri(m)
		tri(m + w*0.45)
		drawIconText(gtx, "10", x, y+int(s*0.62), int(s*0.38), col)
	case IconFwd10:
		tri := func(x0 float32) {
			fillPolygon(gtx, []f32.Point{
				f32.Pt(x0, cy-h*0.28),
				f32.Pt(x0, cy+h*0.28),
				f32.Pt(x0+w*0.55, cy),
			}, col)
		}
		tri(m)
		tri(m + w*0.45)
		drawIconText(gtx, "10", x, y+int(s*0.62), int(s*0.38), col)
	case IconFolder:
		fillRect(gtx, float32(x)+m, cy-h*0.15, w, h*0.55, col)
		fillRect(gtx, float32(x)+m, cy-h*0.38, w*0.4, h*0.25, col)
	case IconGear, IconConfig:
		// gear: ring with 8 teeth
		strokeArc(gtx, float64(cx), float64(cy), float64(s*0.26), 0, 360, s*0.10, col)
		for i := 0; i < 8; i++ {
			deg := float64(i) * 45
			p1 := polarPt(float64(cx), float64(cy), float64(s*0.30), deg)
			p2 := polarPt(float64(cx), float64(cy), float64(s*0.44), deg)
			strokeLine(gtx, p1, p2, s*0.09, col)
		}
		fillCircle(gtx, float64(cx), float64(cy), float64(s*0.10), col)
	}
}

// drawIconText draws a small centered text inside the icon square.
func drawIconText(gtx layout.Context, s string, x, y, size int, col color.NRGBA) {
	cell := gtx.Dp(FontCellDp)
	if cell < 1 {
		cell = 1
	}
	sz := PixelTextSize(s, cell)
	// scale down if the text does not fit
	for sz.X > size && cell > 1 {
		cell--
		sz = PixelTextSize(s, cell)
	}
	Offset(gtx, x+(size-sz.X)/2, y, func() {
		DrawPixelTextColor(gtx, s, cell, col, color.NRGBA{})
	})
}
