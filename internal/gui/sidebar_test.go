package gui

import (
	"image"
	"slices"
	"strings"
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
	"go-jv-1080/internal/jv1080"
)

// newTestSidebar returns a sidebar with a recording OnSelect and all four
// expansion slots configured, so all 11 group subtabs are visible.
func newTestSidebar() (*sidebar, *[]sidebarKind, *[]int, *[]int) {
	var kinds []sidebarKind
	var groups, numbers []int
	s := newSidebar(func(kind sidebarKind, group, number int) {
		kinds = append(kinds, kind)
		groups = append(groups, group)
		numbers = append(numbers, number)
	})
	s.SetExpansionBoards(map[jv1080.Bank]string{
		jv1080.BankExpA: "SR-JV80-12",
		jv1080.BankExpB: "SR-JV80-04",
		jv1080.BankExpC: "SR-JV80-01",
		jv1080.BankExpD: "SR-JV80-16",
	})
	return s, &kinds, &groups, &numbers
}

func TestSidebarStructure(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	// two tabs: PATCH / PERFORMANCE
	if len(s.tabs.Labels) != 2 || s.tabs.Labels[0] != "PATCH" || s.tabs.Labels[1] != "PERFORMANCE" {
		t.Errorf("tabs = %v, want [PATCH PERFORMANCE]", s.tabs.Labels)
	}
	// 11 group subtabs in two rows, matching jv1080.Banks
	if len(sidebarGroups) != len(jv1080.Banks) {
		t.Errorf("sidebarGroups = %d, want %d (len Banks)", len(sidebarGroups), len(jv1080.Banks))
	}
	labels := append([]string{}, s.groups[0].Labels...)
	labels = append(labels, s.groups[1].Labels...)
	want := []string{"USER", "PR-A", "PR-B", "PR-C", "GM", "CD-A", "CD-B", "XP-A", "XP-B", "XP-C", "XP-D"}
	if len(labels) != len(want) {
		t.Fatalf("group labels = %v, want %v", labels, want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Errorf("group label %d = %q, want %q", i, labels[i], want[i])
		}
		if sidebarGroups[i].bank != jv1080.Banks[i] {
			t.Errorf("group %d bank = %v, want %v", i, sidebarGroups[i].bank, jv1080.Banks[i])
		}
	}
	// initially: patch tab, USER group, visible, nothing selected
	if s.kind != sidebarPatch || s.group != 0 || !s.visible || s.selected != 0 {
		t.Errorf("initial state: kind=%v group=%d visible=%v selected=%d", s.kind, s.group, s.visible, s.selected)
	}
	// entry counts: 128 patches, 32 performances
	if n := s.entryCount(); n != jv1080.PatchCount {
		t.Errorf("patch entry count = %d, want %d", n, jv1080.PatchCount)
	}
	s.setKind(sidebarPerformance)
	if n := s.entryCount(); n != jv1080.PerformanceCount {
		t.Errorf("performance entry count = %d, want %d", n, jv1080.PerformanceCount)
	}
	// XP-A holds the 256-patch SR-JV80-12 (see newTestSidebar)
	s.setKind(sidebarPatch)
	s.setGroup(7) // XP-A
	if n := s.entryCount(); n != jv1080.ExpansionPatchCount {
		t.Errorf("expansion patch entry count = %d, want %d", n, jv1080.ExpansionPatchCount)
	}
	s.setGroup(0)
}

func TestSidebarExpansionEntryCount(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	// XP-A holds the 255-patch SR-JV80-08, XP-C the 256-patch SR-JV80-12,
	// XP-B a board without a transcribed patch list.
	s.SetExpansionBoards(map[jv1080.Bank]string{
		jv1080.BankExpA: "SR-JV80-08",
		jv1080.BankExpB: "SR-JV80-04",
		jv1080.BankExpC: "SR-JV80-12",
		jv1080.BankExpD: "SR-JV80-16",
	})
	s.setGroup(7) // XP-A
	if n := s.entryCount(); n != 255 {
		t.Errorf("XP-A (SR-JV80-08) entry count = %d, want 255", n)
	}
	s.setGroup(9) // XP-C
	if n := s.entryCount(); n != jv1080.ExpansionPatchCount {
		t.Errorf("XP-C (SR-JV80-12) entry count = %d, want %d", n, jv1080.ExpansionPatchCount)
	}
	s.setGroup(8) // XP-B, no transcribed patch list
	if n := s.entryCount(); n != jv1080.ExpansionPatchCount {
		t.Errorf("XP-B (SR-JV80-04) entry count = %d, want %d", n, jv1080.ExpansionPatchCount)
	}
	s.setGroup(0)
}

func TestSidebarRowLabels(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	// preset banks have factory names without a device
	if got := s.rowLabel(sidebarPatch, 1, 1); got != "001 64voicePiano" {
		t.Errorf("PR-A 001 label = %q, want %q", got, "001 64voicePiano")
	}
	// GM bank factory name
	if got := s.rowLabel(sidebarPatch, 4, 128); got != "128 Gun Shot" {
		t.Errorf("GM 128 label = %q, want %q", got, "128 Gun Shot")
	}
	// user bank: no name until the device delivers one
	if got := s.rowLabel(sidebarPatch, 0, 5); got != "005" {
		t.Errorf("USER 005 label = %q, want %q", got, "005")
	}
	s.SetName(sidebarPatch, 0, 5, "MY BASS")
	if got := s.rowLabel(sidebarPatch, 0, 5); got != "005 MY BASS" {
		t.Errorf("USER 005 label after SetName = %q, want %q", got, "005 MY BASS")
	}
	// names are per kind/group/number
	if got := s.rowLabel(sidebarPerformance, 0, 5); got != "005" {
		t.Errorf("performance USER 005 label = %q, want %q (separate cache)", got, "005")
	}
	// expansion banks show the static board patch names (XP-A = SR-JV80-12)
	if got := s.rowLabel(sidebarPatch, 7, 1); got != "001 Phat Boyz" {
		t.Errorf("XP-A 001 label = %q, want %q", got, "001 Phat Boyz")
	}
	if got := s.rowLabel(sidebarPatch, 7, 256); got != "256 Perc. Menu" {
		t.Errorf("XP-A 256 label = %q, want %q", got, "256 Perc. Menu")
	}
	// an expansion board without a transcribed patch list shows plain numbers
	s.SetExpansionBoards(map[jv1080.Bank]string{jv1080.BankExpA: "SR-JV80-01"})
	if got := s.rowLabel(sidebarPatch, 7, 1); got != "001" {
		t.Errorf("XP-A (SR-JV80-01) 001 label = %q, want %q", got, "001")
	}
	s.SetExpansionBoards(map[jv1080.Bank]string{
		jv1080.BankExpA: "SR-JV80-12", jv1080.BankExpB: "SR-JV80-04",
		jv1080.BankExpC: "SR-JV80-01", jv1080.BankExpD: "SR-JV80-16",
	})
}

func TestSidebarFilterMatchesFullRowLabel(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	s.SetName(sidebarPatch, 0, 5, "MY BASS")
	s.SetName(sidebarPatch, 0, 6, "Bass Two")
	s.SetName(sidebarPatch, 0, 7, "OTHER")

	for _, tc := range []struct {
		query string
		want  []int
	}{
		{query: "bass", want: []int{5, 6}},    // case-insensitive name match
		{query: "005", want: []int{5}},        // number match
		{query: "005 my", want: []int{5}},     // full row label, across number and name
		{query: "006 BASS", want: []int{6}},   // case-insensitive full label
		{query: "my 005", want: []int{}},      // contains, not separate tokens
		{query: "not present", want: []int{}}, // no matches
	} {
		s.search.Set(tc.query)
		if got := s.filteredEntries(); !slices.Equal(got, tc.want) {
			t.Errorf("filteredEntries(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
	s.search.Set("")
	if got := len(s.filteredEntries()); got != jv1080.PatchCount {
		t.Errorf("empty query shows %d entries, want %d", got, jv1080.PatchCount)
	}
}

func TestSidebarFilterBothKindsAndClearOnSwitch(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	s.SetName(sidebarPatch, 0, 5, "MY BASS")
	s.SetName(sidebarPerformance, 0, 3, "LIVE SET")

	s.search.Set("bass")
	if got := s.filteredEntries(); !slices.Equal(got, []int{5}) {
		t.Errorf("patch filter = %v, want [5]", got)
	}
	s.setKind(sidebarPerformance)
	if got := s.search.Text(); got != "" {
		t.Errorf("query after kind switch = %q, want empty", got)
	}
	s.search.Set("003 live")
	if got := s.filteredEntries(); !slices.Equal(got, []int{3}) {
		t.Errorf("performance filter = %v, want [3]", got)
	}
	s.setGroup(1)
	if got := s.search.Text(); got != "" {
		t.Errorf("query after group switch = %q, want empty", got)
	}
}

func TestSidebarGroupSwitch(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	var shown []int
	s.OnShow = func(kind sidebarKind, group int) { shown = append(shown, group) }
	s.setGroup(8) // XP-B
	if s.group != 8 || s.selected != 0 {
		t.Errorf("after setGroup(8): group=%d selected=%d", s.group, s.selected)
	}
	if len(shown) != 1 || shown[0] != 8 {
		t.Errorf("OnShow calls = %v, want [8]", shown)
	}
	// the subtab of row 1 index 2 is highlighted, row 0 has none
	if s.groups[1].Selected != 2 {
		t.Errorf("row 1 selected = %d, want 2", s.groups[1].Selected)
	}
	if s.groups[0].Selected != -1 {
		t.Errorf("row 0 selected = %d, want -1 (cleared)", s.groups[0].Selected)
	}
	s.setGroup(8) // no change, no callback
	if len(shown) != 1 {
		t.Errorf("OnShow calls after repeat = %v, want [8]", shown)
	}
	// kind switch keeps the group, resets the selection, reports OnShow
	s.selected = 42
	s.setKind(sidebarPerformance)
	if s.kind != sidebarPerformance || s.group != 8 || s.selected != 0 {
		t.Errorf("after setKind: kind=%v group=%d selected=%d", s.kind, s.group, s.selected)
	}
	if s.tabs.Selected != 1 {
		t.Errorf("tabs selected = %d, want 1", s.tabs.Selected)
	}
	if len(shown) != 2 || shown[1] != 8 {
		t.Errorf("OnShow calls = %v, want [8 8]", shown)
	}
}

// sidebarFrame runs one layout frame of the sidebar with a real input
// router, like the widget tests do.
func sidebarFrame(r *input.Router, s *sidebar, th *widget.Theme, w, h int) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Source:      r.Source(),
		Ops:         ops,
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	s.Layout(gtx, th)
	r.Frame(ops)
}

const (
	sidebarSearchCenterY   = 89  // tabs/groups 72 + search inset 6 + half of 22
	sidebarFirstRowCenterY = 114 // list starts at 106; first 16 px row center
)

// click queues a press+release pair at (x, y) — one click — and a second
// pair within the double-click duration — a double click when combined.
func click(r *input.Router, x, y float32, t0 time.Duration) {
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y), PointerID: 1, Time: t0})
	r.Queue(pointer.Event{Kind: pointer.Release, Buttons: 0, Position: f32.Pt(x, y), PointerID: 1, Time: t0 + 10*time.Millisecond})
}

func TestSidebarDoubleClickSelects(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, kinds, groups, numbers := newTestSidebar()

	sidebarFrame(r, s, &th, 300, 400) // register the row tags
	// The search field sits above the list; the first row center is y=114.
	click(r, 100, sidebarFirstRowCenterY, time.Second)                     // single click: no selection
	click(r, 100, sidebarFirstRowCenterY, time.Second+50*time.Millisecond) // second click: double click
	sidebarFrame(r, s, &th, 300, 400)

	if len(*kinds) != 1 || (*kinds)[0] != sidebarPatch || (*groups)[0] != 0 || (*numbers)[0] != 1 {
		t.Errorf("OnSelect = kind %v group %v number %v, want [PATCH 0 1]", *kinds, *groups, *numbers)
	}
	if s.selected != 1 {
		t.Errorf("selected = %d, want 1", s.selected)
	}

	// a single click alone does not select
	*kinds, *groups, *numbers = nil, nil, nil
	click(r, 100, sidebarFirstRowCenterY+16, time.Second+2*time.Second) // row 2, long after the last click
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 0 {
		t.Errorf("single click selected %v, want none", *numbers)
	}
}

func TestSidebarDoubleClickWindow(t *testing.T) {
	// two presses 400 ms apart on the same row count as a double click
	// (Gio's gesture.Click would miss them: its window is 200 ms)
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, kinds, groups, numbers := newTestSidebar()
	sidebarFrame(r, s, &th, 300, 400)
	click(r, 100, sidebarFirstRowCenterY, time.Second)
	click(r, 100, sidebarFirstRowCenterY, time.Second+400*time.Millisecond)
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 1 || (*numbers)[0] != 1 {
		t.Errorf("double click 400 ms apart: OnSelect numbers = %v, want [1]", *numbers)
	}

	// presses 600 ms apart do not
	*kinds, *groups, *numbers = nil, nil, nil
	click(r, 100, sidebarFirstRowCenterY+16, time.Second+2*time.Second)
	click(r, 100, sidebarFirstRowCenterY+16, time.Second+2*time.Second+600*time.Millisecond)
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 0 {
		t.Errorf("clicks 600 ms apart selected %v, want none", *numbers)
	}
}

func TestSidebarDoubleClickSelectsClickedRow(t *testing.T) {
	// row n center y = 106 + (n-1)*16 + 8; click row 5 (y=178)
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, _, _, numbers := newTestSidebar()
	sidebarFrame(r, s, &th, 300, 400)
	click(r, 100, sidebarFirstRowCenterY+4*16, time.Second)
	click(r, 100, sidebarFirstRowCenterY+4*16, time.Second+100*time.Millisecond)
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 1 || (*numbers)[0] != 5 {
		t.Errorf("double click on row 5: numbers = %v, want [5]", *numbers)
	}

	// scrolled two rows down (First=2, Offset=0): row 1 on screen is entry 3
	*numbers = nil
	s.list.Position.First = 2
	s.list.Position.Offset = 0
	sidebarFrame(r, s, &th, 300, 400)
	click(r, 100, sidebarFirstRowCenterY, time.Second+2*time.Second)
	click(r, 100, sidebarFirstRowCenterY, time.Second+2*time.Second+100*time.Millisecond)
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 1 || (*numbers)[0] != 3 {
		t.Errorf("double click on first visible row while scrolled: numbers = %v, want [3]", *numbers)
	}
}

func TestSidebarDoubleClickFilteredRowUsesOriginalNumber(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, _, _, numbers := newTestSidebar()
	s.SetName(sidebarPatch, 0, 5, "MY BASS")
	s.SetName(sidebarPatch, 0, 6, "Bass Two")
	s.SetName(sidebarPatch, 0, 7, "OTHER")
	s.search.Set("bass") // filtered rows are original entries 5 and 6

	sidebarFrame(r, s, &th, 300, 400)
	click(r, 100, sidebarFirstRowCenterY+16, time.Second)
	click(r, 100, sidebarFirstRowCenterY+16, time.Second+100*time.Millisecond)
	sidebarFrame(r, s, &th, 300, 400)
	if len(*numbers) != 1 || (*numbers)[0] != 6 {
		t.Errorf("double-click on second filtered row selected %v, want original entry 6", *numbers)
	}
}

func TestSidebarEnterOpensSingleSearchResult(t *testing.T) {
	for _, tc := range []struct {
		name      string
		kind      sidebarKind
		number    int
		entryName string
		query     string
	}{
		{name: "patch", kind: sidebarPatch, number: 5, entryName: "MY BASS", query: "005 my"},
		{name: "performance", kind: sidebarPerformance, number: 3, entryName: "LIVE SET", query: "003 live"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := new(input.Router)
			th := widget.DefaultTheme()
			s, kinds, groups, numbers := newTestSidebar()
			s.setKind(tc.kind)
			s.SetName(tc.kind, 0, tc.number, tc.entryName)
			s.search.Set(tc.query)

			sidebarFrame(r, s, &th, 300, 400)
			click(r, 100, sidebarSearchCenterY, time.Second) // focus search field
			sidebarFrame(r, s, &th, 300, 400)
			r.Queue(key.Event{Name: key.NameEnter, State: key.Press})
			sidebarFrame(r, s, &th, 300, 400)

			if len(*numbers) != 1 || len(*kinds) != 1 || len(*groups) != 1 {
				t.Fatalf("OnSelect calls = kinds %v groups %v numbers %v, want one call", *kinds, *groups, *numbers)
			}
			if (*kinds)[0] != tc.kind || (*groups)[0] != 0 || (*numbers)[0] != tc.number {
				t.Errorf("OnSelect = kind %v group %v number %v, want %v/0/%d", (*kinds)[0], (*groups)[0], (*numbers)[0], tc.kind, tc.number)
			}
		})
	}
}

func TestSidebarSubmitIgnoresZeroAndMultipleResults(t *testing.T) {
	s, _, _, numbers := newTestSidebar()
	s.SetName(sidebarPatch, 0, 5, "MY BASS")
	s.SetName(sidebarPatch, 0, 6, "Bass Two")
	for _, query := range []string{"", "bass", "not present"} {
		s.search.Set(query)
		s.search.OnSubmit()
	}
	if len(*numbers) != 0 {
		t.Errorf("Enter with empty, multiple, or zero results selected %v, want none", *numbers)
	}
}

func TestSidebarHideToggle(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, _, _, _ := newTestSidebar()
	if !s.visible {
		t.Fatal("sidebar initially hidden, want visible")
	}
	frame := func() {
		ops := new(op.Ops)
		gtx := layout.Context{
			Source:      r.Source(),
			Ops:         ops,
			Constraints: layout.Exact(image.Pt(300, 400)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		s.layoutToggle(gtx, &th)
		r.Frame(ops)
	}
	frame() // register the toggle tag
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(7, 200), PointerID: 1, Time: time.Second})
	frame()
	if s.visible {
		t.Error("after toggle click: visible = true, want false")
	}
	r.Queue(pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: f32.Pt(7, 200), PointerID: 1, Time: 2 * time.Second})
	frame()
	if !s.visible {
		t.Error("after second toggle click: visible = false, want true")
	}
}

func TestAppRequestSelectDirtyWarning(t *testing.T) {
	a := NewApp(nil)
	ed := a.screen.(*patchEditor)

	// clean editor: a patch selection goes straight through (no device ->
	// status message, no pending dialog)
	a.requestSelect(sidebarPatch, 2, 5)
	if a.pending != nil {
		t.Fatalf("pending = %v on a clean editor, want nil", a.pending)
	}
	a.mu.Lock()
	st := a.status
	a.mu.Unlock()
	if st != "no device connected" {
		t.Errorf("status = %q, want %q", st, "no device connected")
	}

	// user edit marks the editor dirty
	ed.knobs["patch/temp/common/level"].OnChange(77)
	if !ed.dirty() {
		t.Fatal("editor not dirty after a knob change")
	}
	// selecting another patch now defers the selection into the dialog
	a.requestSelect(sidebarPatch, 3, 9)
	if a.pending == nil || a.pending.kind != sidebarPatch || a.pending.group != 3 || a.pending.number != 9 {
		t.Fatalf("pending = %+v, want patch group 3 number 9", a.pending)
	}
	// cancel dismisses without selecting
	a.cancelPending()
	if a.pending != nil {
		t.Fatalf("pending after cancel = %+v, want nil", a.pending)
	}
	// still dirty: select again, then discard -> selection runs (no device)
	a.requestSelect(sidebarPatch, 3, 9)
	if a.pending == nil {
		t.Fatal("pending = nil, want the warning dialog again")
	}
	a.discardChanges()
	if a.pending != nil {
		t.Fatalf("pending after discard = %+v, want nil", a.pending)
	}
	a.mu.Lock()
	st = a.status
	a.mu.Unlock()
	if st != "no device connected" {
		t.Errorf("status after discard = %q, want %q (doSelect ran)", st, "no device connected")
	}

	// a performance selection does not warn even when the patch is dirty
	a.requestSelect(sidebarPerformance, 0, 3)
	if a.pending != nil {
		t.Fatalf("pending = %+v for a performance selection, want nil (no patch load involved)", a.pending)
	}
}

func TestAppApplyLoadInitializesEditor(t *testing.T) {
	a := NewApp(nil)
	ed := a.screen.(*patchEditor)

	// dirty the editor, then load a patch: the editor must be initialized
	// with the patch parameters and the dirty flag must be cleared
	ed.knobs["patch/temp/common/level"].OnChange(10)
	patch := jv1080.NewPatch(jv1080.TemporaryPatchArea())
	patch.SetPatchLevel(99)
	patch.SetName("LOADED")
	a.applyLoad(loadResult{kind: sidebarPatch, group: 1, number: 7, patch: patch})

	if got := ed.knobs["patch/temp/common/level"].Value(); got != 99 {
		t.Errorf("level knob after load = %d, want 99", got)
	}
	if got := ed.name.Text(); got != "LOADED" {
		t.Errorf("name after load = %q, want %q", got, "LOADED")
	}
	if ed.dirty() {
		t.Error("editor still dirty after loadPatch, want clean")
	}
	if a.sidebar.selected != 7 || a.sidebar.group != 1 || a.sidebar.kind != sidebarPatch {
		t.Errorf("sidebar selection = kind %v group %d number %d, want PATCH/1/7", a.sidebar.kind, a.sidebar.group, a.sidebar.selected)
	}

	// a failed load keeps the editor untouched and reports the error
	// (send feeds the value back into the widgets, so the knob shows the
	// user's edit 11; the failed load must not reset it to the loaded 99)
	ed.knobs["patch/temp/common/level"].OnChange(11)
	a.applyLoad(loadResult{kind: sidebarPatch, group: 1, number: 8, err: errTest})
	if got := ed.knobs["patch/temp/common/level"].Value(); got != 11 {
		t.Errorf("level knob after failed load = %d, want 11 (untouched)", got)
	}
	if !ed.dirty() {
		t.Error("editor not dirty after edit + failed load, want dirty")
	}
	a.mu.Lock()
	st := a.status
	a.mu.Unlock()
	if st != "select failed: test error" {
		t.Errorf("status after failed load = %q, want %q", st, "select failed: test error")
	}

	// a performance select marks the sidebar selection
	a.applyLoad(loadResult{kind: sidebarPerformance, group: 0, number: 3})
	if a.sidebar.kind != sidebarPerformance || a.sidebar.selected != 3 {
		t.Errorf("sidebar after perf select = kind %v number %d, want PERFORMANCE/3", a.sidebar.kind, a.sidebar.selected)
	}
}

func TestSidebarExpansionTabsHiddenWithoutConfig(t *testing.T) {
	s := newSidebar(nil)
	// no boards configured: only USER..CD-B visible (7 groups)
	vis := s.visibleGroups()
	if len(vis) != 7 {
		t.Fatalf("visible groups = %v, want 7 (USER..CD-B)", vis)
	}
	labels := append([]string{}, s.groups[0].Labels...)
	labels = append(labels, s.groups[1].Labels...)
	for _, l := range labels {
		if strings.HasPrefix(l, "XP-") {
			t.Errorf("unexpected XP tab %q without a configured board", l)
		}
	}
	// a hidden XP group cannot be selected
	s.setGroup(7)
	if s.group != 0 {
		t.Errorf("setGroup(7) with no board: group = %d, want 0 (unchanged)", s.group)
	}
}

func TestSidebarSetExpansionBoardsShowsTabs(t *testing.T) {
	s := newSidebar(nil)
	s.SetExpansionBoards(map[jv1080.Bank]string{jv1080.BankExpB: "SR-JV80-12"})
	vis := s.visibleGroups()
	if len(vis) != 8 { // 7 fixed groups + XP-B
		t.Fatalf("visible = %v, want 8 groups incl. XP-B", vis)
	}
	found := false
	for _, g := range vis {
		if g == 8 {
			found = true
		}
	}
	if !found {
		t.Error("XP-B (group 8) not visible after SetExpansionBoards")
	}
	s.setGroup(8)
	if s.group != 8 {
		t.Errorf("setGroup(8): group = %d, want 8", s.group)
	}
	if got := s.groupHeader(); got != "SR-JV80-12 · Hip Hop Collection" {
		t.Errorf("groupHeader = %q, want %q", got, "SR-JV80-12 · Hip Hop Collection")
	}
}

func TestSidebarGroupHeader(t *testing.T) {
	s, _, _, _ := newTestSidebar() // all four XP slots configured
	s.setGroup(7)                  // XP-A = SR-JV80-12
	if got := s.groupHeader(); got != "SR-JV80-12 · Hip Hop Collection" {
		t.Errorf("XP-A header = %q, want %q", got, "SR-JV80-12 · Hip Hop Collection")
	}
	// unknown board model: shown as-is
	s.SetExpansionBoards(map[jv1080.Bank]string{jv1080.BankExpA: "SR-JV80-42"})
	s.setGroup(7)
	if got := s.groupHeader(); got != "SR-JV80-42" {
		t.Errorf("unknown model header = %q, want %q", got, "SR-JV80-42")
	}
	// non-expansion groups have no header
	s.setGroup(0) // USER
	if got := s.groupHeader(); got != "" {
		t.Errorf("USER header = %q, want empty", got)
	}
	// the header is patch-list only, not shown in the performance tab
	s.setKind(sidebarPerformance)
	s.setGroup(7)
	if got := s.groupHeader(); got != "" {
		t.Errorf("performance XP-A header = %q, want empty", got)
	}
}

func TestSidebarSetGroupAvailableHidesCardTab(t *testing.T) {
	s, _, _, _ := newTestSidebar()
	if n := len(s.visibleGroups()); n != 11 {
		t.Fatalf("visible = %d, want 11", n)
	}
	var shown []int
	s.OnShow = func(kind sidebarKind, group int) { shown = append(shown, group) }
	// hiding CD-A (group 5) removes its subtab
	s.SetGroupAvailable(5, false)
	vis := s.visibleGroups()
	if len(vis) != 10 {
		t.Fatalf("visible after hiding CD-A = %v, want 10 groups", vis)
	}
	for _, g := range vis {
		if g == 5 {
			t.Error("CD-A still visible after SetGroupAvailable(5, false)")
		}
	}
	// selecting the hidden group is ignored
	s.setGroup(5)
	if s.group != 0 {
		t.Errorf("setGroup(5) while hidden: group = %d, want 0", s.group)
	}
	// hiding the current group switches to the first visible one + OnShow
	s.setGroup(6) // CD-B, still visible
	shown = nil   // setGroup(6) itself reported OnShow(6)
	s.SetGroupAvailable(6, false)
	if s.group != 0 {
		t.Errorf("after hiding current CD-B: group = %d, want 0", s.group)
	}
	if len(shown) != 1 || shown[0] != 0 {
		t.Errorf("OnShow = %v, want [0]", shown)
	}
	// non-card groups are not affected by SetGroupAvailable
	s.SetGroupAvailable(0, false)
	for _, g := range s.visibleGroups() {
		if g == 0 {
			return // USER still visible: OK
		}
	}
	t.Error("USER hidden by SetGroupAvailable(0, false), want unaffected")
	// showing the cards again restores all 11 tabs
	s.SetGroupAvailable(5, true)
	s.SetGroupAvailable(6, true)
	if n := len(s.visibleGroups()); n != 11 {
		t.Errorf("visible after re-show = %d, want 11", n)
	}
}

func TestAppSetExpansionBoards(t *testing.T) {
	a := NewApp(nil)
	// without config: XP tabs hidden
	if n := len(a.sidebar.visibleGroups()); n != 7 {
		t.Fatalf("visible = %d, want 7 without config", n)
	}
	a.SetExpansionBoards(jv1080.ExpansionConfig{
		jv1080.BankExpA: "SR-JV80-12",
		jv1080.BankExpC: "SR-JV80-05",
	})
	vis := a.sidebar.visibleGroups()
	if len(vis) != 9 {
		t.Fatalf("visible = %v, want 9 groups (7 + XP-A + XP-C)", vis)
	}
	a.sidebar.setGroup(7)
	if got := a.sidebar.groupHeader(); got != "SR-JV80-12 · Hip Hop Collection" {
		t.Errorf("XP-A header = %q, want %q", got, "SR-JV80-12 · Hip Hop Collection")
	}
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string { return "test error" }

func TestAppSelectAbortsNameLoad(t *testing.T) {
	a := NewApp(nil)
	a.loadNames(sidebarPatch, 0) // no device: just bumps the generation
	gen := a.nameGen
	// a clean editor goes straight to doSelect, which must abort any
	// in-flight name load so its RQ1 stream cannot stall the selection
	a.requestSelect(sidebarPatch, 2, 5)
	if a.nameGen != gen+1 {
		t.Errorf("nameGen after select = %d, want %d (name load aborted)", a.nameGen, gen+1)
	}
}

func TestAppLoadNamesWithoutDevice(t *testing.T) {
	a := NewApp(nil)
	// no device: must be a no-op and must not block or panic
	a.loadNames(sidebarPatch, 0)
	a.loadNames(sidebarPerformance, 4)
	if a.nameGen != 2 {
		t.Errorf("nameGen = %d, want 2 (both calls ran)", a.nameGen)
	}
}

func TestSidebarLayoutSmoke(t *testing.T) {
	r := new(input.Router)
	th := widget.DefaultTheme()
	s, _, _, _ := newTestSidebar()
	for _, kind := range []sidebarKind{sidebarPatch, sidebarPerformance} {
		s.setKind(kind)
		for g := range sidebarGroups {
			s.setGroup(g)
			sidebarFrame(r, s, &th, 300, 500)
		}
	}
	// setSelected switches tabs without OnShow
	var shows int
	s.OnShow = func(kind sidebarKind, group int) { shows++ }
	s.setSelected(sidebarPerformance, 10, 32)
	if s.kind != sidebarPerformance || s.group != 10 || s.selected != 32 {
		t.Errorf("setSelected: kind=%v group=%d selected=%d", s.kind, s.group, s.selected)
	}
	if shows != 0 {
		t.Errorf("OnShow called %d times by setSelected, want 0", shows)
	}
	if s.tabs.Selected != 1 || s.groups[1].Selected != 4 {
		t.Errorf("tabs after setSelected: tab=%d row1=%d, want 1/4", s.tabs.Selected, s.groups[1].Selected)
	}
}
