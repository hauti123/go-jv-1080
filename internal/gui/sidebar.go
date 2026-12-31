package gui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/jv1080"
)

// sidebarKind selects the content of the sidebar: the patch list or the
// performance list.
type sidebarKind int

const (
	sidebarPatch sidebarKind = iota
	sidebarPerformance
)

// String returns the tab label of the sidebar kind.
func (k sidebarKind) String() string {
	if k == sidebarPerformance {
		return "PERFORMANCE"
	}
	return "PATCH"
}

// sidebarGroup is one group subtab of the sidebar: a device bank with a
// short display label (USER, PR-A, ..., XP-D). A group's subtab is shown
// when the group is "available": USER/preset/GM are always available,
// card groups until their reads fail (no card inserted), expansion slots
// only when a board is configured for them (SetExpansionBoards).
type sidebarGroup struct {
	bank  jv1080.Bank
	label string
}

// sidebarGroups lists the patch/performance groups in display order,
// matching jv1080.Banks.
var sidebarGroups = []sidebarGroup{
	{jv1080.BankUser, "USER"},
	{jv1080.BankPresetA, "PR-A"},
	{jv1080.BankPresetB, "PR-B"},
	{jv1080.BankPresetC, "PR-C"},
	{jv1080.BankGM, "GM"},
	{jv1080.BankCardA, "CD-A"},
	{jv1080.BankCardB, "CD-B"},
	{jv1080.BankExpA, "XP-A"},
	{jv1080.BankExpB, "XP-B"},
	{jv1080.BankExpC, "XP-C"},
	{jv1080.BankExpD, "XP-D"},
}

// Layout constants of the sidebar.
const (
	sidebarWidthDp = 260 // width of the open sidebar
	sidebarRowDp   = 16  // height of one entry row in the list
	groupsPerRow   = 6   // group subtabs per tab row (11 groups in two rows)
	toggleWidthDp  = 14  // width of the hide/show strip at the window edge
)

// sidebarKey identifies a cached entry name: list kind, group index and
// 1-based number.
type sidebarKey struct {
	kind   sidebarKind
	group  int
	number int
}

// sidebarTag is the event tag of the sidebar hide/show strip.
type sidebarTag struct{}

// rowTag is the event tag of one list row (the entry number is implicit in
// the slice index).
type rowTag struct{}

// doubleClickWindow is the maximum time between two presses on the same row
// that still counts as a double click. It matches the usual OS double-click
// rate (~500 ms); Gio's gesture.Click uses a hardcoded 200 ms, which is too
// tight for many users.
const doubleClickWindow = 500 * time.Millisecond

// sidebar is the hidable patch/performance browser at the left of the
// window: a PATCH/PERFORMANCE tab bar, two subtab rows with one subtab per
// available patch group (USER, PR-A, ... XP-D) and a scrollable list of
// all patches (128, or the configured expansion board's patch count on
// expansion slots) or performances (32) of the selected group.
// Double-clicking an entry reports it through OnSelect.
type sidebar struct {
	visible bool

	tabs   *widget.Tabs    // PATCH / PERFORMANCE
	groups [2]*widget.Tabs // group subtabs, two rows of groupsPerRow

	list    widget.ScrollList
	listTag rowTag // event tag of the whole entry list (pass-through)
	search  *widget.SearchField

	// double-click detection: gesture.Click only counts presses within a
	// hardcoded 200 ms, which is tighter than the OS double-click rate, so
	// a normal double click often did not register. We track presses
	// ourselves with a wider window instead.
	lastClickRow  int
	lastClickTime time.Duration

	kind     sidebarKind
	group    int // index into sidebarGroups
	selected int // number of the selected entry of the current list, 0 = none

	names  map[sidebarKey]string  // device-read entry names
	hidden map[int]bool           // groups whose subtab is hidden (reads failed)
	boards map[jv1080.Bank]string // expansion slot -> installed board model

	toggle sidebarTag // event tag of the hide/show strip

	// OnSelect is called with kind, group and 1-based number when an
	// entry is double-clicked.
	OnSelect func(kind sidebarKind, group, number int)
	// OnShow is called with kind and group whenever the visible list
	// changes (tab, group or show click), e.g. to load the entry names.
	OnShow func(kind sidebarKind, group int)
}

// newSidebar returns a visible sidebar in the patch tab, group USER, with
// no entry selected. Without a board configuration (SetExpansionBoards)
// the expansion subtabs (XP-A..XP-D) are hidden.
func newSidebar(onSelect func(kind sidebarKind, group, number int)) *sidebar {
	s := &sidebar{
		visible: true,
		kind:    sidebarPatch,
		group:   0,
		names:   make(map[sidebarKey]string),
		hidden:  make(map[int]bool),
		boards:  make(map[jv1080.Bank]string),

		list:     widget.NewScrollList(layout.Vertical),
		OnSelect: onSelect,
	}
	s.search = widget.NewSearchField("SEARCH")
	s.search.OnChange = func(string) { s.resetList() }
	s.search.OnSubmit = s.activateSingleSearchResult
	s.tabs = widget.NewTabs([]string{sidebarPatch.String(), sidebarPerformance.String()})
	s.tabs.OnSelect = func(i int) {
		s.setKind(sidebarKind(i))
	}
	s.rebuildGroupTabs()
	return s
}

// resetList restores the unscrolled list state and cancels any pending
// double-click pair. It is called when the filter text changes.
func (s *sidebar) resetList() {
	s.list = widget.NewScrollList(layout.Vertical)
	s.lastClickRow = 0
	s.lastClickTime = 0
}

// resetListAndClearSearch also clears the query when the visible list changes.
func (s *sidebar) resetListAndClearSearch() {
	if s.search != nil {
		s.search.Set("")
	}
	s.resetList()
}

// visibleGroups returns the indices into sidebarGroups of the groups whose
// subtab is currently shown: all groups except those hidden because their
// reads failed (e.g. no data card inserted) and expansion slots without a
// configured board.
func (s *sidebar) visibleGroups() []int {
	out := make([]int, 0, len(sidebarGroups))
	for i, g := range sidebarGroups {
		if s.hidden[i] {
			continue
		}
		if jv1080.IsExpansionBank(g.bank) {
			if _, ok := s.boards[g.bank]; !ok {
				continue
			}
		}
		out = append(out, i)
	}
	return out
}

// rebuildGroupTabs recreates the two group subtab rows from the visible
// groups. If the current group is no longer visible, it switches to the
// first visible group and reports the change through OnShow.
func (s *sidebar) rebuildGroupTabs() {
	vis := s.visibleGroups()
	for r := range s.groups {
		from := r * groupsPerRow
		if from >= len(vis) {
			s.groups[r] = widget.NewTabs(nil)
			continue
		}
		to := from + groupsPerRow
		if to > len(vis) {
			to = len(vis)
		}
		rowVis := vis[from:to]
		labels := make([]string, 0, len(rowVis))
		for _, g := range rowVis {
			labels = append(labels, sidebarGroups[g].label)
		}
		tabs := widget.NewTabs(labels)
		tabs.OnSelect = func(i int) {
			s.setGroup(rowVis[i])
		}
		s.groups[r] = tabs
	}
	// if the current group is hidden now, switch to the first visible one
	current := false
	for _, g := range vis {
		if g == s.group {
			current = true
			break
		}
	}
	if !current && len(vis) > 0 {
		s.group = vis[0]
		s.selected = 0
		s.resetListAndClearSearch()
		if s.OnShow != nil {
			s.OnShow(s.kind, s.group)
		}
	}
	s.syncGroupTabs()
}

// SetExpansionBoards sets the installed expansion boards (slot bank ->
// board model, e.g. BankExpA -> "SR-JV80-12") from the YAML config and
// shows the subtab of every configured slot, hiding unconfigured ones.
func (s *sidebar) SetExpansionBoards(boards map[jv1080.Bank]string) {
	s.boards = make(map[jv1080.Bank]string, len(boards))
	for bank, model := range boards {
		s.boards[bank] = model
	}
	s.rebuildGroupTabs()
}

// SetGroupAvailable hides or shows the subtab of a card group whose reads
// failed or succeeded (e.g. a data card slot without an inserted card).
// Only card groups are affected: USER/preset/GM are always visible and
// expansion slots are controlled by SetExpansionBoards.
func (s *sidebar) SetGroupAvailable(group int, available bool) {
	if group < 0 || group >= len(sidebarGroups) {
		return
	}
	b := sidebarGroups[group].bank
	if b != jv1080.BankCardA && b != jv1080.BankCardB {
		return
	}
	if s.hidden[group] == !available {
		return // no change
	}
	s.hidden[group] = !available
	s.rebuildGroupTabs()
}

// groupHeader returns the header line shown above the entry list of an
// expansion slot: the configured board model and its collection name
// (e.g. "SR-JV80-12 · Hip Hop Collection"). Empty for all other groups.
func (s *sidebar) groupHeader() string {
	if s.kind != sidebarPatch || s.group < 0 || s.group >= len(sidebarGroups) {
		return ""
	}
	b := sidebarGroups[s.group].bank
	if !jv1080.IsExpansionBank(b) {
		return ""
	}
	model, ok := s.boards[b]
	if !ok {
		return ""
	}
	if name, ok := jv1080.BoardName(model); ok {
		return model + " · " + name
	}
	return model
}

// entryCount returns the number of entries of the current list: 128
// patches, 32 performances, or — on expansion slots — the patch count of
// the configured board (ExpansionPatchCount when no board is configured or
// its patch list has not been transcribed).
func (s *sidebar) entryCount() int {
	if s.kind == sidebarPerformance {
		return jv1080.PerformanceCount
	}
	bank := sidebarGroups[s.group].bank
	if jv1080.IsExpansionBank(bank) {
		if model, ok := s.boards[bank]; ok {
			return jv1080.BoardPatchCount(model)
		}
		return jv1080.ExpansionPatchCount
	}
	return jv1080.PatchCount
}

// setKind switches the PATCH/PERFORMANCE tab.
func (s *sidebar) setKind(k sidebarKind) {
	if k == s.kind {
		return
	}
	s.kind = k
	s.tabs.Select(int(k))
	s.selected = 0
	s.resetListAndClearSearch()
	if s.OnShow != nil {
		s.OnShow(s.kind, s.group)
	}
}

// setGroup switches the group subtab. Hidden groups (failed reads or no
// configured board) cannot be selected.
func (s *sidebar) setGroup(g int) {
	if g < 0 || g >= len(sidebarGroups) || g == s.group {
		return
	}
	visible := false
	for _, v := range s.visibleGroups() {
		if v == g {
			visible = true
			break
		}
	}
	if !visible {
		return
	}
	s.group = g
	s.selected = 0
	s.resetListAndClearSearch()
	s.syncGroupTabs()
	if s.OnShow != nil {
		s.OnShow(s.kind, s.group)
	}
}

// syncGroupTabs highlights the subtab of the current group in its row and
// clears the selection of the other row. The position is looked up among
// the visible groups, which may be fewer than all sidebarGroups.
func (s *sidebar) syncGroupTabs() {
	for r := range s.groups {
		s.groups[r].Selected = -1
	}
	for pos, g := range s.visibleGroups() {
		if g == s.group {
			s.groups[pos/groupsPerRow].Select(pos % groupsPerRow)
			return
		}
	}
}

// setSelected marks an entry as selected (after it was loaded) and switches
// the tabs to its list, without triggering OnShow.
func (s *sidebar) setSelected(kind sidebarKind, group, number int) {
	if s.kind != kind || s.group != group {
		s.resetListAndClearSearch()
	}
	s.kind = kind
	s.tabs.Select(int(kind))
	s.group = group
	s.syncGroupTabs()
	s.selected = number
}

// activate simulates a double-click on an entry: it selects it and reports
// it through OnSelect. It is used by tests and by the app layer.
func (s *sidebar) activate(kind sidebarKind, group, number int) {
	if kind != s.kind {
		s.setKind(kind)
	}
	if group != s.group {
		s.setGroup(group)
	}
	s.selected = number
	if s.OnSelect != nil {
		s.OnSelect(kind, group, number)
	}
}

// nameFor returns the display name of an entry: the static patch name of
// the configured expansion board for expansion patch banks, the factory
// name for preset patch banks, the cached device-read name otherwise (empty
// when unknown).
func (s *sidebar) nameFor(kind sidebarKind, group, number int) string {
	if kind == sidebarPatch {
		bank := sidebarGroups[group].bank
		if jv1080.IsExpansionBank(bank) {
			if model, ok := s.boards[bank]; ok {
				if patches := jv1080.BoardPatches(model); number >= 1 && number <= len(patches) {
					return patches[number-1]
				}
			}
			return ""
		}
		if name, ok := jv1080.PresetPatchName(bank, number); ok {
			return name
		}
	}
	return s.names[sidebarKey{kind, group, number}]
}

// SetName caches a device-read entry name.
func (s *sidebar) SetName(kind sidebarKind, group, number int, name string) {
	s.names[sidebarKey{kind, group, number}] = name
}

// rowLabel renders one list row: the 1-based number plus the name.
func (s *sidebar) rowLabel(kind sidebarKind, group, number int) string {
	label := fmt.Sprintf("%03d", number)
	if name := s.nameFor(kind, group, number); name != "" {
		label += " " + name
	}
	return label
}

// filteredEntries returns the original 1-based entry numbers visible under
// the current search query. Matching is a case-insensitive substring test on
// the complete row label, so both the number and the name are searchable.
func (s *sidebar) filteredEntries() []int {
	count := s.entryCount()
	query := ""
	if s.search != nil {
		query = strings.ToLower(s.search.Text())
	}
	entries := make([]int, 0, count)
	for number := 1; number <= count; number++ {
		label := strings.ToLower(s.rowLabel(s.kind, s.group, number))
		if query == "" || strings.Contains(label, query) {
			entries = append(entries, number)
		}
	}
	return entries
}

// activateSingleSearchResult opens the only visible entry when Enter is
// pressed in the search field. Zero or multiple matches do nothing.
func (s *sidebar) activateSingleSearchResult() {
	if s.search == nil || s.search.Text() == "" {
		return
	}
	entries := s.filteredEntries()
	if len(entries) == 1 {
		s.activate(s.kind, s.group, entries[0])
	}
}

// Layout lays out the tab bar, the two group subtab rows, the search field
// and the scrollable entry list.
func (s *sidebar) Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	w := gtx.Dp(sidebarWidthDp)
	if max := gtx.Constraints.Max.X; w > max && max > 0 {
		w = max
	}
	gtx.Constraints.Max.X = w
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.tabs.Layout(gtx, th)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.groups[0].Layout(gtx, th)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.groups[1].Layout(gtx, th)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return s.layoutGroupHeader(gtx, th, w)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.search.Layout(gtx, th)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.layoutList(gtx, th, w)
			})
		}),
	)
}

// layoutGroupHeader draws the header line above the entry list: for an
// expansion slot with a configured board it shows the board model and its
// collection name (see groupHeader); for all other groups it is empty.
func (s *sidebar) layoutGroupHeader(gtx layout.Context, th *widget.Theme, w int) layout.Dimensions {
	text := s.groupHeader()
	if text == "" {
		return layout.Dimensions{}
	}
	h := gtx.Dp(unit.Dp(18))
	widget.FillRect(gtx, 0, 0, float32(w), float32(h), th.PanelTop)
	widget.FillRect(gtx, 0, float32(h)-1, float32(w), 1, th.PanelEdge)
	cell := widget.FitCell(gtx, text, w-12)
	sz := widget.PixelTextSize(text, cell)
	widget.Offset(gtx, 6, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, text, cell) })
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// layoutList lays out the filtered entries of the current group in a
// scrollable list and handles double-clicks on rows. The whole list has one
// pass-through event tag (per-row tags inside a layout.List do not get
// distinct hit areas in Gio, so every press would land on the first row);
// the clicked row is computed from the press position and the list's scroll
// offset, then mapped back to its original entry number. Two primary presses
// on the same entry within doubleClickWindow report it through OnSelect.
func (s *sidebar) layoutList(gtx layout.Context, th *widget.Theme, w int) layout.Dimensions {
	entries := s.filteredEntries()
	barW := gtx.Dp(widget.ScrollbarWidthDp)
	listW := max(0, w-barW)
	dims := s.list.Layout(gtx, th, len(entries), func(gtx layout.Context, i int) layout.Dimensions {
		rowW := gtx.Constraints.Max.X
		if rowW <= 0 || rowW > listW {
			rowW = listW
		}
		return s.layoutRow(gtx, th, rowW, entries[i])
	})
	rh := gtx.Dp(sidebarRowDp)
	// pass-through tag over the list viewport, excluding the scrollbar so
	// its handle remains draggable and cannot select a row. It is added
	// after the list so it is on top but does not block the list's scroll gesture.
	listSize := dims.Size
	listSize.X = max(0, listSize.X-barW)
	cs := clip.Rect{Max: listSize}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.listTag)
	pass.Pop()
	cs.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.listTag, Kinds: pointer.Press})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok || e.Kind != pointer.Press || e.Buttons != pointer.ButtonPrimary {
			continue
		}
		row := s.list.Position.First + (int(e.Position.Y)+s.list.Position.Offset)/rh
		if row < 0 || row >= len(entries) {
			continue
		}
		number := entries[row]
		if s.lastClickRow == number && e.Time-s.lastClickTime < doubleClickWindow {
			s.lastClickRow = 0 // consumed: a third press starts a new pair
			s.activate(s.kind, s.group, number)
		} else {
			s.lastClickRow = number
			s.lastClickTime = e.Time
		}
	}
	return dims
}

// layoutRow lays out one entry row: number, name and the selection
// highlight.
func (s *sidebar) layoutRow(gtx layout.Context, th *widget.Theme, w, number int) layout.Dimensions {
	rh := gtx.Dp(sidebarRowDp)
	// row background: the selected entry is highlighted
	if number == s.selected {
		sel := th.Lit
		sel.A = 40
		widget.FillRect(gtx, 0, 0, float32(w), float32(rh), sel)
	} else {
		widget.FillRect(gtx, 0, 0, float32(w), float32(rh), th.PanelBot)
	}
	widget.FillRect(gtx, 0, float32(rh)-1, float32(w), 1, th.PanelEdge)
	label := s.rowLabel(s.kind, s.group, number)
	cell := widget.FitCell(gtx, label, w-12)
	sz := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, 6, (rh-sz.Y)/2, func() { widget.DrawPixelText(gtx, label, cell) })
	return layout.Dimensions{Size: image.Pt(w, rh)}
}

// layoutToggle lays out the narrow hide/show strip at the window's left
// edge; clicking it toggles the sidebar's visibility.
func (s *sidebar) layoutToggle(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	w := gtx.Dp(toggleWidthDp)
	h := gtx.Constraints.Max.Y
	if h <= 0 {
		h = gtx.Dp(unit.Dp(600))
	}
	cs := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.toggle)
	cs.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.toggle, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			s.visible = !s.visible
			if s.visible && s.OnShow != nil {
				s.OnShow(s.kind, s.group)
			}
		}
	}
	widget.FillRect(gtx, 0, 0, float32(w), float32(h), th.PanelBot)
	widget.FillRect(gtx, float32(w)-1, 0, 1, float32(h), th.PanelEdge)
	arrow := ">"
	if s.visible {
		arrow = "<"
	}
	cell := gtx.Dp(widget.FontCellDp)
	sz := widget.PixelTextSize(arrow, cell)
	widget.Offset(gtx, (w-sz.X)/2, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, arrow, cell) })
	return layout.Dimensions{Size: image.Pt(w, h)}
}
