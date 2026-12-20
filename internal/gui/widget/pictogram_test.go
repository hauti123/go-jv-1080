package widget

import (
	"math"
	"strings"
	"testing"
)

// TestToneStructPictograms checks the diagrams parsed from the embedded
// doc/tone-struct/structure-01..10.svg: 10 scenes with the tone boxes and
// arrows of each type, and resolved coordinates (the SVGs position elements
// through grid.css custom properties, so this also proves the var/calc
// evaluation).
func TestToneStructPictograms(t *testing.T) {
	if len(ToneStructPictograms) != 10 {
		t.Fatalf("len(ToneStructPictograms) = %d, want 10", len(ToneStructPictograms))
	}
	for i, p := range ToneStructPictograms {
		if len(p.Rects()) < 6 {
			t.Errorf("type %d: %d rects, want at least the 6 tone boxes", i+1, len(p.Rects()))
		}
		if len(p.Lines()) < 4 {
			t.Errorf("type %d: %d lines, want at least 4", i+1, len(p.Lines()))
		}
		if p.W <= 0 || p.H <= 0 {
			t.Errorf("type %d: content bounds = %vx%v, want > 0", i+1, p.W, p.H)
		}
		if got := p.Aspect(); got <= 0 {
			t.Errorf("type %d: aspect = %v, want > 0", i+1, got)
		}
		for _, ln := range p.Lines() {
			if ln.W <= 0 {
				t.Errorf("type %d: line (%v,%v)-(%v,%v) has no stroke width", i+1, ln.X1, ln.Y1, ln.X2, ln.Y2)
			}
		}
		// type 1/2 have no booster/ring mod, types 3-10 exactly one bbox
		// (the dark type-box tab is a separate element)
		bbox := 0
		for _, r := range p.Rects() {
			if strings.Contains(r.Class, "bbox") {
				bbox++
			}
		}
		wantBBox := 0
		if i >= 2 {
			wantBBox = 1
		}
		if bbox != wantBBox {
			t.Errorf("type %d: %d dark bbox (B/R) rects, want %d", i+1, bbox, wantBBox)
		}
	}
}

// TestToneStructPictogramGeometry pins resolved coordinates of type 1
// (structure-01.svg, including its type tab and bounding frame): all
// positions come through the grid.css calc()/var() variables. With
// typetabsx/y=0 and boundingpad=10 the content bounds are x 0..395
// (typetabsx..boundingsx+boundingwidth), y 0..90 (typetabsy..boundingsy+
// boundingheight), so the scene is normalized by (0, 0), W=395, H=90.
func TestToneStructPictogramGeometry(t *testing.T) {
	p := ToneStructPictograms[0]
	if math.Abs(float64(p.W-395)) > 0.01 || math.Abs(float64(p.H-90)) > 0.01 {
		t.Errorf("type 1 content bounds = %vx%v, want 395x90", p.W, p.H)
	}
	// type tab: <rect class="type-box"/> -> x=var(--typetabsx)=0, y=0, 70x20
	if r := p.Rects()[0]; r.Class != "type-box" || r.X != 0 || r.Y != 0 || r.W != 70 || r.H != 20 {
		t.Errorf("type 1 rect[0] = %+v, want type-box at (0,0) 70x20", r)
	}
	// bounding frame: <rect class="bounding-box"/> -> (0,20) 395x70
	if r := p.Rects()[1]; r.Class != "bounding-box" || r.X != 0 || r.Y != 20 || r.W != 395 || r.H != 70 {
		t.Errorf("type 1 rect[1] = %+v, want bounding-box at (0,20) 395x70", r)
	}
	// first tone box: <rect class="box br1 bc1"/> -> x=var(--s1x)=10, y=var(--s1y)=30
	if r := p.Rects()[2]; r.X != 10 || r.Y != 30 || r.W != 50 || r.H != 20 || r.RX != 6 {
		t.Errorf("type 1 rect[2] = %+v, want box br1 bc1 at (10,30) 50x20 rx=6", r)
	}
	// first arrow: ls-x1="--e1x" ls-y1="--m1y" ls-x2="--smx" ls-y2="--m1y"
	// e1x=60, m1y=40, smx=172.5
	ln := p.Lines()[0]
	if math.Abs(float64(ln.X1-60)) > 0.01 || math.Abs(float64(ln.Y1-40)) > 0.01 ||
		math.Abs(float64(ln.X2-172.5)) > 0.01 || math.Abs(float64(ln.Y2-40)) > 0.01 {
		t.Errorf("type 1 line[0] = (%v,%v)-(%v,%v), want (60,40)-(172.5,40)", ln.X1, ln.Y1, ln.X2, ln.Y2)
	}
	// labels: "TYPE 1" typelabel at (ttx, tty) = (35, 11.5), "WG 1" at
	// (m1x, t1y) = (35, 41.5) — the y positions derive from --font-size,
	// overridden to 7px (half the doc font): tty = 10 + 7/2 - 2, t1y = 40 + 7/2 - 2
	if len(p.Texts()) != 7 {
		t.Fatalf("type 1 texts = %d, want 7 (typelabel + 6 box labels)", len(p.Texts()))
	}
	if tx := p.Texts()[0]; tx.S != "TYPE 1" || math.Abs(float64(tx.X-35)) > 0.01 || math.Abs(float64(tx.Y-11.5)) > 0.01 {
		t.Errorf("type 1 text[0] = %+v, want TYPE 1 at (35,11.5)", tx)
	}
	if tx := p.Texts()[1]; tx.S != "WG 1" || math.Abs(float64(tx.X-35)) > 0.01 || math.Abs(float64(tx.Y-41.5)) > 0.01 {
		t.Errorf("type 1 text[1] = %+v, want WG 1 at (35,41.5)", tx)
	}
}

// TestToneStructPictogramUIColors pins the CSS overrides: black boxes with
// green outlines (foreground/background swapped to the UI palette), green
// box labels, halved font size.
func TestToneStructPictogramUIColors(t *testing.T) {
	p := ToneStructPictograms[0]
	green := rgb(ledLit)
	black := rgb(0)
	for _, r := range p.Rects() {
		switch {
		case strings.Contains(r.Class, "bounding-box"):
			if r.Fill != black || r.Stroke != green {
				t.Errorf("bounding-box fill=%v stroke=%v, want black/green", r.Fill, r.Stroke)
			}
		case strings.Contains(r.Class, "box "):
			if r.Fill != black || r.Stroke != green {
				t.Errorf("box %q fill=%v stroke=%v, want black/green", r.Class, r.Fill, r.Stroke)
			}
		case strings.Contains(r.Class, "bbox"):
			if r.Fill != green {
				t.Errorf("bbox fill=%v, want green", r.Fill)
			}
		}
	}
	for _, tx := range p.Texts() {
		if strings.Contains(tx.Class, "boxlabel") && tx.Fill != green {
			t.Errorf("boxlabel %q fill=%v, want green", tx.S, tx.Fill)
		}
		if tx.Size != 7 {
			t.Errorf("text %q size=%v, want 7 (50%% of the doc font)", tx.S, tx.Size)
		}
	}
	for _, ln := range p.Lines() {
		if ln.Stroke != green {
			t.Errorf("line stroke=%v, want green", ln.Stroke)
		}
	}
}

// TestRelabelToneLabels checks the STRUCT 34 variant: box labels shifted to
// tones 3/4, the TYPE n tab label unchanged.
func TestRelabelToneLabels(t *testing.T) {
	rel := RelabelToneLabels(ToneStructPictograms, 3)
	if len(rel) != 10 {
		t.Fatalf("len = %d, want 10", len(rel))
	}
	var labels []string
	for _, tx := range rel[0].Texts() {
		labels = append(labels, tx.S)
	}
	want := []string{"TYPE 1", "WG 3", "TVF 3", "TVA 3", "WG 4", "TVF 4", "TVA 4"}
	if strings.Join(labels, ",") != strings.Join(want, ",") {
		t.Errorf("type 1 relabeled labels = %v, want %v", labels, want)
	}
	// the base pictograms are not modified
	if got := ToneStructPictograms[0].Texts()[1].S; got != "WG 1" {
		t.Errorf("base pictogram modified: text = %q, want WG 1", got)
	}
}

// TestDropdownPictogramRows checks that a dropdown with pictograms uses the
// taller rows and still reports the closed-box height (the open list is an
// overlay), and that a pictogram/option length mismatch disables them.
func TestDropdownPictogramRows(t *testing.T) {
	th := DefaultTheme()
	gtx := smokeGtx(400, 600)
	opts := make([]string, 10)
	for i := range opts {
		opts[i] = "TYPE " + string(rune('1'+i))
	}
	d := NewDropdown("STRUCT 12", "patch/temp/common/struct12", opts)
	if d.hasPics() {
		t.Error("hasPics = true without pictograms, want false")
	}
	if d.rowH(gtx) != gtx.Dp(ddRowDp) {
		t.Errorf("rowH without pics = %d, want %d", d.rowH(gtx), gtx.Dp(ddRowDp))
	}
	d.Pictograms = ToneStructPictograms
	if !d.hasPics() {
		t.Error("hasPics = false with 10 pictograms for 10 options, want true")
	}
	if d.rowH(gtx) != gtx.Dp(ddRowPicDp) {
		t.Errorf("rowH with pics = %d, want %d", d.rowH(gtx), gtx.Dp(ddRowPicDp))
	}
	// closed and open layout must both work and keep the closed height
	// (taller box with pictograms; the open list is an overlay)
	d.Set(3)
	wantH := gtx.Dp(ddButtonPicDp + titleDp)
	if dims := d.Layout(gtx, &th); dims.Size.Y != wantH {
		t.Errorf("closed dims = %v, want height %d", dims.Size, wantH)
	}
	d.open = true
	if dims := d.Layout(gtx, &th); dims.Size.Y != wantH {
		t.Errorf("open dims = %v, want box-only height %d (overlay)", dims.Size, wantH)
	}
	// a length mismatch disables pictograms again
	d.Pictograms = ToneStructPictograms[:5]
	if d.hasPics() {
		t.Error("hasPics = true with 5 pictograms for 10 options, want false")
	}
	if d.rowH(gtx) != gtx.Dp(ddRowDp) {
		t.Errorf("rowH after mismatch = %d, want %d", d.rowH(gtx), gtx.Dp(ddRowDp))
	}
}

// TestDrawPictogramSmoke renders every structure diagram into a small and a
// large rectangle, in normal and inverted colors, to make sure the renderer
// does not panic and scales.
func TestDrawPictogramSmoke(t *testing.T) {
	for _, p := range ToneStructPictograms {
		for _, size := range [][2]int{{140, 18}, {300, 40}} {
			gtx := smokeGtx(400, 100)
			DrawPictogram(gtx, &p, 0, 0, float32(size[0]), float32(size[1]))
			DrawPictogram(gtx, &p, 200, 0, float32(size[0]), float32(size[1]))
		}
	}
}
