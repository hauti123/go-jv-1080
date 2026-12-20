package widget

import (
	"math"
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
		if len(p.Rects) < 6 {
			t.Errorf("type %d: %d rects, want at least the 6 tone boxes", i+1, len(p.Rects))
		}
		if len(p.Lines) < 4 {
			t.Errorf("type %d: %d lines, want at least 4", i+1, len(p.Lines))
		}
		if p.W <= 0 || p.H <= 0 {
			t.Errorf("type %d: content bounds = %vx%v, want > 0", i+1, p.W, p.H)
		}
		if got := p.Aspect(); got <= 0 {
			t.Errorf("type %d: aspect = %v, want > 0", i+1, got)
		}
		for _, ln := range p.Lines {
			if !ln.Arrow {
				t.Errorf("type %d: line (%v,%v)-(%v,%v) has no arrowhead", i+1, ln.X1, ln.Y1, ln.X2, ln.Y2)
			}
		}
		// type 1 has no booster/ring mod, types 3-10 have exactly one dark box
		dark := 0
		for _, r := range p.Rects {
			if r.Fill == rgb(0x1a1a1a) {
				dark++
			}
		}
		wantDark := 0
		if i >= 2 {
			wantDark = 1
		}
		if dark != wantDark {
			t.Errorf("type %d: %d dark (B/R) boxes, want %d", i+1, dark, wantDark)
		}
	}
}

// TestToneStructPictogramGeometry pins resolved coordinates of type 1
// (structure-01.svg): boxes at the grid origins, arrows between the
// box-edge/center anchors — all through the grid.css calc() variables.
// Content bounds of type 1: x 18..393 (s1x..e6x), y 50..100 (s1y..e2y), so
// the scene is normalized by (-18, -50), W=375, H=50.
func TestToneStructPictogramGeometry(t *testing.T) {
	p := ToneStructPictograms[0]
	if math.Abs(float64(p.W-375)) > 0.01 || math.Abs(float64(p.H-50)) > 0.01 {
		t.Errorf("type 1 content bounds = %vx%v, want 375x50", p.W, p.H)
	}
	// first box: <rect class="box br1 bc1"/> -> x=var(--s1x)=18, y=var(--s1y)=50
	r := p.Rects[0]
	if r.X != 0 || r.Y != 0 || r.W != 50 || r.H != 20 || r.RX != 6 {
		t.Errorf("type 1 rect[0] = %+v, want x=0 y=0 w=50 h=20 rx=6 (normalized)", r)
	}
	// first arrow: ls-x1="--e1x" ls-y1="--m1y" ls-x2="--smx" ls-y2="--m1y"
	// e1x=68, m1y=60, smx=180.5 -> normalized (50,10)-(162.5,10)
	ln := p.Lines[0]
	if math.Abs(float64(ln.X1-50)) > 0.01 || math.Abs(float64(ln.Y1-10)) > 0.01 ||
		math.Abs(float64(ln.X2-162.5)) > 0.01 || math.Abs(float64(ln.Y2-10)) > 0.01 {
		t.Errorf("type 1 line[0] = (%v,%v)-(%v,%v), want (50,10)-(162.5,10)", ln.X1, ln.Y1, ln.X2, ln.Y2)
	}
	// labels parsed with their positions: "WG 1" at (m1x, t1y) = (43, 65) -> (25, 15)
	if len(p.Texts) != 6 {
		t.Fatalf("type 1 texts = %d, want 6", len(p.Texts))
	}
	tx := p.Texts[0]
	if tx.S != "WG 1" || math.Abs(float64(tx.X-25)) > 0.01 || math.Abs(float64(tx.Y-15)) > 0.01 {
		t.Errorf("type 1 text[0] = %+v, want WG 1 at (25,15)", tx)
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
	th := DefaultTheme()
	for _, p := range ToneStructPictograms {
		for _, size := range [][2]int{{140, 18}, {300, 40}} {
			gtx := smokeGtx(400, 100)
			DrawPictogram(gtx, &p, 0, 0, float32(size[0]), float32(size[1]), th.Label, th.PanelTop)
			DrawPictogram(gtx, &p, 200, 0, float32(size[0]), float32(size[1]), rgb(0x101210), rgb(ledLit))
		}
	}
}
