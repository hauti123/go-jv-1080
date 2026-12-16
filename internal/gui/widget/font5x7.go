package widget

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
)

// pixFont is the 5x7 dot-matrix font from the gui-proto DC-90 sample: each
// glyph is 7 rows of 5 bits ('1' = lit pixel).
var pixFont = map[string][7]string{
	"A": {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	"B": {"11110", "10001", "10001", "11110", "10001", "10001", "11110"},
	"C": {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	"D": {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	"E": {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	"F": {"11111", "10000", "10000", "11110", "10000", "10000", "10000"},
	"G": {"01110", "10001", "10000", "10111", "10001", "10001", "01111"},
	"H": {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	"I": {"01110", "00100", "00100", "00100", "00100", "00100", "01110"},
	"J": {"00111", "00010", "00010", "00010", "10010", "10010", "01100"},
	"K": {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	"L": {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	"M": {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	"N": {"10001", "10001", "11001", "10101", "10011", "10001", "10001"},
	"O": {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	"P": {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	"Q": {"01110", "10001", "10001", "10101", "10010", "10110", "01101"},
	"R": {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	"S": {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	"T": {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	"U": {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	"V": {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	"W": {"10001", "10001", "10001", "10101", "10101", "10101", "01010"},
	"X": {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
	"Y": {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	"Z": {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
	"0": {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	"1": {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	"2": {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	"3": {"11111", "00010", "00100", "00010", "00001", "10001", "01110"},
	"4": {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	"5": {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	"6": {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	"7": {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	"8": {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	"9": {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	" ": {"00000", "00000", "00000", "00000", "00000", "00000", "00000"},
	"-": {"00000", "00000", "00000", "01110", "00000", "00000", "00000"},
	"+": {"00000", "00100", "00100", "01110", "00100", "00100", "00000"},
	".": {"00000", "00000", "00000", "00000", "00000", "00110", "00110"},
}

// PixelTextSize returns the pixel size of s rendered with the dot-matrix
// font at the given cell size in pixels.
func PixelTextSize(s string, cellPx int) image.Point {
	n := len([]rune(s))
	return image.Pt((n*6-1)*cellPx, 7*cellPx)
}

// DrawPixelText draws s as a green-on-black dot matrix at the current
// origin, cellPx pixels per dot, like the gui-proto drawPixelText.
func DrawPixelText(gtx layout.Context, s string, cellPx int) layout.Dimensions {
	bg := rgb(ledDim)
	bg.A = 140
	return DrawPixelTextColor(gtx, s, cellPx, rgb(ledLit), bg)
}

// DrawPixelTextColor is DrawPixelText with custom colors: lit pixels use
// lit, the unlit dot grid uses bg. Passing a dark lit color renders the
// text "dark" (unlit LED segments).
func DrawPixelTextColor(gtx layout.Context, s string, cellPx int, lit, bg color.NRGBA) layout.Dimensions {
	s = strings.ToUpper(s)
	for i, r := range []rune(s) {
		glyph, ok := pixFont[string(r)]
		if !ok {
			glyph = pixFont[" "]
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				colr := bg
				if glyph[row][col] == '1' {
					colr = lit
				}
				x := (i*6 + col) * cellPx
				y := row * cellPx
				fillRect(gtx, float32(x), float32(y), float32(cellPx), float32(cellPx), colr)
			}
		}
	}
	return layout.Dimensions{Size: PixelTextSize(s, cellPx)}
}

// ledFrame draws a black bezel + dot-matrix display, like a 90s rack unit
// (the gui-proto ledFrame).
func ledFrame(gtx layout.Context, s string, cell unit.Dp) layout.Dimensions {
	cellPx := gtx.Dp(cell)
	pad := gtx.Dp(4)
	sz := PixelTextSize(strings.ToUpper(s), cellPx)
	total := image.Pt(sz.X+2*pad, sz.Y+2*pad)
	fillRect(gtx, 0, 0, float32(total.X), float32(total.Y), rgb(0x6F6D66))
	fillRect(gtx, 2, 2, float32(total.X-4), float32(total.Y-4), rgb(0x050705))
	Offset(gtx, pad, pad, func() { DrawPixelText(gtx, s, cellPx) })
	return layout.Dimensions{Size: total}
}
