package gui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
)

func newPatchTabKeyTestEditor() (*patchEditor, *input.Router, *widget.Theme) {
	p := &patchEditor{
		tabs:     widget.NewTabs([]string{"COMMON", "TONE 1", "TONE 2", "TONE 3", "TONE 4"}),
		dds:      make(map[string]*widget.Dropdown),
		efxPrmDD: make(map[string]*widget.Dropdown),
		waves:    make(map[int]*waveSel),
	}
	th := widget.DefaultTheme()
	return p, new(input.Router), &th
}

func patchTabTestFrame(p *patchEditor, r *input.Router, th *widget.Theme, extra func(layout.Context)) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(500, 400)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	p.handleTabKeys(gtx)
	if extra != nil {
		extra(gtx)
	}
	r.Frame(ops)
}

func queuePatchTabKey(r *input.Router, name key.Name, modifiers key.Modifiers) {
	r.Queue(key.Event{Name: name, Modifiers: modifiers, State: key.Press})
}

func queuePatchTab(r *input.Router, shift bool) {
	modifiers := key.Modifiers(0)
	if shift {
		modifiers = key.ModShift
	}
	r.Queue(input.SystemEvent{Event: key.Event{Name: key.NameTab, Modifiers: modifiers, State: key.Press}})
}

func TestPatchEditorTabShortcuts(t *testing.T) {
	p, r, th := newPatchTabKeyTestEditor()
	frame := func() { patchTabTestFrame(p, r, th, nil) }
	frame() // register the key filters

	for _, tc := range []struct {
		name key.Name
		want int
	}{{"1", 1}, {"2", 2}, {"3", 3}, {"4", 4}, {"C", 0}} {
		p.tabs.Select(4)
		queuePatchTabKey(r, tc.name, key.ModAlt)
		frame()
		if p.tabs.Selected != tc.want {
			t.Errorf("ALT-%s selected %d, want %d", tc.name, p.tabs.Selected, tc.want)
		}
	}
}

func TestPatchEditorTabCyclingWrapsBothDirections(t *testing.T) {
	p, r, th := newPatchTabKeyTestEditor()
	frame := func() { patchTabTestFrame(p, r, th, nil) }
	frame()

	for _, want := range []int{1, 2, 3, 4, 0} {
		queuePatchTab(r, false)
		frame()
		if p.tabs.Selected != want {
			t.Errorf("TAB selected %d, want %d", p.tabs.Selected, want)
		}
	}
	for _, want := range []int{4, 3, 2, 1, 0} {
		queuePatchTab(r, true)
		frame()
		if p.tabs.Selected != want {
			t.Errorf("SHIFT-TAB selected %d, want %d", p.tabs.Selected, want)
		}
	}
}

func TestPatchEditorTabShortcutsYieldToOpenDropdown(t *testing.T) {
	p, r, th := newPatchTabKeyTestEditor()
	d := widget.NewDropdown("TEST", "test", []string{"A", "B"})
	p.dds["test"] = d
	frame := func() {
		patchTabTestFrame(p, r, th, func(gtx layout.Context) { d.Layout(gtx, th) })
	}
	click := func(x, y float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
		r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
	}

	frame()
	click(50, 10, time.Second)
	frame()
	if !d.IsOpen() {
		t.Fatal("dropdown did not open")
	}
	queuePatchTabKey(r, "2", key.ModAlt)
	frame()
	if p.tabs.Selected != 0 {
		t.Errorf("ALT-2 while dropdown open selected %d, want 0", p.tabs.Selected)
	}
	queuePatchTab(r, false)
	frame()
	if p.tabs.Selected != 0 {
		t.Errorf("TAB while dropdown open selected %d, want 0", p.tabs.Selected)
	}

	queuePatchTabKey(r, key.NameEscape, 0)
	frame()
	if d.IsOpen() {
		t.Fatal("dropdown did not close on Escape")
	}
	frame() // register patch-editor filters again after the dropdown closes
	queuePatchTabKey(r, "2", key.ModAlt)
	frame()
	if p.tabs.Selected != 2 {
		t.Errorf("ALT-2 after dropdown close selected %d, want 2", p.tabs.Selected)
	}
}

func TestPatchEditorTabShortcutsYieldToNameField(t *testing.T) {
	p, r, th := newPatchTabKeyTestEditor()
	p.name = widget.NewTextField("NAME", nameKey, 12)
	frame := func() {
		patchTabTestFrame(p, r, th, func(gtx layout.Context) { p.name.Layout(gtx, th) })
	}
	click := func(x, y float32, tm time.Duration) {
		r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: tm})
		r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(x, y), PointerID: 1, Time: tm + time.Millisecond})
	}

	frame()
	click(20, 10, time.Second)
	frame()
	if !p.name.HasFocus(layout.Context{Source: r.Source()}) {
		t.Fatal("NAME field did not take focus")
	}
	queuePatchTabKey(r, "2", key.ModAlt)
	frame()
	if p.tabs.Selected != 0 {
		t.Errorf("ALT-2 while NAME focused selected %d, want 0", p.tabs.Selected)
	}
	queuePatchTab(r, false)
	frame()
	if p.tabs.Selected != 0 {
		t.Errorf("TAB while NAME focused selected %d, want 0", p.tabs.Selected)
	}

	r.Source().Execute(key.FocusCmd{})
	frame()
	frame()
	queuePatchTabKey(r, "2", key.ModAlt)
	frame()
	if p.tabs.Selected != 2 {
		t.Errorf("ALT-2 after NAME focus cleared selected %d, want 2", p.tabs.Selected)
	}
}

func TestPatchEditorLayoutHandlesTabShortcuts(t *testing.T) {
	p, _ := newTestEditor()
	r := new(input.Router)
	th := widget.DefaultTheme()
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(780, 40000)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		p.Layout(gtx, &th)
		r.Frame(ops)
	}

	frame()
	queuePatchTabKey(r, "3", key.ModAlt)
	frame()
	if p.tabs.Selected != 3 {
		t.Errorf("ALT-3 through Layout selected %d, want 3", p.tabs.Selected)
	}
	queuePatchTab(r, false)
	frame()
	if p.tabs.Selected != 4 {
		t.Errorf("TAB through Layout selected %d, want 4", p.tabs.Selected)
	}
}

func TestPatchEditorToneToggleRequestsDimmingRedraw(t *testing.T) {
	p, _ := newTestEditor()
	p.tabs.Select(1)
	r := new(input.Router)
	th := widget.DefaultTheme()
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(780, 40000)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		p.Layout(gtx, &th)
		r.Frame(ops)
	}

	frame()
	if _, pending := r.WakeupTime(); pending {
		t.Fatal("unexpected redraw before the tone toggle click")
	}
	y, ok := p.itemTop["patch/temp/tone/1"]
	if !ok {
		t.Fatal("tone wave row has no recorded layout position")
	}
	toggle := p.toggles[toneKey(1, "", "switch")]
	before := toggle.On()
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(20, float32(y+20)), PointerID: 1, Time: time.Second})
	r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(20, float32(y+20)), PointerID: 1, Time: time.Second + time.Millisecond})
	frame()
	if toggle.On() == before {
		t.Fatal("tone toggle did not change on click")
	}
	if got, want := p.tabs.Dimmed[1], !toggle.On(); got != want {
		t.Errorf("Dimmed[1] after toggle = %v, want %v", got, want)
	}
	if _, pending := r.WakeupTime(); !pending {
		t.Error("tone toggle did not request a redraw for its tab title")
	}
	frame()
	if _, pending := r.WakeupTime(); pending {
		t.Error("stable frame after the toggle requested a continuous redraw")
	}
}

func TestPatchEditorTabDimmingFollowsToneSwitches(t *testing.T) {
	p, _ := newTestEditor()
	p.updateTabDimming()
	wantInitial := []bool{false, true, true, true, true}
	for i, want := range wantInitial {
		if p.tabs.Dimmed[i] != want {
			t.Errorf("initial Dimmed[%d] = %v, want %v", i, p.tabs.Dimmed[i], want)
		}
	}

	for tone := 1; tone <= 4; tone++ {
		p.applyParam(toneKey(tone, "", "switch"), 1)
	}
	p.updateTabDimming()
	for i, dimmed := range p.tabs.Dimmed {
		if dimmed {
			t.Errorf("Dimmed[%d] = true with every tone on", i)
		}
	}

	p.applyParam(toneKey(2, "", "switch"), 0)
	p.tabs.Select(2)
	p.updateTabDimming()
	if !p.tabs.Dimmed[2] {
		t.Error("selected inactive TONE 2 tab is not dimmed")
	}
	if p.tabs.Dimmed[0] {
		t.Error("COMMON tab must never be dimmed")
	}
}
