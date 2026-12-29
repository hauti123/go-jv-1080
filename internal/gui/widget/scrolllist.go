package widget

import (
	"gioui.org/layout"
	giouiWidget "gioui.org/widget"
	"gioui.org/widget/material"
)

// ScrollbarWidthDp is the total width reserved for a ScrollList's
// scrollbar. The whole width is used by the track and handle so the handle
// is easy to grab with a mouse.
const ScrollbarWidthDp = 16

// scrollbarHandleMinDp keeps the handle usable even when only a small
// fraction of the content is visible.
const scrollbarHandleMinDp = 32

// scrollbarMaterialTheme supplies Gio's scrollbar implementation. All
// visible colors and dimensions are overridden from the MK-II Theme in
// ScrollList.Layout.
var scrollbarMaterialTheme = material.NewTheme()

// ScrollList is a layout.List with a visible, mouse-draggable scrollbar.
// It embeds Gio's widget.List, so the usual Position field and scrolling
// state remain available to callers.
type ScrollList struct {
	giouiWidget.List
}

// NewScrollList returns an empty scrollable list on axis.
func NewScrollList(axis layout.Axis) ScrollList {
	var l ScrollList
	l.List.Axis = axis
	return l
}

// Layout lays out the list and its scrollbar. The scrollbar occupies space
// beside the list (rather than covering its contents), and is drawn only
// when the content is scrollable. The track and handle use the supplied
// MK-II theme; Gio supplies the drag, track-click, and hover behavior.
func (l *ScrollList) Layout(gtx layout.Context, th *Theme, length int, element layout.ListElement) layout.Dimensions {
	if length <= 0 {
		// Gio's position-to-scrollbar conversion needs a non-empty list.
		return l.List.List.Layout(gtx, length, element)
	}

	style := material.List(scrollbarMaterialTheme, &l.List)
	style.AnchorStrategy = material.Occupy
	style.Track.MajorPadding = 0
	style.Track.MinorPadding = 0
	style.Track.Color = th.PanelBot
	style.Indicator.MajorMinLen = scrollbarHandleMinDp
	style.Indicator.MinorWidth = ScrollbarWidthDp
	style.Indicator.CornerRadius = 4
	style.Indicator.Color = th.Sub
	style.Indicator.HoverColor = th.Lit
	return style.Layout(gtx, length, element)
}
