package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"

	"go-jv-1080/internal/gui/widget"
)

func TestLoadParamDocs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "docs.md")
	content := "# patch/temp/common/level\n\nMaster output level.\n\n# patch/temp/tone/1/tvf/cutoff\nCutoff frequency of the TVF.\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, err := LoadParamDocs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 {
		t.Fatalf("loaded %d docs, want 2", len(docs))
	}
	if docs["patch/temp/common/level"] != "Master output level." {
		t.Errorf("level doc = %q", docs["patch/temp/common/level"])
	}
	if docs["patch/temp/tone/1/tvf/cutoff"] != "Cutoff frequency of the TVF." {
		t.Errorf("cutoff doc = %q", docs["patch/temp/tone/1/tvf/cutoff"])
	}
	if _, err := LoadParamDocs(filepath.Join(dir, "missing.md")); err == nil {
		t.Error("missing file: want error, got nil")
	}
}

func TestLookupParamDocToneNormalization(t *testing.T) {
	docs := map[string]string{"patch/temp/tone/1/tvf/cutoff": "Cutoff."}
	// tone 3 keys normalize to the documented tone 1 key
	if d, ok := LookupParamDoc(docs, "patch/temp/tone/3/tvf/cutoff"); !ok || d != "Cutoff." {
		t.Errorf("tone 3 lookup = %q, %v; want %q, true", d, ok, "Cutoff.")
	}
	if _, ok := LookupParamDoc(docs, "patch/temp/tone/1/tvf/resonance"); ok {
		t.Error("undocumented key: want ok=false")
	}
	if _, ok := LookupParamDoc(nil, "patch/temp/tone/1/tvf/cutoff"); ok {
		t.Error("nil docs: want ok=false")
	}
}

// docTestKey is a parameter key used by the overlay tests.
const docTestKey = "patch/temp/tone/1/tvf/cutoff"

func newDocTestEditor() (*patchEditor, *input.Router) {
	docs := map[string]string{docTestKey: "Cutoff frequency of the TVF low-pass filter."}
	p, _ := newTestEditorDocs(docs)
	return p, new(input.Router)
}

// itemFrame lays out only the test item at the origin, so its hover area
// is at (0,0)-(knob,knob), and processes the frame with the router.
func docItemFrame(p *patchEditor, r *input.Router, th *widget.Theme, now time.Time) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
	}
	p.layoutItem(gtx, th, item{kind: itemKnob, key: docTestKey})
	r.Frame(ops)
}

// fullFrame lays out the whole editor and processes the frame.
func docFullFrame(p *patchEditor, r *input.Router, th *widget.Theme, now time.Time) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(780, 620)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
	}
	p.Layout(gtx, th)
	r.Frame(ops)
}

func TestDocOverlayOpensAfterFiveSecondHover(t *testing.T) {
	p, r := newDocTestEditor()
	th := widget.DefaultTheme()
	t0 := time.Now()

	docItemFrame(p, r, &th, t0) // register the hover area
	r.Queue(pointer.Event{
		Kind:      pointer.Move,
		Position:  f32.Pt(10, 10), // over the knob
		PointerID: 1,
		Time:      0,
	})
	docItemFrame(p, r, &th, t0) // delivers Enter -> hover starts
	if _, ok := p.hover[docTestKey]; !ok {
		t.Fatal("hover not started after pointer move over the knob")
	}
	if p.docKey != "" {
		t.Fatalf("overlay opened too early (docKey=%q)", p.docKey)
	}

	docFullFrame(p, r, &th, t0.Add(4*time.Second)) // 4 s: still closed
	if p.docKey != "" {
		t.Fatalf("overlay opened after 4 s (docKey=%q), want still closed", p.docKey)
	}
	docFullFrame(p, r, &th, t0.Add(6*time.Second)) // 6 s: open
	if p.docKey != docTestKey {
		t.Fatalf("after 6 s hover docKey = %q, want %q", p.docKey, docTestKey)
	}
	// the overlay itself lays out without panicking
	docFullFrame(p, r, &th, t0.Add(7*time.Second))
	if p.docKey != docTestKey {
		t.Fatalf("overlay closed unexpectedly, docKey = %q", p.docKey)
	}
}

func TestDocOverlayOpensOnRightClick(t *testing.T) {
	p, r := newDocTestEditor()
	th := widget.DefaultTheme()
	t0 := time.Now()

	docItemFrame(p, r, &th, t0) // register the hover area
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonSecondary,
		Position:  f32.Pt(10, 10),
		PointerID: 1,
		Time:      0,
	})
	r.Queue(pointer.Event{
		Kind:      pointer.Release,
		Position:  f32.Pt(10, 10),
		PointerID: 1,
		Time:      time.Millisecond,
	})
	docItemFrame(p, r, &th, t0)
	if p.docKey != docTestKey {
		t.Fatalf("after right-click docKey = %q, want %q", p.docKey, docTestKey)
	}
}

func TestDocOverlayClosesOnClickOutside(t *testing.T) {
	p, r := newDocTestEditor()
	th := widget.DefaultTheme()
	t0 := time.Now()

	docItemFrame(p, r, &th, t0)
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonSecondary,
		Position:  f32.Pt(10, 10),
		PointerID: 1,
		Time:      0,
	})
	r.Queue(pointer.Event{
		Kind:      pointer.Release,
		Position:  f32.Pt(10, 10),
		PointerID: 1,
		Time:      time.Millisecond,
	})
	docItemFrame(p, r, &th, t0)
	if p.docKey != docTestKey {
		t.Fatalf("docKey = %q, want %q", p.docKey, docTestKey)
	}
	docFullFrame(p, r, &th, t0.Add(time.Second)) // registers the scrim
	if p.docKey != docTestKey {
		t.Fatalf("overlay closed before outside click, docKey = %q", p.docKey)
	}
	// click far outside the centered panel, on the scrim
	r.Queue(pointer.Event{
		Kind:      pointer.Press,
		Buttons:   pointer.ButtonPrimary,
		Position:  f32.Pt(770, 610),
		PointerID: 1,
		Time:      2 * time.Second,
	})
	r.Queue(pointer.Event{
		Kind:      pointer.Release,
		Position:  f32.Pt(770, 610),
		PointerID: 1,
		Time:      2*time.Second + time.Millisecond,
	})
	docFullFrame(p, r, &th, t0.Add(3*time.Second))
	if p.docKey != "" {
		t.Fatalf("after outside click docKey = %q, want closed", p.docKey)
	}
}

// TestDocOverlayHoverTimerResetOnKnobChange verifies that changing a
// knob's value while hovering it restarts the 5 s doc-overlay hover
// timer: the overlay must not open while the knob is being turned (a
// mouse-wheel change produces no pointer move that would reset it).
func TestDocOverlayHoverTimerResetOnKnobChange(t *testing.T) {
	p, r := newDocTestEditor()
	th := widget.DefaultTheme()
	t0 := time.Now()

	docItemFrame(p, r, &th, t0) // register the hover area and the knob
	r.Queue(pointer.Event{
		Kind:      pointer.Move,
		Position:  f32.Pt(10, 10), // over the knob
		PointerID: 1,
		Time:      0,
	})
	docItemFrame(p, r, &th, t0) // delivers Enter -> hover starts at t0
	if _, ok := p.hover[docTestKey]; !ok {
		t.Fatal("hover not started after pointer move over the knob")
	}

	// 4 s of hover: still closed
	docFullFrame(p, r, &th, t0.Add(4*time.Second))
	if p.docKey != "" {
		t.Fatalf("overlay opened after 4 s (docKey=%q), want still closed", p.docKey)
	}

	// turn the knob with one mouse-wheel notch at t0+4s: the value
	// change must reset the hover timer to t0+4s (the scroll is routed
	// against the item frame's hit tree, so lay out the item at the
	// origin once more before queueing it)
	docItemFrame(p, r, &th, t0.Add(4*time.Second))
	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Scroll:   f32.Pt(0, -120), // one notch up
		Position: f32.Pt(10, 10),
		Time:     0,
	})
	docItemFrame(p, r, &th, t0.Add(4*time.Second))
	if got := p.knobs[docTestKey].Value(); got == 0 {
		t.Fatal("knob value did not change on scroll")
	}
	since, ok := p.hover[docTestKey]
	if !ok {
		t.Fatal("hover entry lost after knob change")
	}
	if want := t0.Add(4 * time.Second); !since.Equal(want) {
		t.Fatalf("hover timer after knob change = %v, want reset to %v", since, want)
	}

	// 6 s after the hover started (only 2 s after the reset): still closed
	docFullFrame(p, r, &th, t0.Add(6*time.Second))
	if p.docKey != "" {
		t.Fatalf("overlay opened at 6 s although the timer was reset at 4 s (docKey=%q)", p.docKey)
	}
	// 5 s after the reset: open
	docFullFrame(p, r, &th, t0.Add(9*time.Second+time.Millisecond))
	if p.docKey != docTestKey {
		t.Fatalf("5 s after the reset docKey = %q, want %q", p.docKey, docTestKey)
	}
}

// TestRealParamDocsCoverEditor loads the real doc/param-docs.md and
// checks that every parameter key the editor can show has a doc entry.
func TestRealParamDocsCoverEditor(t *testing.T) {
	docs, err := LoadParamDocs(filepath.Join("..", "..", "doc", "param-docs.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) < 150 {
		t.Fatalf("only %d doc entries loaded, want at least 150", len(docs))
	}
	p, _ := newTestEditor()
	missing := 0
	for key := range p.knobs {
		if _, ok := LookupParamDoc(docs, key); !ok {
			missing++
			if missing <= 5 {
				t.Logf("no doc for knob key %s", key)
			}
		}
	}
	for key := range p.toggles {
		if _, ok := LookupParamDoc(docs, key); !ok {
			missing++
			if missing <= 5 {
				t.Logf("no doc for toggle key %s", key)
			}
		}
	}
	for key := range p.dds {
		if _, ok := LookupParamDoc(docs, key); !ok {
			missing++
			if missing <= 5 {
				t.Logf("no doc for dropdown key %s", key)
			}
		}
	}
	for key := range p.envs {
		if _, ok := LookupParamDoc(docs, key); !ok {
			missing++
			if missing <= 5 {
				t.Logf("no doc for envelope key %s", key)
			}
		}
	}
	if _, ok := LookupParamDoc(docs, nameKey); !ok {
		t.Errorf("no doc for name key %s", nameKey)
	}
	if missing > 0 {
		t.Errorf("%d widget keys have no doc entry", missing)
	}
}

// scanPos moves the pointer over a grid of the current tab and returns
// the positions where the hover keys matched: namePos for nameKey and
// togglePos/toggleKey for the first visible common-tab toggle.
func scanPos(p *patchEditor, r *input.Router, frame func()) (namePos image.Point, togglePos image.Point, toggleKey string) {
	namePos, togglePos = image.Pt(-1, -1), image.Pt(-1, -1)
	for y := 35; y < 620 && (namePos.X < 0 || togglePos.X < 0); y += 20 {
		for x := 5; x < 780 && (namePos.X < 0 || togglePos.X < 0); x += 20 {
			r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(x), float32(y)), PointerID: 1, Time: 0})
			frame()
			for k := range p.hover {
				switch {
				case k == nameKey && namePos.X < 0:
					namePos = image.Pt(x, y)
				case togglePos.X < 0 && strings.HasPrefix(k, "patch/temp/common/") && p.toggles[k] != nil:
					togglePos, toggleKey = image.Pt(x, y), k
				}
			}
		}
	}
	return namePos, togglePos, toggleKey
}

// TestDocOverlayRightClickSwitchAndPassthrough verifies with full editor
// frames that: a right-click opens the overlay in one click, a right-click
// on another parameter while the overlay is open switches to it in one
// click, an outside click closes it in the same frame, hover timers
// request continuous frames, and the hover area does not block the
// widget below it (pass-through).
func TestDocOverlayRightClickSwitchAndPassthrough(t *testing.T) {
	docs := map[string]string{
		nameKey:    "Patch name, up to 12 characters.",
		docTestKey: "Cutoff frequency of the TVF low-pass filter.",
	}
	p, _ := newTestEditorDocs(docs)
	r := new(input.Router)
	th := widget.DefaultTheme()
	t0 := time.Now()
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(780, 620)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         t0,
		}
		p.Layout(gtx, &th)
		r.Frame(ops)
		t0 = t0.Add(16 * time.Millisecond)
	}
	for i := 0; i < 5; i++ {
		frame()
	}
	namePos, togglePos, toggleKey := scanPos(p, r, frame)
	if namePos.X < 0 || togglePos.X < 0 {
		t.Fatalf("positions not found: name=%v toggle=%v", namePos, togglePos)
	}
	p.docs[toggleKey] = "A switch."
	rightClick := func(pos image.Point) {
		r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonSecondary, Position: f32.Pt(float32(pos.X), float32(pos.Y)), PointerID: 1, Time: 0})
		r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(float32(pos.X), float32(pos.Y)), PointerID: 1, Time: time.Millisecond})
	}

	// 1) right-click opens in one click
	rightClick(namePos)
	for i := 0; i < 3; i++ {
		frame()
	}
	if p.docKey != nameKey {
		t.Fatalf("after 1st right-click: docKey=%q, want %q", p.docKey, nameKey)
	}
	// 2) right-click on another param while open switches in one click
	rightClick(togglePos)
	for i := 0; i < 3; i++ {
		frame()
	}
	if p.docKey != toggleKey {
		t.Fatalf("after right-click while open: docKey=%q, want switched to %q", p.docKey, toggleKey)
	}
	// 3) outside click closes in the same frame. Use the left section
	// border, away from parameter controls and the right-edge scrollbar.
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(2, 610), PointerID: 1, Time: 0})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(2, 610), PointerID: 1, Time: time.Millisecond})
	frame()
	if p.docKey != "" {
		t.Fatalf("after outside click: docKey=%q, want closed", p.docKey)
	}
	// 4) hover timers request continuous frames (the window is
	// event-driven; without frames the 5 s timer would never fire)
	r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(togglePos.X), float32(togglePos.Y)), PointerID: 1, Time: 0})
	frame()
	if !p.needsFrame() {
		t.Error("needsFrame() = false while hovering, want true")
	}
	// 5) the hover area must not block the widget below it
	before := p.toggles[toggleKey].On()
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(togglePos.X), float32(togglePos.Y)), PointerID: 1, Time: 0})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(float32(togglePos.X), float32(togglePos.Y)), PointerID: 1, Time: time.Millisecond})
	frame()
	if p.toggles[toggleKey].On() == before {
		t.Error("toggle did not flip on primary press (hover area blocked the widget)")
	}
}
