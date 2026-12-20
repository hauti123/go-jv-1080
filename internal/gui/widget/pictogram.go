package widget

import (
	"encoding/xml"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"

	"go-jv-1080/doc/tone-struct"
)

// Pictogram is a tone-structure diagram loaded from an SVG file
// (doc/tone-struct/structure-NN.svg): a vector scene of rects, lines with
// arrowheads and text labels, normalized to its content bounds (W x H).
// DrawPictogram scales it into any target rectangle.
type Pictogram struct {
	W, H  float32
	Rects []picRect
	Lines []picLine
	Texts []picText
}

type picRect struct {
	Class              string // SVG class attribute, e.g. "box br1 bc1", "type-box"
	X, Y, W, H, RX, SW float32
	Fill, Stroke       color.NRGBA
}

type picLine struct {
	X1, Y1, X2, Y2, W float32
	Stroke            color.NRGBA
	Arrow             bool     // draw the "arr" marker head at (X2, Y2)
	arrowTip          float32  // marker geometry in scene units (incl. stroke width)
	arrowBack         float32
	arrowHalf         float32
	arrowFill         color.NRGBA
}

type picText struct {
	Class      string // SVG class attribute, e.g. "boxlabel tr1 tc1", "typelabel"
	X, Y, Size float32
	Anchor     string // text-anchor
	S          string
	Fill       color.NRGBA
}

// Aspect returns the width/height ratio of the pictogram, used to size it
// inside a given height.
func (p Pictogram) Aspect() float32 {
	if p.H <= 0 {
		return 1
	}
	return p.W / p.H
}

// picPad is the padding around a pictogram on its white card.
const picPad = 2

// picSize returns the pictogram size that fits into availH px height and
// maxW px width at the given aspect ratio.
func picSize(aspect float32, availH, maxW int) (w, h int) {
	w = int(float32(availH) * aspect)
	if w > maxW {
		w = maxW
	}
	h = int(float32(w) / aspect)
	return w, h
}

// drawPicCard draws the pictogram centered on a white card with a dark
// border — the look of the doc SVGs (dark lines on a white background),
// readable on the dark panel and on the lit selection bar alike.
func drawPicCard(gtx layout.Context, x, y, w, h int, p *Pictogram) {
	fillRect(gtx, float32(x), float32(y), float32(w), float32(h), rgb(0xFFFFFF))
	strokeRect(gtx, float32(x), float32(y), float32(w), float32(h), 2, rgb(0x1a1a1a))
	DrawPictogram(gtx, p, float32(x+picPad), float32(y+picPad), float32(w-2*picPad), float32(h-2*picPad), rgb(0x1a1a1a), rgb(0xFFFFFF))
}

// mapPictogramColor maps an SVG color to fg (dark colors) or bg (light
// colors) by luminance, so the diagram stays visible on the dark MK-II panel
// and inverts correctly on the lit selection bar.
func mapPictogramColor(c color.NRGBA, fg, bg color.NRGBA) color.NRGBA {
	lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	if lum < 128 {
		return fg
	}
	return bg
}

// DrawPictogram draws p scaled to fit into the rectangle (x, y, w, h),
// centered. Dark SVG colors are drawn with fg, light ones with bg (see
// mapPictogramColor). Text labels are only drawn when they stay legible at
// the target size.
func DrawPictogram(gtx layout.Context, p *Pictogram, x, y, w, h float32, fg, bg color.NRGBA) {
	if p.W <= 0 || p.H <= 0 {
		return
	}
	s := min(w/p.W, h/p.H)
	if s <= 0 {
		return
	}
	ox := x + (w-p.W*s)/2
	oy := y + (h-p.H*s)/2
	// lines first, so the boxes paint over the line ends
	for _, ln := range p.Lines {
		p1 := f32.Pt(ox+ln.X1*s, oy+ln.Y1*s)
		p2 := f32.Pt(ox+ln.X2*s, oy+ln.Y2*s)
		col := mapPictogramColor(ln.Stroke, fg, bg)
		strokeLine(gtx, p1, p2, max(1, ln.W*s), col)
		if ln.Arrow {
			dx, dy := p2.X-p1.X, p2.Y-p1.Y
			n := float32(math.Hypot(float64(dx), float64(dy)))
			if n == 0 {
				continue
			}
			ux, uy := dx/n, dy/n // along the line
			px, py := -uy, ux     // perpendicular
			tip := float32(ln.arrowTip) * s
			back := float32(ln.arrowBack) * s
			half := float32(ln.arrowHalf) * s
			fillPolygon(gtx, []f32.Point{
				f32.Pt(p2.X+ux*tip, p2.Y+uy*tip),
				f32.Pt(p2.X-ux*back+px*half, p2.Y-uy*back+py*half),
				f32.Pt(p2.X-ux*back-px*half, p2.Y-uy*back-py*half),
			}, mapPictogramColor(ln.arrowFill, fg, bg))
		}
	}
	for _, r := range p.Rects {
		rx, ry := ox+r.X*s, oy+r.Y*s
		rw, rh := r.W*s, r.H*s
		fillRect(gtx, rx, ry, rw, rh, mapPictogramColor(r.Fill, fg, bg))
		strokeRect(gtx, rx, ry, rw, rh, int(max(1, r.RX*s)), mapPictogramColor(r.Stroke, fg, bg))
	}
	for _, t := range p.Texts {
		fs := t.Size * s
		if fs < 6 {
			continue // too small to stay legible
		}
		cell := max(1, int(fs/7+0.5))
		tw := PixelTextSize(t.S, cell).X
		tx := ox + t.X*s
		if t.Anchor == "middle" {
			tx -= float32(tw) / 2
		}
		ty := oy + t.Y*s - fs*0.7 // approximate baseline
		Offset(gtx, int(tx), int(ty), func() {
			DrawPixelTextColor(gtx, t.S, cell, mapPictogramColor(t.Fill, fg, bg), color.NRGBA{})
		})
	}
}

// ---------------------------------------------------------------------------
// Loading: parse the embedded SVGs and their stylesheet into pictograms.
// ---------------------------------------------------------------------------

// ToneStructPictograms holds the 10 parsed tone-structure diagrams
// (doc/tone-struct/structure-01..10.svg, embedded through package
// doc/tone-struct), index 0 = structure type 1 ... index 9 = type 10.
// It panics if the embedded assets fail to parse (covered by tests).
var ToneStructPictograms = mustLoadToneStructPictograms()

func mustLoadToneStructPictograms() []Pictogram {
	cssData, err := tonestruct.FS.ReadFile("grid.css")
	if err != nil {
		panic(fmt.Sprintf("tone-struct grid.css: %v", err))
	}
	css := parseCSS(string(cssData))
	out := make([]Pictogram, 10)
	for i := range out {
		name := fmt.Sprintf("structure-%02d.svg", i+1)
		data, err := tonestruct.FS.ReadFile(name)
		if err != nil {
			panic(fmt.Sprintf("tone-struct %s: %v", name, err))
		}
		p, err := parsePictogram(data, css)
		if err != nil {
			panic(fmt.Sprintf("tone-struct %s: %v", name, err))
		}
		out[i] = p
	}
	return out
}

// --- minimal CSS parsing (enough for grid.css) ---

// cssFile holds the :root custom properties and the single-class rules of a
// stylesheet.
type cssFile struct {
	root    map[string]string            // --name: value
	classes map[string]map[string]string // class name -> declarations
}

func parseCSS(src string) *cssFile {
	// strip /* ... */ comments
	var b strings.Builder
	for i := 0; i < len(src); {
		if strings.HasPrefix(src[i:], "/*") {
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				break
			}
			i += 2 + end + 2
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	src = b.String()
	cf := &cssFile{root: map[string]string{}, classes: map[string]map[string]string{}}
	for len(src) > 0 {
		brace := strings.IndexByte(src, '{')
		if brace < 0 {
			break
		}
		sel := strings.TrimSpace(src[:brace])
		rel := strings.IndexByte(src[brace:], '}')
		if rel < 0 {
			break
		}
		body := src[brace+1 : brace+rel]
		src = src[brace+rel+1:]
		decls := map[string]string{}
		for _, d := range strings.Split(body, ";") {
			kv := strings.SplitN(d, ":", 2)
			if len(kv) != 2 {
				continue
			}
			decls[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
		if sel == ":root" {
			for k, v := range decls {
				cf.root[k] = v
			}
		} else if strings.HasPrefix(sel, ".") {
			cf.classes[strings.TrimPrefix(sel, ".")] = decls
		}
	}
	return cf
}

// props merges the declarations of the element's classes (in class order)
// and returns them together with the variable scope (:root custom properties
// plus the element's own --* declarations, e.g. --x/--y of the label
// classes).
func (cf *cssFile) props(classAttr string) (map[string]string, map[string]string) {
	props := map[string]string{}
	vars := map[string]string{}
	for k, v := range cf.root {
		vars[k] = v
	}
	for _, c := range strings.Fields(classAttr) {
		rule, ok := cf.classes[c]
		if !ok {
			continue
		}
		for k, v := range rule {
			props[k] = v
			if strings.HasPrefix(k, "--") {
				vars[k] = v
			}
		}
	}
	return props, vars
}

// cssEval evaluates a CSS length expression: numbers with optional px unit,
// var(--name) references, calc(...) and + - * / ( ) — everything grid.css
// uses to position the diagram elements.
func cssEval(expr string, vars map[string]string) float64 {
	p := &cssParser{s: expr, vars: vars}
	return p.expr()
}

type cssParser struct {
	s    string
	i    int
	vars map[string]string
}

func (p *cssParser) ws() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t' || p.s[p.i] == '\n' || p.s[p.i] == '\r') {
		p.i++
	}
}

func (p *cssParser) expr() float64 {
	v := p.term()
	for {
		p.ws()
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			op := p.s[p.i]
			p.i++
			r := p.term()
			if op == '+' {
				v += r
			} else {
				v -= r
			}
		} else {
			return v
		}
	}
}

func (p *cssParser) term() float64 {
	v := p.factor()
	for {
		p.ws()
		if p.i < len(p.s) && (p.s[p.i] == '*' || p.s[p.i] == '/') {
			op := p.s[p.i]
			p.i++
			r := p.factor()
			if op == '*' {
				v *= r
			} else if r != 0 {
				v /= r
			}
		} else {
			return v
		}
	}
}

func (p *cssParser) factor() float64 {
	p.ws()
	if p.i >= len(p.s) {
		return 0
	}
	switch {
	case p.s[p.i] == '(':
		p.i++
		v := p.expr()
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
		}
		return v
	case p.s[p.i] == '-':
		p.i++
		return -p.factor()
	case strings.HasPrefix(p.s[p.i:], "calc("):
		p.i += len("calc(")
		v := p.expr()
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
		}
		return v
	case strings.HasPrefix(p.s[p.i:], "var("):
		p.i += len("var(")
		start := p.i
		for p.i < len(p.s) && p.s[p.i] != ')' {
			p.i++
		}
		name := strings.TrimSpace(p.s[start:p.i])
		if p.i < len(p.s) {
			p.i++ // ')'
		}
		if raw, ok := p.vars[name]; ok {
			return cssEval(raw, p.vars)
		}
		return 0
	}
	start := p.i
	for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
		p.i++
	}
	num := strings.TrimSuffix(p.s[start:p.i], "px")
	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0
	}
	return v
}

// hexColor parses an SVG color (#rrggbb, #rgb, a few named colors or a
// var(--name) reference into the given variable scope).
func hexColor(s string, vars map[string]string) color.NRGBA {
	s = strings.TrimSpace(s)
	for strings.HasPrefix(s, "var(") {
		end := strings.LastIndexByte(s, ')')
		if end < 0 {
			return rgb(0)
		}
		raw, ok := vars[strings.TrimSpace(s[len("var("):end])]
		if !ok {
			return rgb(0)
		}
		s = strings.TrimSpace(raw)
	}
	if strings.HasPrefix(s, "#") {
		if v, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			switch len(s) - 1 {
			case 6:
				return rgb(uint32(v))
			case 3:
				r, g, b := uint32(v>>8&0xF), uint32(v>>4&0xF), uint32(v&0xF)
				return rgb(r<<20 | r<<16 | g<<12 | g<<8 | b<<4 | b)
			}
		}
	}
	switch s {
	case "blue":
		return rgb(0x0000FF)
	case "white":
		return rgb(0xFFFFFF)
	case "black", "":
		return rgb(0)
	case "none":
		return color.NRGBA{}
	}
	return rgb(0)
}

// --- minimal SVG parsing (the elements used by the tone-struct diagrams) ---

type svgDoc struct {
	Defs   []svgDefs `xml:"defs"`
	Groups []svgG    `xml:"g"`
}

type svgDefs struct {
	Markers []svgMarker `xml:"marker"`
}

type svgMarker struct {
	ID           string `xml:"id,attr"`
	ViewBox      string `xml:"viewBox,attr"`
	RefX         string `xml:"refX,attr"`
	RefY         string `xml:"refY,attr"`
	MarkerWidth  string `xml:"markerWidth,attr"`
	MarkerHeight string `xml:"markerHeight,attr"`
	Paths        []struct {
		D    string `xml:"d,attr"`
		Fill string `xml:"fill,attr"`
	} `xml:"path"`
}

type svgG struct {
	Rects []struct {
		Class string `xml:"class,attr"`
	} `xml:"rect"`
	Texts []struct {
		Class string `xml:"class,attr"`
		Text  string `xml:",chardata"`
	} `xml:"text"`
	Lines []struct {
		Class string `xml:"class,attr"`
		LsX1  string `xml:"ls-x1,attr"`
		LsY1  string `xml:"ls-y1,attr"`
		LsX2  string `xml:"ls-x2,attr"`
		LsY2  string `xml:"ls-y2,attr"`
	} `xml:"line"`
}

// parsePictogram parses one structure SVG into a scene normalized to its
// content bounds. The line coordinates live in ls-x1..ls-y2 attributes as
// CSS variable references (e.g. "--e1x"), which line.js resolves in the
// browser via the grid.css custom properties; here they are evaluated with
// the same stylesheet.
func parsePictogram(data []byte, css *cssFile) (Pictogram, error) {
	var doc svgDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return Pictogram{}, err
	}
	// the "arr" marker (defined but never referenced by marker-end in the
	// SVGs) is applied to every .arrow line, as intended
	var mark *svgMarker
	for i := range doc.Defs {
		for j := range doc.Defs[i].Markers {
			if doc.Defs[i].Markers[j].ID == "arr" {
				mark = &doc.Defs[i].Markers[j]
			}
		}
	}
	var p Pictogram
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	bump := func(x0, y0, x1, y1 float64) {
		minX, minY = math.Min(minX, x0), math.Min(minY, y0)
		maxX, maxY = math.Max(maxX, x1), math.Max(maxY, y1)
	}
	for _, g := range doc.Groups {
		for _, r := range g.Rects {
			// every element of the SVG is rendered as-is, including the
			// type tab (type-box + typelabel) and the bounding-box frame
			props, vars := css.props(r.Class)
			x := cssEval(props["x"], vars)
			y := cssEval(props["y"], vars)
			w := cssEval(props["width"], vars)
			h := cssEval(props["height"], vars)
			p.Rects = append(p.Rects, picRect{
				Class: r.Class,
				X:     float32(x), Y: float32(y), W: float32(w), H: float32(h),
				RX: float32(cssEval(props["rx"], vars)),
				SW: float32(cssEval(props["stroke-width"], vars)),
				Fill:   hexColor(props["fill"], vars),
				Stroke: hexColor(props["stroke"], vars),
			})
			bump(x, y, x+w, y+h)
		}
		for _, ln := range g.Lines {
			props, vars := css.props(ln.Class)
			// ls-* attributes hold a bare custom property name ("--e1x")
			x1 := cssEval("var("+ln.LsX1+")", vars)
			y1 := cssEval("var("+ln.LsY1+")", vars)
			x2 := cssEval("var("+ln.LsX2+")", vars)
			y2 := cssEval("var("+ln.LsY2+")", vars)
			sw := cssEval(props["stroke-width"], vars)
			pl := picLine{
				X1: float32(x1), Y1: float32(y1), X2: float32(x2), Y2: float32(y2),
				W: float32(sw), Stroke: hexColor(props["stroke"], vars),
				Arrow: strings.Contains(ln.Class, "arrow") && mark != nil,
			}
			if pl.Arrow {
				// marker geometry: viewBox scaled into markerWidth/Height
				// stroke-width units, anchored at (refX, refY); the marker
				// path is a triangle spanning the viewBox
				vb := strings.Fields(mark.ViewBox) // "0 0 10 10"
				vbW := atof(vb[2])
				refX := atof(mark.RefX)
				refY := atof(mark.RefY)
				mw := atof(mark.MarkerWidth)
				m := mw / vbW * sw
				pl.arrowTip = float32((vbW - refX) * m)
				pl.arrowBack = float32(refX * m)
				pl.arrowHalf = float32(refY * m)
				if len(mark.Paths) > 0 {
					pl.arrowFill = hexColor(mark.Paths[0].Fill, css.root)
				}
			}
			p.Lines = append(p.Lines, pl)
			bump(x1, y1, x2, y2)
		}
		for _, t := range g.Texts {
			props, vars := css.props(t.Class)
			tx, ty := parseTranslate(props["transform"], vars)
			size := cssEval(props["font-size"], vars)
			p.Texts = append(p.Texts, picText{
				Class: t.Class,
				X:     float32(tx), Y: float32(ty), Size: float32(size),
				Anchor: props["text-anchor"], S: strings.TrimSpace(t.Text),
				Fill: hexColor(props["fill"], vars),
			})
			bump(tx, ty-size, tx, ty)
		}
	}
	if math.IsInf(minX, 1) {
		return Pictogram{}, fmt.Errorf("no drawable elements")
	}
	// normalize to the content bounds
	for i := range p.Rects {
		p.Rects[i].X -= float32(minX)
		p.Rects[i].Y -= float32(minY)
	}
	for i := range p.Lines {
		p.Lines[i].X1 -= float32(minX)
		p.Lines[i].Y1 -= float32(minY)
		p.Lines[i].X2 -= float32(minX)
		p.Lines[i].Y2 -= float32(minY)
	}
	for i := range p.Texts {
		p.Texts[i].X -= float32(minX)
		p.Texts[i].Y -= float32(minY)
	}
	p.W = float32(maxX - minX)
	p.H = float32(maxY - minY)
	return p, nil
}

// parseTranslate evaluates "translate(var(--x), var(--y))" label transforms.
func parseTranslate(transform string, vars map[string]string) (float64, float64) {
	open := strings.IndexByte(transform, '(')
	if open < 0 {
		return 0, 0
	}
	close := strings.LastIndexByte(transform, ')') // the var() args contain ')' too
	if close < open {
		return 0, 0
	}
	args := strings.Split(transform[open+1:close], ",")
	var x, y float64
	if len(args) > 0 {
		x = cssEval(args[0], vars)
	}
	if len(args) > 1 {
		y = cssEval(args[1], vars)
	}
	return x, y
}

func atof(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return v
}
