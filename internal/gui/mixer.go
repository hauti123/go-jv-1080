package gui

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/jv1080"
)

// mixer is the mixer-style control section placed directly left of the
// MIDI player bar: one strip per tone (T1-T4) plus a master strip (MSTR).
//
// Per tone strip:
//
//	vertical fader   -> patch/temp/tone/<n>/efx/outputlevel (0-127)
//	small horiz. fader -> patch/temp/tone/<n>/tva/pan (-64..63, 0 = C)
//	M button         -> mute: toggles the tone switch behind the scenes
//	S button         -> solo: switches all other tones off behind the
//	                    scenes (their tone switch), restores them on un-solo
//
// Master strip:
//
//	vertical fader   -> patch/temp/common/level (0-127)
//	horizontal fader -> patch/temp/common/pan (-64..63)
//
// All writes go through send (App.send) as single-parameter DT1 writes by
// key; device-originated changes are fed back via applyParam, and whole
// patches via loadPatch, so the faders and buttons always show the current
// state of the temporary patch.
type mixer struct {
	send func(key string, value any)

	tones [4]mixerTone

	masterLevel *widget.Fader
	masterPan   *widget.Fader
}

// mixerTone is one tone strip: the two faders, the M/S buttons and the
// mute/solo bookkeeping. on is the user-intended tone switch state (what
// the M button shows); sent is the switch value last sent to / received
// from the device; soloed switches all other tones off while active.
type mixerTone struct {
	level *widget.Fader
	pan   *widget.Fader
	mute  *mixerButton
	solo  *mixerButton

	on     bool
	soloed bool
	sent   bool
}

// mixerButton is a small square bezel button with its own input tag (like
// the knob), labeled M or S; lit renders it highlighted.
type mixerButton struct {
	label   string
	lit     bool
	onPress func()
}

// parameter keys of the mixer controls
const (
	masterLevelKey = "patch/temp/common/level"
	masterPanKey   = "patch/temp/common/pan"
)

func toneLevelKey(t int) string {
	return fmt.Sprintf("patch/temp/tone/%d/efx/outputlevel", t)
}

func tonePanKey(t int) string {
	return fmt.Sprintf("patch/temp/tone/%d/tva/pan", t)
}

func toneSwitchKey(t int) string {
	return fmt.Sprintf("patch/temp/tone/%d/switch", t)
}

// mixer geometry in dp, 2x the compact size so the faders are big enough
// to grab and drag with the mouse; the header row grows to the mixer's
// height and the player bar stays top-aligned next to it
const (
	mixerPadDp          = 6
	mixerStripDp        = 92
	mixerGapDp          = 4
	mixerLabelDp        = 18
	mixerFaderWDp       = 32
	mixerFaderHDp       = 56
	mixerMasterFaderHDp = 88
	mixerPanWDp         = mixerStripDp - 8
	mixerPanHDp         = 18
	mixerBtnDp          = 28
	mixerHeightDp       = 2 * (barRow1Dp + barRow2Dp + barRow3Dp)
	mixerWidthDp        = 2*mixerPadDp + 5*mixerStripDp + 4*mixerGapDp
)

// newMixer returns the mixer bound to send (App.send) for all writes.
func newMixer(send func(key string, value any)) *mixer {
	m := &mixer{send: send}
	for i := range m.tones {
		t := i + 1
		tone := &m.tones[i]
		tone.on = true
		tone.sent = true
		tone.level = widget.NewFader(widget.FaderVertical, "", toneLevelKey(t), 0, 127)
		tone.level.OnChange = func(v int) { send(toneLevelKey(t), v) }
		tone.pan = widget.NewFader(widget.FaderHorizontal, "", tonePanKey(t), -64, 63)
		tone.pan.OnChange = func(v int) { send(tonePanKey(t), v) }
		tone.mute = &mixerButton{label: "M", onPress: func() { m.toggleMute(i) }}
		tone.solo = &mixerButton{label: "S", onPress: func() { m.toggleSolo(i) }}
	}
	m.masterLevel = widget.NewFader(widget.FaderVertical, "", masterLevelKey, 0, 127)
	m.masterLevel.OnChange = func(v int) { send(masterLevelKey, v) }
	m.masterPan = widget.NewFader(widget.FaderHorizontal, "", masterPanKey, -64, 63)
	m.masterPan.OnChange = func(v int) { send(masterPanKey, v) }
	return m
}

// anySolo reports whether any tone is soloed.
func (m *mixer) anySolo() bool {
	for i := range m.tones {
		if m.tones[i].soloed {
			return true
		}
	}
	return false
}

// effectiveOn returns whether tone i (0-3) should sound right now: its own
// switch state, unless another tone is soloed.
func (m *mixer) effectiveOn(i int) bool {
	return m.tones[i].on && (!m.anySolo() || m.tones[i].soloed)
}

// refreshSwitches writes the tone switch of every tone whose effective
// state differs from the last sent state (solo/mute changes).
func (m *mixer) refreshSwitches() {
	for i := range m.tones {
		e := m.effectiveOn(i)
		if e != m.tones[i].sent {
			m.tones[i].sent = e
			m.send(toneSwitchKey(i+1), e)
		}
	}
}

// toggleMute flips the tone switch of tone i (0-3) behind the scenes and
// updates the M button.
func (m *mixer) toggleMute(i int) {
	m.tones[i].on = !m.tones[i].on
	m.tones[i].mute.lit = !m.tones[i].on
	m.refreshSwitches()
}

// toggleSolo solos/unsolos tone i (0-3): while any solo is active, all
// non-soloed tones are switched off behind the scenes and restored when
// the last solo is lifted.
func (m *mixer) toggleSolo(i int) {
	m.tones[i].soloed = !m.tones[i].soloed
	m.tones[i].solo.lit = m.tones[i].soloed
	m.refreshSwitches()
}

// applyParam applies a device-originated parameter update (or one value
// of a loaded patch) to the mixer widgets; unknown keys are ignored.
func (m *mixer) applyParam(key string, value any) {
	switch key {
	case masterLevelKey:
		if n, ok := asInt(value); ok {
			m.masterLevel.Set(n)
		}
	case masterPanKey:
		m.masterPan.Set(asKnobValue(value))
		return
	}
	if !strings.HasPrefix(key, "patch/temp/tone/") {
		return
	}
	segs := strings.Split(key, "/")
	if len(segs) < 5 {
		return
	}
	t, err := strconv.Atoi(segs[3])
	if err != nil || t < 1 || t > 4 {
		return
	}
	tone := &m.tones[t-1]
	switch strings.Join(segs[4:], "/") {
	case "switch":
		on := false
		if n, ok := asInt(value); ok {
			on = n != 0
		} else if b, ok := value.(bool); ok {
			on = b
		}
		tone.sent = on
		// while another tone is soloed, this tone's switch is forced
		// off behind the scenes; keep the user's own state untouched
		if tone.soloed || !m.anySolo() {
			tone.on = on
			tone.mute.lit = !on
		}
	case "efx/outputlevel":
		if n, ok := asInt(value); ok {
			tone.level.Set(n)
		}
	case "tva/pan":
		tone.pan.Set(asKnobValue(value))
	}
}

// loadPatch initializes the mixer from a patch (e.g. the temporary patch
// read at device connect or a patch selected in the sidebar): all solos
// are cleared and every mixer parameter is applied.
func (m *mixer) loadPatch(p *jv1080.Patch) {
	for i := range m.tones {
		m.tones[i].soloed = false
		m.tones[i].solo.lit = false
	}
	for _, param := range jv1080.ListParams() {
		data := paramBytes(p, param)
		if data == nil {
			continue
		}
		if v, err := param.DecodeValue(data); err == nil {
			m.applyParam(param.Key, v)
		}
	}
}

// initDevice reads the whole temporary patch once and loads it into the
// mixer (called from App.SetDevice, like the screen's initDevice).
func (m *mixer) initDevice(c *jv1080.Client) {
	patch, err := c.ReadTemporaryPatch()
	if err != nil {
		return
	}
	m.loadPatch(patch)
}

// Layout draws the mixer block (as high as the player bar) and handles
// the input of the faders and buttons.
func (m *mixer) Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	w := gtx.Dp(unit.Dp(mixerWidthDp))
	h := gtx.Dp(unit.Dp(mixerHeightDp))
	widget.FillRect(gtx, 0, 0, float32(w), float32(h), th.PanelBot)
	widget.StrokeRect(gtx, 0, 0, float32(w), float32(h), gtx.Dp(unit.Dp(4)), th.PanelEdge)
	x := gtx.Dp(unit.Dp(mixerPadDp))
	stripW := gtx.Dp(unit.Dp(mixerStripDp))
	for i := range m.tones {
		m.layoutTone(gtx, th, i, x, stripW)
		x += stripW + gtx.Dp(unit.Dp(mixerGapDp))
	}
	m.layoutMaster(gtx, th, x, stripW)
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// layoutTone draws one tone strip at block-local x with the given strip
// width (px): label, vertical level fader, horizontal pan fader and the
// M/S buttons along the bottom.
func (m *mixer) layoutTone(gtx layout.Context, th *widget.Theme, i, x, stripW int) {
	pad := gtx.Dp(unit.Dp(mixerPadDp))
	labelH := gtx.Dp(unit.Dp(mixerLabelDp))
	label := fmt.Sprintf("T%d", i+1)
	cell := gtx.Dp(unit.Dp(widget.FontCellDp * 2))
	if c := widget.FitCell(gtx, label, stripW-8); c < cell {
		cell = c
	}
	ls := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, x+(stripW-ls.X)/2, pad, func() { widget.DrawPixelText(gtx, label, cell) })
	// vertical level fader
	fw := gtx.Dp(unit.Dp(mixerFaderWDp))
	fh := gtx.Dp(unit.Dp(mixerFaderHDp))
	fy := pad + labelH + gtx.Dp(unit.Dp(2))
	widget.Offset(gtx, x+(stripW-fw)/2, fy, func() {
		m.tones[i].level.Layout(gtx, th, mixerFaderWDp, mixerFaderHDp)
	})
	// small horizontal pan fader
	ph := gtx.Dp(unit.Dp(mixerPanHDp))
	py := fy + fh + gtx.Dp(unit.Dp(4))
	widget.Offset(gtx, x+gtx.Dp(unit.Dp(4)), py, func() {
		m.tones[i].pan.Layout(gtx, th, mixerPanWDp, mixerPanHDp)
	})
	// M and S buttons along the bottom
	bs := gtx.Dp(unit.Dp(mixerBtnDp))
	by := py + ph + gtx.Dp(unit.Dp(4))
	bw := 2*bs + gtx.Dp(unit.Dp(4))
	bx := x + (stripW-bw)/2
	widget.Offset(gtx, bx, by, func() { m.tones[i].mute.layout(gtx, th, mixerBtnDp) })
	widget.Offset(gtx, bx+bs+gtx.Dp(unit.Dp(4)), by, func() { m.tones[i].solo.layout(gtx, th, mixerBtnDp) })
}

// layoutMaster draws the master strip at block-local x: label MSTR,
// vertical level fader (taller) and horizontal pan fader.
func (m *mixer) layoutMaster(gtx layout.Context, th *widget.Theme, x, stripW int) {
	pad := gtx.Dp(unit.Dp(mixerPadDp))
	labelH := gtx.Dp(unit.Dp(mixerLabelDp))
	cell := gtx.Dp(unit.Dp(widget.FontCellDp * 2))
	if c := widget.FitCell(gtx, "MSTR", stripW-8); c < cell {
		cell = c
	}
	ls := widget.PixelTextSize("MSTR", cell)
	widget.Offset(gtx, x+(stripW-ls.X)/2, pad, func() { widget.DrawPixelText(gtx, "MSTR", cell) })
	// vertical level fader
	fw := gtx.Dp(unit.Dp(mixerFaderWDp))
	fh := gtx.Dp(unit.Dp(mixerMasterFaderHDp))
	fy := pad + labelH + gtx.Dp(unit.Dp(2))
	widget.Offset(gtx, x+(stripW-fw)/2, fy, func() {
		m.masterLevel.Layout(gtx, th, mixerFaderWDp, mixerMasterFaderHDp)
	})
	// horizontal pan fader
	py := fy + fh + gtx.Dp(unit.Dp(4))
	widget.Offset(gtx, x+gtx.Dp(unit.Dp(4)), py, func() {
		m.masterPan.Layout(gtx, th, mixerPanWDp, mixerPanHDp)
	})
}

// layout draws the button (block-local via the surrounding Offset) and
// handles its press.
func (b *mixerButton) layout(gtx layout.Context, th *widget.Theme, sizeDp int) layout.Dimensions {
	s := gtx.Dp(unit.Dp(sizeDp))
	cs := clip.Rect{Max: image.Pt(s, s)}.Push(gtx.Ops)
	event.Op(gtx.Ops, b)
	cs.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: b, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			if b.onPress != nil {
				b.onPress()
			}
		}
	}
	widget.FillRect(gtx, 0, 0, float32(s), float32(s), th.PanelEdge)
	widget.FillRect(gtx, 2, 2, float32(s)-4, float32(s)-4, th.PanelBot)
	litCol := th.Sub
	if b.lit {
		litCol = th.Lit
		widget.StrokeRect(gtx, 4, 4, float32(s)-8, float32(s)-8, 3, th.Lit)
	}
	cell := gtx.Dp(unit.Dp(widget.FontCellDp * 2))
	if c := widget.FitCell(gtx, b.label, s-12); c < cell {
		cell = c
	}
	sz := widget.PixelTextSize(b.label, cell)
	widget.Offset(gtx, (s-sz.X)/2, (s-sz.Y)/2, func() {
		widget.DrawPixelTextColor(gtx, b.label, cell, litCol, color.NRGBA{})
	})
	return layout.Dimensions{Size: image.Pt(s, s)}
}
