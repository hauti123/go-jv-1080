package gui

import (
	"os"
	"path/filepath"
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
