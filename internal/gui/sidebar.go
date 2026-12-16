package gui

import (
	"fmt"
	"image"

	"gioui.org/gesture"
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
// short display label (USER, PR-A, ..., XP-D).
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

// sidebar is the hidable patch/performance browser at the left of the
// window: a PATCH/PERFORMANCE tab bar, two subtab rows with one subtab per
// patch group (USER, PR-A, ... XP-D) and a scrollable list of all patches
// (128) or performances (32) of the selected group. Double-clicking an
// entry reports it through OnSelect.
type sidebar struct {
	visible bool

	tabs   *widget.Tabs   // PATCH / PERFORMANCE
	groups [2]*widget.Tabs // group subtabs, two rows of groupsPerRow

	list layout.List
	rows []gesture.Click // one click gesture per row of the largest list

	kind     sidebarKind
	group    int // index into sidebarGroups
	selected int // number of the selected entry of the current list, 0 = none

	names map[sidebarKey]string // device-read entry names

	toggle sidebarTag // event tag of the hide/show strip

	// OnSelect is called with kind, group and 1-based number when an
	// entry is double-clicked.
	OnSelect func(kind sidebarKind, group, number int)
	// OnShow is called with kind and group whenever the visible list
	// changes (tab, group or show click), e.g. to load the entry names.
	OnShow func(kind sidebarKind, group int)
}

// newSidebar returns a visible sidebar in the patch tab, group USER, with
// no entry selected.
func newSidebar(onSelect func(kind sidebarKind, group, number int)) *sidebar {
	s := &sidebar{
		visible: true,
		kind:    sidebarPatch,
		group:   0,
		names:   make(map[sidebarKey]string),
		rows:    make([]gesture.Click, jv1080.PatchCount),
		list:    layout.List{Axis: layout.Vertical},
		OnSelect: onSelect,
	}
	s.tabs = widget.NewTabs([]string{sidebarPatch.String(), sidebarPerformance.String()})
	s.tabs.OnSelect = func(i int) {
		s.setKind(sidebarKind(i))
	}
	s.groups[0] = widget.NewTabs(groupLabels(0, groupsPerRow))
	s.groups[1] = widget.NewTabs(groupLabels(groupsPerRow, len(sidebarGroups)))
	for r := range s.groups {
		r := r
		s.groups[r].OnSelect = func(i int) {
			s.setGroup(r*groupsPerRow + i)
		}
	}
	return s
}

// groupLabels returns the subtab labels of the groups from..to (clamped).
func groupLabels(from, to int) []string {
	if to > len(sidebarGroups) {
		to = len(sidebarGroups)
	}
	out := make([]string, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, sidebarGroups[i].label)
	}
	return out
}

// entryCount returns the number of entries of the current list: 128
// patches or 32 performances.
func (s *sidebar) entryCount() int {
	if s.kind == sidebarPerformance {
		return jv1080.PerformanceCount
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
	s.list = layout.List{Axis: layout.Vertical} // reset the scroll position
	if s.OnShow != nil {
		s.OnShow(s.kind, s.group)
	}
}

// setGroup switches the group subtab.
func (s *sidebar) setGroup(g int) {
	if g < 0 || g >= len(sidebarGroups) || g == s.group {
		return
	}
	s.group = g
	s.selected = 0
	s.list = layout.List{Axis: layout.Vertical}
	s.syncGroupTabs()
	if s.OnShow != nil {
		s.OnShow(s.kind, s.group)
	}
}

// syncGroupTabs highlights the subtab of the current group in its row and
// clears the selection of the other row.
func (s *sidebar) syncGroupTabs() {
	for r := range s.groups {
		s.groups[r].Selected = -1
	}
	r, i := s.group/groupsPerRow, s.group%groupsPerRow
	s.groups[r].Select(i)
}

// setSelected marks an entry as selected (after it was loaded) and switches
// the tabs to its list, without triggering OnShow.
func (s *sidebar) setSelected(kind sidebarKind, group, number int) {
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

// nameFor returns the display name of an entry: the factory name for
// preset patch banks, the cached device-read name otherwise (empty when
// unknown).
func (s *sidebar) nameFor(kind sidebarKind, group, number int) string {
	if kind == sidebarPatch {
		if name, ok := jv1080.PresetPatchName(sidebarGroups[group].bank, number); ok {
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

// Layout lays out the tab bar, the two group subtab rows and the scrollable
// entry list.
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
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.layoutList(gtx, th, w)
			})
		}),
	)
}

// layoutList lays out the entries of the current group in a scrollable
// list.
func (s *sidebar) layoutList(gtx layout.Context, th *widget.Theme, w int) layout.Dimensions {
	n := s.entryCount()
	return s.list.Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions {
		return s.layoutRow(gtx, th, w, i+1)
	})
}

// layoutRow lays out one entry row and handles its double-click: a click
// with NumClicks >= 2 selects the entry and reports it through OnSelect.
func (s *sidebar) layoutRow(gtx layout.Context, th *widget.Theme, w, number int) layout.Dimensions {
	rh := gtx.Dp(sidebarRowDp)
	cs := clip.Rect{Max: image.Pt(w, rh)}.Push(gtx.Ops)
	s.rows[number-1].Add(gtx.Ops)
	cs.Pop()
	for {
		ev, ok := s.rows[number-1].Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindClick && ev.NumClicks >= 2 {
			s.activate(s.kind, s.group, number)
		}
	}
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
