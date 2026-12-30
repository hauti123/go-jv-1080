package gui

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/jv1080"
)

// patchEditor is the patch edit screen: a tab bar with one COMMON tab
// (all patch-wide parameters) and one tab per tone (TONE 1-4, all
// per-tone parameters). Each tab shows its parameters as knob grids in
// sections, the wave selection as a 6-position switch knob plus a drop
// down list of the waves, the pitch/TVF envelopes as envelope editors
// and the patch name as a text field. All widgets are bound to
// "patch/temp/..." parameter keys; the key -> SysEx mapping lives in
// internal/jv1080.
type patchEditor struct {
	send func(key string, value any)

	tabs *widget.Tabs
	list widget.ScrollList

	knobs     map[string]*widget.Knob
	toggles   map[string]*widget.Toggle     // key -> on/off switch, e.g. "patch/temp/tone/1/switch"
	dds       map[string]*widget.Dropdown   // key -> dropdown, e.g. "patch/temp/common/efxtype"
	switches  map[string]*widget.SwitchKnob // key -> multi-position switch, e.g. "patch/temp/common/ctrl1hold"
	envs      map[string]*widget.Envelope   // block key -> envelope, e.g. "patch/temp/tone/1/pitch"
	eq        *widget.Curve                 // the STEREO-EQ curve widget of the EFX section
	eqSpec    *widget.Curve                 // the SPECTRUM curve widget of the EFX section (8 fixed-frequency band points)
	efxPrmSw  map[string]*widget.Toggle     // efxprm key -> 2-way switch, used when the current EFX type's spec for the slot has exactly two values
	efxPrmDD  map[string]*widget.Dropdown   // efxprm key -> dropdown, used when the current EFX type's spec for the slot is an enum whose options do not fit a knob readout or exceed 6 entries
	waves     map[int]*waveSel              // tone 1-4 -> wave group + wave number dropdowns
	expBoards jv1080.ExpansionConfig        // installed expansion boards per slot (from the YAML config), resolves EXP wave names
	name      *widget.TextField
	efxType   int            // last known EFX type (wire value 0-39), drives the efxprm knob titles/ranges/formats, the ctrl-target labels and the EQ widget visibility
	efxWire   map[string]int // efxprm key -> last known wire byte (0-127); the knob UI value may be signed (pan/feedback/...), so the wire value is tracked separately
	// static labels of the shared EFX line naming the parameters the EFX
	// Control Sources currently control (see EFXCtrlTarget)
	ctrl1Label, ctrl2Label string
	changed                bool // the user changed the current patch since it was loaded

	content [5][]section // section list per tab: 0 = common, 1-4 = tone 1-4

	// parameter documentation (doc/param-docs.md), shown as an overlay on
	// hover (5 s, timer reset by knob value changes) or right-click on a
	// parameter control; any click outside the overlay closes it
	docs      map[string]string
	hoverTags map[string]*hoverTag // item key -> event tag of its hover area
	hover     map[string]time.Time // item key -> pointer enter time
	now       time.Time            // time of the current frame, for hover-timer resets from OnChange callbacks
	docKey    string               // key of the parameter whose doc overlay is open ("" = closed)
	scrimTag  docTag               // full-area hit area behind the overlay
	panelTag  docTag               // hit area of the overlay panel itself

	// viewport geometry, recorded during Layout so dropdown overlays know
	// how much space there is below them (open direction): viewH is the
	// height of this screen's area, listTop the y of the scrollable content
	// within it, itemTop[key] the y of each item within the window, taking
	// the current scroll offset (scrollPx) into account
	viewH    int
	listTop  int
	tabH     int
	tabIdx   int
	scrollPx int
	secH     []int // last known height of each section of the current tab
	secTop   []int // content-relative y of each section
	curBaseY int   // window y of the current section's content top
	itemTop  map[string]int

	metricsKey        sectionMetricsKey
	metricsHeights    []int
	metricsGeneration uint64
	metricsValid      bool
}

// sectionMetricsKey identifies the structural inputs of section geometry.
type sectionMetricsKey struct {
	tab        int
	length     int
	minWidth   int
	maxWidth   int
	metric     unit.Metric
	generation uint64
}

// hoverTag is the event tag of one item's hover/right-click area.
type hoverTag struct{ key string }

// docTag is a plain event tag for the doc overlay scrim / panel.
type docTag struct{}

// waveSel holds the wave group dropdown and the wave number dropdown
// of one tone, plus the last known group/groupid for applyParam.
type waveSel struct {
	grp            *widget.Dropdown // wave group (INT-A..EXP-D)
	dd             *widget.Dropdown // wave number within the group
	group, groupID int
}

// itemKind classifies a layout item of a section.
type itemKind int

const (
	itemKnob      itemKind = iota // a knob, looked up in knobs by key
	itemToggle                    // an on/off switch, looked up in toggles by key
	itemDD                        // a dropdown list, looked up in dds by key
	itemSwitch                    // a multi-position switch knob, looked up in switches by key
	itemWave                      // one line of a tone: SWITCH toggle + WAVE GRP + WAVE dropdowns (key = "patch/temp/tone/N")
	itemEnv                       // an envelope editor, looked up in envs by block key
	itemText                      // the patch name field (key = "patch/temp/common/name")
	itemSwitchRow                 // one line of switch knobs, looked up in switches by each of keys
	itemDDPair                    // one line of two dropdowns, looked up in dds by each of keys
	itemStructRow                 // one line of the STRUCT controls: two pictogram dropdowns + two booster knobs, by keys
	itemEQ                        // the STEREO-EQ curve widget (key = eqKey), shown only for EFX type STEREO-EQ
	itemEQKnobs                   // the one-line knob row below the curve widget (LOW, P1, P2, HIGH, LEVEL), same visibility
	itemEFXPrms                   // the one-line row of all effect-specific EFXPRM knobs (key = efxPrmLineKey), shown for every EFX type except STEREO-EQ
	itemEFXShared                 // the second line of the EFX section: all EFX params every effect has + ctrl-target labels (key = efxSharedLineKey)
)

// item is one entry of a section: rows of consecutive knob items are
// packed into a knob row at layout time; all other kinds get a row of
// their own. Composite kinds (itemSwitchRow, itemDDPair, itemStructRow)
// use keys for the widgets of the line.
type item struct {
	kind itemKind
	key  string
	keys []string
}

// section is a titled group of items within a tab.
type section struct {
	title string
	items []item
}

// nameKey is the parameter key of the patch name.
const nameKey = "patch/temp/common/name"

// efxTypeKey is the parameter key of the patch EFX type (wire value 0-39).
const efxTypeKey = "patch/temp/common/efxtype"

// efxTypeStereoEQ is the wire value of the STEREO-EQ EFX type — its
// parameters form an EQ curve shown in the curve widget.
const efxTypeStereoEQ = 0

// efxTypeSpectrum is the wire value of the SPECTRUM EFX type — its eight
// bands have fixed frequencies and adjustable gains, shown as fixed-x
// points in the curve widget.
const efxTypeSpectrum = 4

// eqKey is the pseudo parameter key of the EQ curve widget item in the
// EFX section (the curve binds the efxprm keys itself).
const eqKey = "patch/temp/common/eq"

// eqPrmOrder is the knob order of the EQ line below the curve widget:
// LOW, P1, P2, HIGH, then the output LEVEL.
var eqPrmOrder = []string{
	"efxprm1", "efxprm2", // LOW FREQ, LOW GAIN
	"efxprm5", "efxprm6", "efxprm7", // P1 FREQ, P1 Q, P1 GAIN
	"efxprm8", "efxprm9", "efxprm10", // P2 FREQ, P2 Q, P2 GAIN
	"efxprm3", "efxprm4", // HI FREQ, HI GAIN
	"efxprm11", // LEVEL
}

// efxPrmSet is the set of the 12 generic EFX parameter keys; their knobs
// are rendered by the one-line EFXPRM row of the EFX section (or hidden
// while the EQ knob line is shown for STEREO-EQ).
var efxPrmSet = func() map[string]bool {
	m := make(map[string]bool, 12)
	for i := 1; i <= 12; i++ {
		m[commonKey(fmt.Sprintf("efxprm%d", i))] = true
	}
	return m
}()

// efxPrmLineKey is the pseudo parameter key of the one-line EFXPRM knob
// row item in the EFX section (the row binds the efxprm keys itself).
const efxPrmLineKey = "patch/temp/common/efxprmline"

// efxSharedLineKey is the pseudo parameter key of the second line of the
// EFX section (the shared-params row binds the keys itself).
const efxSharedLineKey = "patch/temp/common/efxshared"

// efxSharedNames are the EFX parameters every effect type has (output,
// level, chorus/reverb send, control source/depth); they form the second
// line of the EFX section together with the ctrl-target labels, below the
// effect-specific EFXPRM line.
var efxSharedNames = []string{
	"efxout", "efxlevel", "efxchorus", "efxreverb",
	"efxctrl1src", "efxctrl1depth", "efxctrl2src", "efxctrl2depth",
}

// efxSharedSet is efxSharedNames as full parameter keys.
var efxSharedSet = func() map[string]bool {
	m := make(map[string]bool, len(efxSharedNames))
	for _, n := range efxSharedNames {
		m[commonKey(n)] = true
	}
	return m
}()

// efxSharedTitles overrides the widget titles of shared EFX parameters
// (the generic knobTitle would render "EFXCTRL1DEPTH").
var efxSharedTitles = map[string]string{
	commonKey("efxctrl1depth"): "CTRL1 DEPTH",
	commonKey("efxctrl2depth"): "CTRL2 DEPTH",
}

// isEFXCtrlSrc reports whether key is one of the EFX Control Source
// parameters (rendered as dropdowns, not knobs).
func isEFXCtrlSrc(key string) bool {
	return key == commonKey("efxctrl1src") || key == commonKey("efxctrl2src")
}

// efxCtrlSrcTitle returns the dropdown title of an EFX Control Source
// parameter ("CTRL1 SRC" / "CTRL2 SRC").
func efxCtrlSrcTitle(key string) string {
	switch key {
	case commonKey("efxctrl1src"):
		return "CTRL1 SRC"
	case commonKey("efxctrl2src"):
		return "CTRL2 SRC"
	}
	return strings.ToUpper(key[strings.LastIndex(key, "/")+1:])
}

// eqCurvePoints returns the curve points of the STEREO-EQ EFX: the LOW
// and HIGH shelf pairs and the P1/P2 peaking pairs (with Q). Each point's
// x wire range is discrete (see the jv1080 EQ tables) and snaps to the
// XTicks frequency positions on the logarithmic 200 Hz..8 kHz axis.
func eqCurvePoints() []widget.CurvePoint {
	return []widget.CurvePoint{
		{Name: "LOW", XKey: commonKey("efxprm1"), YKey: commonKey("efxprm2"),
			XMin: 0, XMax: len(jv1080.EQLowFreqs) - 1, XTicks: jv1080.EQLowFreqs[:]},
		{Name: "P1", XKey: commonKey("efxprm5"), YKey: commonKey("efxprm7"), QKey: commonKey("efxprm6"),
			XMin: 0, XMax: len(jv1080.EQPeakingFreqs) - 1, XTicks: jv1080.EQPeakingFreqs[:], QTicks: jv1080.EQQFactors[:]},
		{Name: "P2", XKey: commonKey("efxprm8"), YKey: commonKey("efxprm10"), QKey: commonKey("efxprm9"),
			XMin: 0, XMax: len(jv1080.EQPeakingFreqs) - 1, XTicks: jv1080.EQPeakingFreqs[:], QTicks: jv1080.EQQFactors[:]},
		{Name: "HIGH", XKey: commonKey("efxprm3"), YKey: commonKey("efxprm4"),
			XMin: 0, XMax: len(jv1080.EQHighFreqs) - 1, XTicks: jv1080.EQHighFreqs[:]},
	}
}

// spectrumCurvePoints returns the curve points of the SPECTRUM EFX: one
// point per band (PRM1-8 = the band gains) locked to the band's fixed
// center frequency on the logarithmic axis, so the points only move
// up/down.
func spectrumCurvePoints() []widget.CurvePoint {
	pts := make([]widget.CurvePoint, len(jv1080.SpectrumBandFreqs))
	for i := range pts {
		pts[i] = widget.CurvePoint{
			Name:   jv1080.EQFreqName(jv1080.SpectrumBandFreqs[:], i),
			YKey:   commonKey(fmt.Sprintf("efxprm%d", i+1)),
			FixedX: true,
			XDisp:  jv1080.SpectrumBandFreqs[i],
		}
	}
	return pts
}

// SetExpansionBoards installs the expansion board configuration (slot ->
// board model) read from the YAML config file. The wave dropdowns of the
// tone tabs use it to show the wave names of the installed board when a
// patch from that expansion slot (EXP-A..D) is loaded.
func (p *patchEditor) SetExpansionBoards(boards jv1080.ExpansionConfig) {
	p.expBoards = boards
	p.invalidateSectionMetrics()
}

func (p *patchEditor) invalidateSectionMetrics() {
	p.metricsGeneration++
	p.metricsValid = false
}

// newPatchEditor returns the patch edit screen with all widgets created
// and wired to the send callback. docs maps parameter keys to their manual
// description (doc/param-docs.md) and may be nil.
func newPatchEditor(send func(key string, value any), docs map[string]string) *patchEditor {
	p := &patchEditor{
		send:      send,
		knobs:     make(map[string]*widget.Knob),
		toggles:   make(map[string]*widget.Toggle),
		dds:       make(map[string]*widget.Dropdown),
		switches:  make(map[string]*widget.SwitchKnob),
		envs:      make(map[string]*widget.Envelope),
		waves:     make(map[int]*waveSel),
		list:      widget.NewScrollList(layout.Vertical),
		docs:      docs,
		hoverTags: make(map[string]*hoverTag),
		hover:     make(map[string]time.Time),
		itemTop:   make(map[string]int),
		efxWire:   make(map[string]int, 12),
		efxPrmSw:  make(map[string]*widget.Toggle, 12),
		efxPrmDD:  make(map[string]*widget.Dropdown, 12),
	}
	// every widget edit goes through p.send and marks the current patch
	// as changed (dirty); device-originated updates via applyParam and
	// loadPatch do not
	p.send = func(key string, value any) {
		p.changed = true
		send(key, value)
	}
	// the STEREO-EQ curve widget of the EFX section: dragging a point sends
	// the changed efxprm and mirrors it into the bound knob; the x axis is
	// the logarithmic 200 Hz..8 kHz frequency scale, y is the gain wire
	// range 0-30 (-15..+15 dB, zero line at 15 = 0 dB)
	p.eq = widget.NewCurve("EQ", eqCurvePoints(), 0, len(jv1080.EQPeakingFreqs)-1, 0, jv1080.EQGainWireMax)
	p.eq.LogX = true
	p.eq.DispMin, p.eq.DispMax = 200, 8000 // Hz
	p.eq.QMin, p.eq.QMax = 0, len(jv1080.EQQFactors)-1
	p.eq.OnChange = func(key string, value int) {
		p.send(key, value)
		if efxPrmSet[key] {
			p.efxWire[key] = value
		}
		if k, ok := p.knobs[key]; ok {
			k.Set(value)
		}
	}
	// the SPECTRUM curve widget of the EFX section: one point per band at
	// its fixed frequency, movable only up/down (the band gains are
	// efxprm1..8, wire 0-30 = -15..+15 dB)
	p.eqSpec = widget.NewCurve("SPECTRUM", spectrumCurvePoints(), 0, 0, 0, jv1080.EQGainWireMax)
	p.eqSpec.LogX = true
	p.eqSpec.DispMin, p.eqSpec.DispMax = 200, 8000 // Hz
	p.eqSpec.OnChange = func(key string, value int) {
		p.send(key, value)
		if efxPrmSet[key] {
			p.efxWire[key] = value
		}
		if k, ok := p.knobs[key]; ok {
			k.Set(value)
		}
	}
	p.tabs = widget.NewTabs([]string{"COMMON", "TONE 1", "TONE 2", "TONE 3", "TONE 4"})
	p.name = widget.NewTextField("NAME", nameKey, 12)
	p.name.OnChange = func(s string) { p.send(nameKey, s) }
	p.buildCommon()
	for t := 1; t <= 4; t++ {
		p.buildTone(t)
	}
	return p
}

// toneKey renders the parameter key of a tone parameter: block "" is
// the tone block itself, otherwise a sub-block ("pitch", "tvf", ...).
func toneKey(t int, block, name string) string {
	if block == "" {
		return fmt.Sprintf("patch/temp/tone/%d/%s", t, name)
	}
	return fmt.Sprintf("patch/temp/tone/%d/%s/%s", t, block, name)
}

// commonKey renders the parameter key of a patch common parameter.
func commonKey(name string) string { return "patch/temp/common/" + name }

// knobTitle derives the knob title from the parameter block and name,
// e.g. block "tone/2/lfo1" name "rate" -> "LFO1 RATE".
func knobTitle(block, name string) string {
	segs := strings.Split(block, "/")
	if len(segs) >= 3 {
		return strings.ToUpper(segs[2] + " " + name)
	}
	return strings.ToUpper(name)
}

// stripSectionPrefix removes the section name from a widget title when
// the title starts with it (e.g. EFXOUT -> OUT in the EFX section,
// CHORUSLEVEL -> LEVEL in the CHORUS section, "LFO1 RATE" -> RATE in the
// "LFO 1" section). Comparison ignores spaces in the section name.
func stripSectionPrefix(sec, title string) string {
	s := strings.ToUpper(strings.ReplaceAll(sec, " ", ""))
	t := strings.ToUpper(title)
	if s != "" && len(t) > len(s) && strings.HasPrefix(t, s) {
		return strings.TrimLeft(t[len(s):], " ")
	}
	return title
}

// stripSectionTitles applies stripSectionPrefix to the titles of all
// widgets referenced by the sections' items.
func (p *patchEditor) stripSectionTitles(secs []section) {
	for _, s := range secs {
		strip := func(key string) {
			if k, ok := p.knobs[key]; ok {
				k.Title = stripSectionPrefix(s.title, k.Title)
			}
			if tg, ok := p.toggles[key]; ok {
				tg.Title = stripSectionPrefix(s.title, tg.Title)
			}
			if sw, ok := p.switches[key]; ok {
				sw.Title = stripSectionPrefix(s.title, sw.Title)
			}
			if d, ok := p.dds[key]; ok {
				d.Title = stripSectionPrefix(s.title, d.Title)
			}
		}
		for _, it := range s.items {
			switch it.kind {
			case itemKnob, itemToggle, itemSwitch, itemDD:
				strip(it.key)
			case itemSwitchRow, itemDDPair:
				for _, k := range it.keys {
					strip(k)
				}
			case itemEnv:
				if e, ok := p.envs[it.key]; ok {
					e.Title = stripSectionPrefix(s.title, e.Title)
				}
			}
		}
	}
}

// isSwitchParam reports whether a parameter only has the values 0 and 1
// (an on/off switch on the device).
func isSwitchParam(param jv1080.Param) bool {
	return param.Kind == jv1080.KindRaw && param.Min == 0 && param.Max == 1
}

// switchLabel holds the widget labels of an on/off switch: the title
// below the switch and the names of the two states shown next to the
// cap positions (on = value 1, off = value 0).
type switchLabel struct {
	title, on, off string
}

// controlSwitchLabels overrides title and state labels of the CONTROL
// section switches with the device's own option names (see
// doc/jv-1080-midi.md, patch common 0x33-0x38) — e.g. KEY ASSIGN shows
// SOLO/POLY instead of ON/OFF.
var controlSwitchLabels = map[string]switchLabel{
	"patch/temp/common/assign":     {"KEY ASSIGN", "SOLO", "POLY"},
	"patch/temp/common/legato":     {"LEGATO", "ON", "OFF"},
	"patch/temp/common/portamento": {"PORTA SW", "ON", "OFF"},
	"patch/temp/common/portmode":   {"PORTA MODE", "LEGATO", "NORMAL"},
	"patch/temp/common/porttype":   {"PORTA TYPE", "TIME", "RATE"},
	"patch/temp/common/portstart":  {"PORTA START", "NOTE", "PITCH"},
}

// patchControlSources are the patch control source options (see
// doc/jv-1080-midi.md, *P, patch common 0x3A/0x3B, values 0-15) shown in
// the CTRL2/3 SRC dropdowns.
var patchControlSources = []string{
	"OFF", "SYS-CTRL1", "SYS-CTRL2", "MODULATION", "BREATH", "FOOT",
	"VOLUME", "PAN", "EXPRESSION", "BENDER", "AFTERTOUCH",
	"LFO1", "LFO2", "VELOCITY", "KEYFOLLOW", "PLAYMATE",
}

// holdPeakLabels are the three positions of the hold/peak switches
// (patch common 0x3C-0x3F, values 0-2: OFF, HOLD, PEAK).
var holdPeakLabels = []string{"OFF", "HOLD", "PEAK"}

// controlWidget describes the widget kind, title and value labels of a
// parameter that is not a plain knob or on/off toggle (CONTROL section
// widgets, tone structure dropdowns).
type controlWidget struct {
	kind   itemKind
	title  string
	labels []string           // dropdown options / switch knob position labels
	pics   []widget.Pictogram // optional per-option pictograms of a dropdown
}

// controlWidgets maps CONTROL section parameters (and the EFX output
// select) to their special widgets: the control source selects become
// dropdowns, the hold/peak parameters and EFXOUT become multi-position
// switch knobs. For all of them the wire value equals the position index.
var controlWidgets = map[string]controlWidget{
	"patch/temp/common/ctrl2src":  {kind: itemDD, title: "CTRL2 SRC", labels: patchControlSources},
	"patch/temp/common/ctrl3src":  {kind: itemDD, title: "CTRL3 SRC", labels: patchControlSources},
	"patch/temp/common/efxhold":   {kind: itemSwitch, title: "EFX HOLD", labels: holdPeakLabels},
	"patch/temp/common/ctrl1hold": {kind: itemSwitch, title: "CTRL1 HOLD", labels: holdPeakLabels},
	"patch/temp/common/ctrl2hold": {kind: itemSwitch, title: "CTRL2 HOLD", labels: holdPeakLabels},
	"patch/temp/common/ctrl3hold": {kind: itemSwitch, title: "CTRL3 HOLD", labels: holdPeakLabels},
	"patch/temp/common/efxout":    {kind: itemSwitch, title: "OUT", labels: jv1080.EFXOutNames[:]},
}

// structWidgets maps the tone structure parameters (patch common 0x44/0x46,
// wire values 0-9 = structure types 1-10, see doc/patch-edit-mode.md) to
// dropdowns whose entries carry the signal-flow pictogram of the structure
// type, transcribed from doc/tone-struct/structure-01..10.svg.
var structWidgets = map[string]controlWidget{
	"patch/temp/common/struct12": {kind: itemDD, title: "STRUCT 12", labels: structTypeOptions, pics: widget.ToneStructPictograms},
	// STRUCT 34 shows the same diagrams with the tone labels of tones 3&4
	"patch/temp/common/struct34": {kind: itemDD, title: "STRUCT 34", labels: structTypeOptions, pics: widget.RelabelToneLabels(widget.ToneStructPictograms, 3)},
}

// boosterKnobs are the booster level parameters (patch common 0x45/0x47,
// wire values 0-3); their knob readout shows 0 / +6 / +12 / +18 dB instead
// of the raw wire value (see doc/patch-edit-mode.md).
var boosterKnobs = map[string]bool{
	"patch/temp/common/booster12": true,
	"patch/temp/common/booster34": true,
}

// boosterKnobFormat renders a booster wire value 0-3 as dB.
var boosterKnobFormat = func(v int) string {
	if v <= 0 {
		return "0"
	}
	return fmt.Sprintf("+%d", v*6)
}

// structTypeOptions are the dropdown labels of the 10 structure types; the
// wire value sent for an entry is its 0-based index.
var structTypeOptions = func() []string {
	out := make([]string, 10)
	for i := range out {
		out[i] = fmt.Sprintf("TYPE %d", i+1)
	}
	return out
}()

// specialWidgetFor returns the special widget (dropdown or switch knob) of
// a parameter key, if it has one (CONTROL section widgets, tone structure).
func specialWidgetFor(key string) (controlWidget, bool) {
	if cw, ok := controlWidgets[key]; ok {
		return cw, true
	}
	cw, ok := structWidgets[key]
	return cw, ok
}

// namesFitKnob reports whether all value names fit inside a knob readout
// (at most 5 characters each).
func namesFitKnob(names []string) bool {
	for _, n := range names {
		if len([]rune(n)) > 5 {
			return false
		}
	}
	return true
}

// namesUseDropdown reports whether a value-name list must be rendered as a
// dropdown instead of a knob readout: more than 6 entries in any case, or
// any entry longer than 5 characters.
func namesUseDropdown(names []string) bool {
	return len(names) > 6 || !namesFitKnob(names)
}

// knobWithNames are parameter keys whose value names would normally force a
// dropdown (see namesUseDropdown), but which are rendered as a knob
// instead — e.g. the reverb HF damp (unit Hz below the knob), the key range
// note selectors, FXM depth and the controller destinations. Per-tone
// keys use the tone/1 template. Issue #45 adds the LFO wave selectors, the
// TVA bias point and envelope curve, the TVF velocity curve and the chorus
// output routing (MIX/REV/MIX+REV — the readout shrinks for "MIX+REV").
var knobWithNames = func() map[string]bool {
	m := map[string]bool{
		"patch/temp/common/hfdamp":        true,
		"patch/temp/common/chorusout":     true,
		"patch/temp/tone/1/keylower":      true,
		"patch/temp/tone/1/keyupper":      true,
		"patch/temp/tone/1/fxmdepth":      true,
		"patch/temp/tone/1/lfo1/wave":     true,
		"patch/temp/tone/1/lfo2/wave":     true,
		"patch/temp/tone/1/tva/biaspoint": true,
		"patch/temp/tone/1/tva/envcurve":  true,
		"patch/temp/tone/1/tvf/velcurve":  true,
	}
	for c := 1; c <= 3; c++ {
		for d := 1; d <= 4; d++ {
			m[fmt.Sprintf("patch/temp/tone/1/ctrl%d/dst%d", c, d)] = true
		}
	}
	return m
}()

// isKnobWithNames reports whether key renders as a knob despite its value
// names (tone number normalized to the tone/1 template).
func isKnobWithNames(key string) bool {
	return knobWithNames[toneKeyRe.ReplaceAllString(key, "${1}1${2}")]
}

// itemKindFor returns the widget kind for a parameter key: parameters with a
// special widget (see controlWidgets, structWidgets) become dropdowns or
// switch knobs, the EFX Control Source parameters become dropdowns, two-valued
// parameters (0/1 or two value names) become on/off toggles, parameters with
// value names too long for a knob readout (or more than 6 of them) become
// dropdowns, everything else a knob.
func itemKindFor(key string) itemKind {
	if cw, ok := specialWidgetFor(key); ok {
		return cw.kind
	}
	if isEFXCtrlSrc(key) {
		return itemDD
	}
	if param, err := jv1080.ResolveParam(key); err == nil {
		if isSwitchParam(param) || len(param.Names) == 2 {
			return itemToggle
		}
		if len(param.Names) > 0 && !isKnobWithNames(key) && namesUseDropdown(param.Names) {
			return itemDD
		}
	}
	return itemKnob
}

// addParam creates the widget for a parameter — a Dropdown or SwitchKnob for
// parameters with a special CONTROL widget, a dropdown for the EFX Control
// Source parameters, a Toggle for 0/1 parameters, a knob otherwise — and
// wires its OnChange to send.
func (p *patchEditor) addParam(param jv1080.Param) {
	if cw, ok := specialWidgetFor(param.Key); ok {
		p.addControlWidget(param.Key, cw)
		return
	}
	if isEFXCtrlSrc(param.Key) {
		// EFX Control Source 1/2: dropdown with the source names
		// (wire value = option index 0-10), compact width so it fits
		// the one-line shared-params row of the EFX section
		dd := widget.NewDropdown(efxCtrlSrcTitle(param.Key), param.Key, jv1080.EFXCtrlSourceNames[:])
		dd.WidthDp = 170
		dd.OnChange = func(i int) { p.send(param.Key, i) }
		p.dds[param.Key] = dd
		return
	}
	if isSwitchParam(param) || len(param.Names) == 2 {
		// two-valued parameter: 2-way switch
		name := param.Key[strings.LastIndex(param.Key, "/")+1:]
		title := knobTitle(param.Block, name)
		p.addToggle(param.Key, title)
		tg := p.toggles[param.Key]
		if lbl, ok := controlSwitchLabels[param.Key]; ok {
			tg.Title = lbl.title
			tg.OnLabel = lbl.on
			tg.OffLabel = lbl.off
		} else if len(param.Names) == 2 {
			tg.OffLabel = param.Names[0]
			tg.OnLabel = param.Names[1]
		}
		return
	}
	if len(param.Names) > 0 && !isKnobWithNames(param.Key) && namesUseDropdown(param.Names) {
		// known value names that do not fit a knob readout (or more
		// than 6 entries): dropdown (wire value = option index)
		name := param.Key[strings.LastIndex(param.Key, "/")+1:]
		dd := widget.NewDropdown(knobTitle(param.Block, name), param.Key, param.Names)
		dd.OnChange = func(i int) { p.send(param.Key, i) }
		p.dds[param.Key] = dd
		return
	}
	p.addKnob(param)
	if boosterKnobs[param.Key] {
		p.knobs[param.Key].Format = boosterKnobFormat
	}
	if efxPrmSet[param.Key] {
		// every EFXPRM slot also gets a 2-way switch, used when the
		// current EFX type's spec for the slot has exactly two values,
		// and a dropdown, used when the slot's enum options do not fit a
		// knob readout or exceed 6 entries
		p.addEFXPrmSwitch(param.Key)
		p.addEFXPrmDropdown(param.Key)
	}
}

// addEFXPrmSwitch creates the 2-way switch of an efxprm slot (labels are
// set by applyEFXType from the current type's enum options) and wires its
// OnChange to send the wire value (0/1).
func (p *patchEditor) addEFXPrmSwitch(key string) {
	tg := widget.NewToggle("", key)
	tg.OnChange = func(on bool) {
		wire := 0
		if on {
			wire = 1
		}
		p.efxWire[key] = wire
		p.send(key, wire)
		// mirror into the knob and the curve widgets bound to the same key
		if k, ok := p.knobs[key]; ok {
			k.Set(wire)
		}
		if p.eq != nil {
			p.eq.SetByKey(key, wire)
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, wire)
		}
	}
	p.efxPrmSw[key] = tg
}

// addEFXPrmDropdown creates the dropdown of an efxprm slot (options and
// title are set by applyEFXType from the current type's enum options) and
// wires its OnChange to send the wire value (the option index).
func (p *patchEditor) addEFXPrmDropdown(key string) {
	dd := widget.NewDropdown("", key, nil)
	dd.OnChange = func(i int) {
		p.efxWire[key] = i
		p.send(key, i)
		// mirror into the knob and the curve widgets bound to the same key
		if spec, ok := p.efxSpec(key); ok {
			if k, ok := p.knobs[key]; ok {
				k.Set(spec.FromWire(i))
			}
		}
		if p.eq != nil {
			p.eq.SetByKey(key, i)
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, i)
		}
	}
	p.efxPrmDD[key] = dd
}

// efxSlotIsSwitch reports whether the efxprm key currently renders as a
// 2-way switch (its spec for the current EFX type is a two-option enum).
func (p *patchEditor) efxSlotIsSwitch(key string) bool {
	spec, ok := p.efxSpec(key)
	return ok && spec.Kind == jv1080.EFXEnum && len(spec.Options) == 2
}

// efxSlotKnobNames are the EFX parameter names whose enum slots render as
// a knob instead of a dropdown even when their options would normally
// force one (issue #45): the acceleration slots (0-15), the HF damp
// slots (200 Hz..8 kHz/BYPASS), the HEXA-CHORUS deviation slots
// (DLY DEV/PAN DEV, 0-20) and the STEREO-EQ peaking frequency slots
// (P1/P2 FREQ, 200 Hz..8 kHz) read naturally as a knob turn with the
// option name in the readout.
var efxSlotKnobNames = map[string]bool{
	"ACCEL":         true,
	"LOW ACCL":      true,
	"HI ACCL":       true,
	"HF DAMP":       true,
	"DELAY HF DAMP": true,
	"DLY DEV":       true,
	"PAN DEV":       true,
	"P1 FREQ":       true,
	"P2 FREQ":       true,
}

// efxSlotIsDropdown reports whether the efxprm key currently renders as a
// dropdown (its spec for the current EFX type is an enum with more than two
// options that do not fit a knob readout or exceed 6 entries, unless the
// parameter name is excepted in efxSlotKnobNames).
func (p *patchEditor) efxSlotIsDropdown(key string) bool {
	spec, ok := p.efxSpec(key)
	return ok && spec.Kind == jv1080.EFXEnum && len(spec.Options) != 2 && namesUseDropdown(spec.Options) && !efxSlotKnobNames[spec.Name]
}

// addKnob creates a knob for a raw/bipolar/pan parameter and wires its
// OnChange to send.
func (p *patchEditor) addKnob(param jv1080.Param) {
	key := param.Key
	title := knobTitle(param.Block, key[strings.LastIndex(key, "/")+1:])
	if t, ok := efxSharedTitles[key]; ok {
		title = t
	}
	var k *widget.Knob
	switch param.Kind {
	case jv1080.KindPan:
		k = widget.NewKnob(widget.KnobPan, title, key, param.Min, param.Max)
	case jv1080.KindBipolar:
		k = widget.NewKnob(widget.KnobBipolar, title, key, param.Min, param.Max)
	default:
		k = widget.NewKnob(widget.KnobMinMax, title, key, param.Min, param.Max)
	}
	k.Unit = param.Unit // unit below the knob, if known (doc/param-units.md)
	if len(param.Names) > 0 {
		// known value names that fit the knob readout: show the name
		// instead of the number; the knob value stays the wire index
		names := param.Names
		k.Format = func(v int) string {
			if v < 0 {
				v = 0
			}
			if v >= len(names) {
				v = len(names) - 1
			}
			return names[v]
		}
		k.SetRange(param.Min, min(param.Max, len(names)-1))
	}
	k.OnChange = func(v int) {
		p.resetDocHover(key) // a value change resets the doc-overlay hover timer
		wire := v
		if efxPrmSet[key] {
			// efxprm knobs work in UI units (pan/feedback/... may be
			// signed); the device takes the wire byte
			if spec, ok := p.efxSpec(key); ok {
				wire = spec.ToWire(v)
			}
			p.efxWire[key] = wire
		}
		p.send(key, wire)
		// mirror knob changes into the EQ curve widgets (efxprm keys, wire units)
		if p.eq != nil {
			p.eq.SetByKey(key, wire)
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, wire)
		}
	}
	p.knobs[key] = k
}

// efxPrmIndex returns the PRM number (1-12) of an efxprm parameter key,
// or 0 if key is not an EFXPRM key.
func efxPrmIndex(key string) int {
	if !strings.HasPrefix(key, "patch/temp/common/efxprm") {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(key, "patch/temp/common/efxprm"))
	if err != nil || n < 1 || n > 12 {
		return 0
	}
	return n
}

// efxSpec returns the spec of an efxprm key for the current EFX type.
func (p *patchEditor) efxSpec(key string) (jv1080.EFXParamSpec, bool) {
	i := efxPrmIndex(key)
	if i == 0 {
		return jv1080.EFXParamSpec{}, false
	}
	return jv1080.EFXParamSpecs(p.efxType)[i-1], true
}

// addToggle creates an on/off switch for a 0/1 parameter (e.g. the tone
// switch) and wires its OnChange to send the new state as a bool (the
// device layer maps true to 1, false to 0).
func (p *patchEditor) addToggle(key, title string) {
	tg := widget.NewToggle(title, key)
	tg.OnChange = func(on bool) { p.send(key, on) }
	p.toggles[key] = tg
}

// addControlWidget creates the dropdown or multi-position switch knob of a
// parameter with a special widget (CONTROL section, tone structure) and
// wires its OnChange to send the position index (for these parameters the
// wire value equals the index).
func (p *patchEditor) addControlWidget(key string, cw controlWidget) {
	switch cw.kind {
	case itemDD:
		dd := widget.NewDropdown(cw.title, key, cw.labels)
		if cw.pics != nil {
			dd.Pictograms = cw.pics
		}
		dd.OnChange = func(i int) { p.send(key, i) }
		p.dds[key] = dd
	case itemSwitch:
		sw := widget.NewSwitchKnob(cw.title, key, cw.labels)
		sw.OnChange = func(pos int) { p.send(key, pos) }
		p.switches[key] = sw
	}
}

// addEnvelope creates the 4-point envelope editor for a tone sub-block
// (pitch, tvf or tva) and wires its OnChange to send. The level range is
// taken from the block's l1 parameter (pitch: -63..+63, tvf/tva: 0..127);
// level keys without a device parameter (the TVA has no l4) stay unbound
// and the envelope holds that point at the release target 0 (issue #45).
func (p *patchEditor) addEnvelope(t int, block string) {
	base := toneKey(t, block, "")
	base = strings.TrimSuffix(base, "/")
	var tk, lk [4]string
	for i := 0; i < 4; i++ {
		tk[i] = fmt.Sprintf("%s/t%d", base, i+1)
		lk[i] = fmt.Sprintf("%s/l%d", base, i+1)
		if _, err := jv1080.ResolveParam(lk[i]); err != nil {
			lk[i] = "" // no such level parameter (e.g. tva/l4)
		}
	}
	e := widget.NewEnvelope(strings.ToUpper(block)+" ENV", tk, lk)
	if param, err := jv1080.ResolveParam(toneKey(t, block, "l1")); err == nil {
		e.SetLevelRange(param.Min, param.Max)
	}
	e.OnChange = func(timeKey string, timeVal int, levelKey string, levelVal int) {
		p.send(timeKey, timeVal)
		if levelKey != "" {
			p.send(levelKey, levelVal)
		}
		// sync the knobs bound to the same parameters
		if k, ok := p.knobs[timeKey]; ok {
			k.Set(timeVal)
		}
		if k, ok := p.knobs[levelKey]; ok {
			k.Set(levelVal)
		}
	}
	p.envs[base] = e
	// one knob per envelope parameter (t1-t4, l1-l4 where present), laid
	// out under the envelope widget; each knob change is mirrored into
	// the envelope
	for i := 0; i < 4; i++ {
		p.addEnvPointKnob(tk[i], fmt.Sprintf("T%d", i+1))
		if lk[i] != "" {
			p.addEnvPointKnob(lk[i], fmt.Sprintf("L%d", i+1))
		}
	}
}

// addEnvPointKnob creates a knob for one envelope time/level parameter.
// Its OnChange sends the value and mirrors it into the envelope widget.
func (p *patchEditor) addEnvPointKnob(key, title string) {
	param, err := jv1080.ResolveParam(key)
	if err != nil {
		return
	}
	var k *widget.Knob
	if param.Kind == jv1080.KindBipolar {
		k = widget.NewKnob(widget.KnobBipolar, title, key, param.Min, param.Max)
	} else {
		k = widget.NewKnob(widget.KnobMinMax, title, key, param.Min, param.Max)
	}
	k.Unit = param.Unit
	k.OnChange = func(v int) {
		p.resetDocHover(key) // a value change resets the doc-overlay hover timer
		p.send(key, v)
		// mirror into the envelope widget bound to the same block
		block := key[:strings.LastIndex(key, "/")]
		name := key[strings.LastIndex(key, "/")+1:]
		if e, ok := p.envs[block]; ok && len(name) == 2 && (name[0] == 't' || name[0] == 'l') && name[1] >= '1' && name[1] <= '4' {
			i := int(name[1] - '1')
			tv, lv := e.Point(i)
			if name[0] == 't' {
				tv = v
			} else {
				lv = v
			}
			e.SetPoint(i, tv, lv)
		}
	}
	p.knobs[key] = k
}

// addWaveSel creates the wave group switch knob (6 positions INT-A,
// INT-B, EXP-A..D) and the wave number dropdown for a tone.
func (p *patchEditor) addWaveSel(t int) {
	base := fmt.Sprintf("patch/temp/tone/%d", t)
	keyGroup := base + "/group"
	keyGroupID := base + "/groupid"
	keyNumber := base + "/number"
	labels := make([]string, len(jv1080.WaveSources))
	for i, s := range jv1080.WaveSources {
		labels[i] = s.Label
	}
	w := &waveSel{}
	w.grp = widget.NewDropdown("WAVE GRP", base, labels)
	w.grp.OnChange = func(pos int) {
		group, groupID := jv1080.DeviceWaveSource(p.expBoards, pos)
		w.group, w.groupID = group, groupID
		p.send(keyGroup, group)
		p.send(keyGroupID, groupID)
		opts := jv1080.WaveOptions(group, groupID)
		w.dd.SetOptions(opts)
		p.invalidateSectionMetrics()
		// clamp the wave number into the new group's range
		if n := w.dd.Value() + 1; n > len(opts) {
			w.dd.Set(len(opts) - 1)
			p.send(keyNumber, len(opts))
		}
	}
	w.dd = widget.NewDropdown("WAVE", keyNumber, jv1080.WaveOptions(0, 1))
	w.dd.OnChange = func(i int) { p.send(keyNumber, i+1) }
	p.waves[t] = w
}

// numbered returns the names name1..nameN, e.g. numbered("efxprm", 12).
func numbered(name string, n int) []string {
	out := make([]string, n)
	for i := 1; i <= n; i++ {
		out[i-1] = fmt.Sprintf("%s%d", name, i)
	}
	return out
}

// addEFXType creates the EFX type dropdown (one entry per EFX type from
// the manual) and wires its OnChange to send the type and relabel the
// EFXPRM knobs.
func (p *patchEditor) addEFXType() {
	opts := make([]string, jv1080.EFXTypeCount)
	for i := range opts {
		// the device display numbers the types 1-40 (manual numbering);
		// the wire value sent is the 0-based index
		opts[i] = fmt.Sprintf("%02d %s", i+1, jv1080.EFXTypes[i])
	}
	dd := widget.NewDropdown("EFX TYPE", efxTypeKey, opts)
	dd.OnChange = func(i int) {
		p.send(efxTypeKey, i)
		p.applyEFXType(i)
	}
	p.dds[efxTypeKey] = dd
	p.applyEFXType(0)
}

// applyEFXType reworks the 12 EFXPRM knobs for the given EFX type from the
// parameter specs transcribed from the manual (doc/efx-effect-guide.md):
// each knob gets the parameter name of the type (parameters that can be
// steered via EFX Control Source are prefixed with "*", like the manual's
// asterisk), the value range and display format of the parameter (dB,
// Hz, ms, %, pan L64..R63, balance D..:..E, enum names), and the matching
// knob style (pan knobs with center detent, bipolar knobs for signed
// values). Unused PRM slots fall back to a plain "PRM<n>" knob and are
// hidden by showItem. The last known wire value is restored in UI units.
// It also updates the ctrl-target labels of the shared EFX line.
func (p *patchEditor) applyEFXType(t int) {
	p.efxType = t
	p.invalidateSectionMetrics()
	specs := jv1080.EFXParamSpecs(t)
	for i := 1; i <= 12; i++ {
		key := commonKey(fmt.Sprintf("efxprm%d", i))
		k, ok := p.knobs[key]
		if !ok {
			continue
		}
		spec := specs[i-1]
		if spec.Name == "" {
			k.Title = fmt.Sprintf("PRM%d", i)
			k.Style = widget.KnobMinMax
			k.Format = nil
			k.Unit = ""
			k.SetRange(0, 127)
			continue
		}
		title := spec.Name
		if t == efxTypeSpectrum && i <= len(jv1080.SpectrumBandFreqs) {
			// SPECTRUM band knobs are labeled with the band's fixed
			// frequency instead of BANDx
			title = jv1080.EQFreqName(jv1080.SpectrumBandFreqs[:], i-1)
		}
		if spec.Controllable {
			title = "*" + title
		}
		// two-valued parameters render as a 2-way switch instead of a
		// knob: set its labels from the enum options and restore the
		// last known wire value
		if sw, ok := p.efxPrmSw[key]; ok && spec.Kind == jv1080.EFXEnum && len(spec.Options) == 2 {
			sw.Title = title
			sw.OffLabel = spec.Options[0]
			sw.OnLabel = spec.Options[1]
			sw.Set(spec.FromWire(p.efxWire[key]) != 0)
		}
		// enum options that do not fit a knob readout or exceed 6 entries
		// render as a dropdown instead of a knob: set its options from the
		// spec and restore the last known wire value (the option index)
		if dd, ok := p.efxPrmDD[key]; ok && spec.Kind == jv1080.EFXEnum && len(spec.Options) != 2 {
			dd.Title = title
			dd.SetOptions(spec.Options)
			dd.Set(p.efxWire[key])
		}
		k.Title = title
		k.Format = spec.Format
		k.Unit = spec.Unit() // per-EFX-type unit (EFXParamKind.Unit)
		switch spec.Kind {
		case jv1080.EFXPan:
			k.Style = widget.KnobPan
		case jv1080.EFXFeedback, jv1080.EFXDev, jv1080.EFXCoarse, jv1080.EFXFINE:
			k.Style = widget.KnobBipolar
		default:
			k.Style = widget.KnobMinMax
		}
		umin, umax := spec.UIRange()
		k.SetRange(umin, umax)
		k.Set(spec.FromWire(p.efxWire[key]))
		// keep the EQ curve widgets (STEREO-EQ / SPECTRUM) in sync with the
		// new type's wire values (efxprm keys, wire units)
		if p.eq != nil {
			p.eq.SetByKey(key, p.efxWire[key])
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, p.efxWire[key])
		}
	}
	// static labels of the shared EFX line: which PRM each control source
	// steers for this effect type
	p.ctrl1Label = jv1080.EFXCtrlTargetName(t, 1)
	p.ctrl2Label = jv1080.EFXCtrlTargetName(t, 2)
}

// buildCommon creates the widgets and the COMMON tab sections.
func (p *patchEditor) buildCommon() {
	// all common parameters except the name and the EFX type become
	// toggles (0/1) or knobs
	for _, param := range jv1080.ListParams() {
		if param.Block != "common" || param.Key == nameKey || param.Key == efxTypeKey {
			continue
		}
		p.addParam(param)
	}
	p.addEFXType()
	// the hold/peak switches get their own line above the control source
	// dropdowns, which share one line (see the CONTROL special case below)
	ctrl := []string{"assign", "legato", "bendup", "benddown", "portamento",
		"portmode", "porttype", "portstart", "porttime"}
	defs := []struct {
		title string
		names []string
	}{
		{"NAME", []string{"__name__"}},
		{"PATCH", []string{"level", "pan", "analogfeel", "octave", "stretch", "priority", "velrange", "tempo"}},
		{"STRUCT", nil}, // special-cased below: all four controls in one line
		{"EFX", nil},    // special-cased below: type dropdown, EQ widgets, PRM line, shared line
		{"CHORUS", []string{"choruslevel", "chorusrate", "chorusdepth", "choruspredelay", "chorusfeedback", "chorusout"}},
		{"REVERB", []string{"reverbtype", "reverblevel", "reverbtime", "hfdamp", "reverbfeedback"}},
		{"CONTROL", ctrl},
	}
	var secs []section
	for _, d := range defs {
		var items []item
		if d.title == "EFX" {
			// the EFX section: the EFX type dropdown first, then (for
			// STEREO-EQ only) the EQ curve widget and its knob line, then
			// one line with all effect-specific EFXPRM knobs, and finally
			// the second line with the EFX parameters every effect has
			// plus the ctrl-target labels: <param1> - CTRL1 SRC -
			// CTRL1 DEPTH - <param2> - CTRL2 SRC - CTRL2 DEPTH
			items = append(items, item{kind: itemDD, key: efxTypeKey})
			items = append(items, item{kind: itemEQ, key: eqKey})
			items = append(items, item{kind: itemEQKnobs, key: eqKey})
			items = append(items, item{kind: itemEFXPrms, key: efxPrmLineKey})
			items = append(items, item{kind: itemEFXShared, key: efxSharedLineKey})
		}
		if d.title == "STRUCT" {
			// all four STRUCT controls in one line: the two pictogram
			// dropdowns with the two booster knobs between them
			items = append(items, item{kind: itemStructRow, keys: []string{
				commonKey("struct12"), commonKey("booster12"),
				commonKey("struct34"), commonKey("booster34"),
			}})
		}
		for _, n := range d.names {
			if n == "__name__" {
				items = append(items, item{kind: itemText, key: nameKey})
				continue
			}
			key := commonKey(n)
			items = append(items, item{kind: itemKindFor(key), key: key})
		}
		if d.title == "CONTROL" {
			items = append(items,
				item{kind: itemSwitchRow, keys: []string{commonKey("efxhold"), commonKey("ctrl1hold"), commonKey("ctrl2hold"), commonKey("ctrl3hold")}},
				item{kind: itemDDPair, keys: []string{commonKey("ctrl2src"), commonKey("ctrl3src")}},
			)
		}
		secs = append(secs, section{title: d.title, items: items})
	}
	p.content[0] = p.ensureAllParams(secs, "common")
	p.stripSectionTitles(p.content[0])
	// the shared EFX line's widgets are not individual items; strip the
	// EFX prefix from their titles too (EFXLEVEL -> LEVEL, ...), then
	// re-apply the explicit title overrides
	for _, n := range efxSharedNames {
		key := commonKey(n)
		if k, ok := p.knobs[key]; ok {
			k.Title = stripSectionPrefix("EFX", k.Title)
		}
		if d, ok := p.dds[key]; ok {
			d.Title = stripSectionPrefix("EFX", d.Title)
		}
		if sw, ok := p.switches[key]; ok {
			sw.Title = stripSectionPrefix("EFX", sw.Title)
		}
		if t, ok := efxSharedTitles[key]; ok {
			if k, ok := p.knobs[key]; ok {
				k.Title = t
			}
		}
	}
}

// buildTone creates the widgets and the tab sections of one tone.
func (p *patchEditor) buildTone(t int) {
	p.addWaveSel(t)
	p.addEnvelope(t, "pitch")
	p.addEnvelope(t, "tvf")
	p.addEnvelope(t, "tva")
	// all tone parameters except the wave group/number and the envelope
	// times/levels become knobs
	skip := map[string]bool{
		toneKey(t, "", "group"): true, toneKey(t, "", "groupid"): true, toneKey(t, "", "number"): true,
	}
	for _, param := range jv1080.ListParams() {
		if !strings.HasPrefix(param.Block, fmt.Sprintf("tone/%d", t)) {
			continue
		}
		name := param.Key[strings.LastIndex(param.Key, "/")+1:]
		if skip[param.Key] || isEnvPoint(param.Block, name) {
			continue
		}
		p.addParam(param) // 0/1 params (switch, fxmswitch, rx*) become toggles
	}
	lfo := []string{"wave", "keytrig", "rate", "offset", "delay", "fade", "fadetime", "sync", "pitch", "filter", "amp", "pan"}
	ctrlNames := func() []string {
		var out []string
		for k := 1; k <= 4; k++ {
			out = append(out, fmt.Sprintf("dst%d", k), fmt.Sprintf("dep%d", k))
		}
		return out
	}()
	// the wave row holds the tone switch, the wave group dropdown and the
	// wave number dropdown in one line (see layoutItem, itemWave)
	waveItems := []item{
		{kind: itemWave, key: fmt.Sprintf("patch/temp/tone/%d", t)},
	}
	for _, n := range []string{"gain", "fxmswitch", "fxmcolor", "fxmdepth", "delaymode", "delaytime"} {
		key := toneKey(t, "", n)
		waveItems = append(waveItems, item{kind: itemKindFor(key), key: key})
	}
	defs := []struct {
		title string
		block string
		names []string
		env   bool
	}{
		{"WAVE", "", nil, false},
		{"RANGES", "", []string{"velfade", "vellower", "velupper", "keylower", "keyupper"}, false},
		{"RX", "", []string{"redamper", "rxvolume", "rxhold", "rxbend", "rxpan"}, false},
		{"CTRL 1", "ctrl1", ctrlNames, false},
		{"CTRL 2", "ctrl2", ctrlNames, false},
		{"CTRL 3", "ctrl3", ctrlNames, false},
		{"LFO 1", "lfo1", lfo, false},
		{"LFO 2", "lfo2", lfo, false},
		{"PITCH", "pitch", []string{"coarse", "fine", "random", "keyfollow", "depth", "velsense", "vt1", "vt4", "envkeyfollow"}, true},
		{"TVF", "tvf", []string{"filtertype", "cutoff", "cutoffkeyfollow", "resonance", "velres", "envdepth", "velcurve", "velsens", "vt1", "vt4", "envkeyfollow"}, true},
		{"TVA", "tva", []string{"level", "biasdir", "biaspoint", "bias", "envcurve", "envvel", "vt1", "vt4", "envkeyfollow", "pan", "pankeyfollow", "randompan", "altpan"}, true},
		{"EFX", "efx", []string{"output", "outputlevel", "chorus", "reverb"}, false},
	}
	var secs []section
	for _, d := range defs {
		var items []item
		if d.block == "" && d.names == nil {
			items = waveItems
		} else {
			for _, n := range d.names {
				key := toneKey(t, d.block, n)
				items = append(items, item{kind: itemKindFor(key), key: key})
			}
		}
		if d.env {
			base := strings.TrimSuffix(toneKey(t, d.block, ""), "/")
			items = append(items, item{kind: itemEnv, key: base})
			// knobs for the same envelope parameters, in the rows below
			// (only for parameters that exist — the TVA has no l4)
			for i := 1; i <= 4; i++ {
				for _, key := range []string{fmt.Sprintf("%s/t%d", base, i), fmt.Sprintf("%s/l%d", base, i)} {
					if _, ok := p.knobs[key]; ok {
						items = append(items, item{kind: itemKnob, key: key})
					}
				}
			}
		}
		secs = append(secs, section{title: d.title, items: items})
	}
	p.content[t] = p.ensureAllParams(secs, fmt.Sprintf("tone/%d", t))
	p.stripSectionTitles(p.content[t])
}

// isEnvPoint reports whether name is an envelope time/level key (t1-t4,
// l1-l4) of an envelope sub-block (pitch/tvf/tva).
func isEnvPoint(block, name string) bool {
	if len(name) != 2 || (name[0] != 't' && name[0] != 'l') || name[1] < '1' || name[1] > '4' {
		return false
	}
	segs := strings.Split(block, "/")
	return len(segs) == 3 && (segs[2] == "pitch" || segs[2] == "tvf" || segs[2] == "tva")
}

// ensureAllParams appends an "OTHER" section with knobs for all
// parameters of the given block (and its sub-blocks) that are not
// referenced by the sections yet (so that every parameter is editable).
func (p *patchEditor) ensureAllParams(secs []section, block string) []section {
	seen := make(map[string]bool)
	for _, s := range secs {
		for _, it := range s.items {
			seen[it.key] = true
			for _, k := range it.keys {
				seen[k] = true
			}
		}
	}
	inBlock := func(b string) bool {
		return b == block || strings.HasPrefix(b, block+"/")
	}
	var missing []item
	for _, param := range jv1080.ListParams() {
		if !inBlock(param.Block) || seen[param.Key] {
			continue
		}
		name := param.Key[strings.LastIndex(param.Key, "/")+1:]
		if param.Key == nameKey || isEnvPoint(param.Block, name) || isWaveParam(param.Block, name) {
			continue
		}
		if efxPrmSet[param.Key] {
			continue // rendered by the one-line EFXPRM row of the EFX section
		}
		if efxSharedSet[param.Key] {
			continue // rendered by the shared-params line of the EFX section
		}
		if _, ok := p.toggles[param.Key]; ok {
			continue // already a toggle (e.g. the tone switch)
		}
		if _, ok := p.dds[param.Key]; ok {
			continue // already a dropdown (e.g. the EFX type)
		}
		if _, ok := p.switches[param.Key]; ok {
			continue // already a switch knob (e.g. a hold/peak switch)
		}
		if _, ok := p.knobs[param.Key]; !ok {
			if _, ok := p.toggles[param.Key]; !ok {
				p.addParam(param)
			}
		}
		missing = append(missing, item{kind: itemKindFor(param.Key), key: param.Key})
	}
	if len(missing) > 0 {
		secs = append(secs, section{title: "OTHER", items: missing})
	}
	return secs
}

// isWaveParam reports whether name is one of the wave selection
// parameters (group, groupid, number) of a tone root block; they are
// handled by the wave switch knob and dropdown.
func isWaveParam(block, name string) bool {
	if name != "group" && name != "groupid" && name != "number" {
		return false
	}
	segs := strings.Split(block, "/")
	return len(segs) == 2 && segs[0] == "tone"
}

// patchTabKeyFilters are the only keyboard shortcuts handled by the patch
// editor. TAB is a system key in Gio, so it must be named explicitly.
var patchTabKeyFilters = []event.Filter{
	key.Filter{Name: key.NameTab, Optional: key.ModShift},
	key.Filter{Name: "C", Required: key.ModAlt},
	key.Filter{Name: "1", Required: key.ModAlt},
	key.Filter{Name: "2", Required: key.ModAlt},
	key.Filter{Name: "3", Required: key.ModAlt},
	key.Filter{Name: "4", Required: key.ModAlt},
}

// keyboardCaptured reports whether a text editor or an open dropdown should
// keep its normal keyboard behavior instead of switching patch tabs.
func (p *patchEditor) keyboardCaptured(gtx layout.Context) bool {
	if p.name != nil && p.name.HasFocus(gtx) {
		return true
	}
	for _, d := range p.dds {
		if d != nil && d.IsOpen() {
			return true
		}
	}
	for _, d := range p.efxPrmDD {
		if d != nil && d.IsOpen() {
			return true
		}
	}
	for _, w := range p.waves {
		if w == nil {
			continue
		}
		if (w.grp != nil && w.grp.IsOpen()) || (w.dd != nil && w.dd.IsOpen()) {
			return true
		}
	}
	return false
}

// handleTabKeys applies the patch-editor keyboard shortcuts. The filters are
// registered only while no text editor or dropdown is capturing keys, leaving
// those controls' normal keyboard handling untouched.
func (p *patchEditor) handleTabKeys(gtx layout.Context) {
	if p.keyboardCaptured(gtx) {
		return
	}
	for {
		ev, ok := gtx.Event(patchTabKeyFilters...)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == key.NameTab {
			delta := 1
			if e.Modifiers&key.ModShift != 0 {
				delta = -1
			}
			p.cycleTab(delta)
			continue
		}
		if e.Modifiers&key.ModAlt == 0 {
			continue
		}
		switch e.Name {
		case "C":
			p.tabs.Select(0)
		case "1":
			p.tabs.Select(1)
		case "2":
			p.tabs.Select(2)
		case "3":
			p.tabs.Select(3)
		case "4":
			p.tabs.Select(4)
		}
	}
}

// cycleTab moves the selected patch tab by delta, wrapping at either end.
func (p *patchEditor) cycleTab(delta int) {
	n := len(p.tabs.Labels)
	if n == 0 {
		return
	}
	next := (p.tabs.Selected + delta) % n
	if next < 0 {
		next += n
	}
	p.tabs.Select(next)
}

// updateTabDimming mirrors the tone on/off switches into the tab labels and
// reports whether any label changed. COMMON is never dimmed; selected tabs
// keep their normal selected chrome.
func (p *patchEditor) updateTabDimming() bool {
	n := len(p.tabs.Labels)
	if len(p.tabs.Dimmed) != n {
		p.tabs.Dimmed = make([]bool, n)
	}
	changed := false
	for i := range p.tabs.Dimmed {
		dimmed := false
		if i >= 1 && i <= 4 {
			tg := p.toggles[toneKey(i, "", "switch")]
			dimmed = tg != nil && !tg.On()
		}
		if p.tabs.Dimmed[i] != dimmed {
			p.tabs.Dimmed[i] = dimmed
			changed = true
		}
	}
	return changed
}

// Layout renders the tab bar and the scrollable content of the selected
// tab.
func (p *patchEditor) Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	p.now = gtx.Now
	p.handleTabKeys(gtx)
	p.updateTabDimming()
	// drain the doc-overlay scrim first: a click outside the overlay
	// closes it before anything else in this frame (a right-click on
	// another parameter then re-opens the overlay for that parameter
	// in the same frame, i.e. one click switches the doc)
	p.drainScrim(gtx)
	p.checkHover(gtx)
	p.viewH = gtx.Constraints.Max.Y
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := p.tabs.Layout(gtx, th)
			p.tabH = d.Size.Y
			return d
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			p.listTop = p.tabH + gtx.Dp(unit.Dp(6))
			return layout.Inset{Top: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return p.layoutContent(gtx, th)
			})
		}),
	)
	if p.docKey != "" {
		p.layoutDocOverlay(gtx, th)
	}
	// A tone toggle is laid out after the tab bar. If it changed state during
	// this pass, redraw once so its tab title does not remain one frame stale.
	if p.updateTabDimming() {
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}

// hoverDocDelay is how long a parameter control must be hovered before
// its doc overlay opens. The timer restarts on every pointer move over
// the control and on every knob value change (see resetDocHover), so the
// overlay does not pop up over a control that is being edited.
const hoverDocDelay = 5 * time.Second

// needsFrame reports whether the screen needs continuous frames (e.g. for
// the 5 s hover timer): the window is event-driven, so without this the
// timer would only advance when other events produce frames.
func (p *patchEditor) needsFrame() bool { return len(p.hover) > 0 }

// drainScrim handles presses on the doc-overlay scrim (registered while
// the overlay was open): any press outside the panel closes the overlay
// and resets the hover timers.
func (p *patchEditor) drainScrim(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &p.scrimTag, Kinds: pointer.Press})
		if !ok {
			return
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
			p.docKey = ""
			clear(p.hover)
		}
	}
}

// resetDocHover restarts the doc-overlay hover timer of key (if the
// pointer is currently over the control): changing a knob's value — by
// dragging, scrolling or double-click — resets the timer, so the overlay
// does not open while the knob is being turned (wheel scrolls produce no
// pointer moves that would reset the timer otherwise).
func (p *patchEditor) resetDocHover(key string) {
	if _, ok := p.hover[key]; ok {
		p.hover[key] = p.now
	}
}

// checkHover opens the doc overlay for any parameter that has been
// hovered for at least hoverDocDelay.
func (p *patchEditor) checkHover(gtx layout.Context) {
	for key, since := range p.hover {
		if gtx.Now.Sub(since) >= hoverDocDelay {
			delete(p.hover, key)
			if _, ok := LookupParamDoc(p.docs, key); ok {
				p.docKey = key
			}
		}
	}
}

// docMth is the text theme for the doc overlay panel (readable prose,
// unlike the LED font used by the controls).
var docMth = func() *material.Theme {
	m := material.NewTheme()
	m.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	return m
}()

// layoutDocOverlay draws the doc overlay for p.docKey, deferred on top of
// everything else: a full-area scrim that closes the overlay on any
// click outside the panel, and a centered panel with the parameter name
// and its description.
func (p *patchEditor) layoutDocOverlay(gtx layout.Context, th *widget.Theme) {
	key := p.docKey
	doc, ok := LookupParamDoc(p.docs, key)
	if !ok {
		p.docKey = ""
		return
	}

	// scrim: full-area hit area, deferred below the panel but above all
	// other widgets; any press on it closes the overlay (drained at the
	// top of Layout). Pass-through so the widgets below stay usable
	// and a right-click on another parameter reaches its hover area.
	m := op.Record(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	cs := clip.Rect{Min: image.Pt(-1<<20, -1<<20), Max: image.Pt(1<<20, 1<<20)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &p.scrimTag)
	cs.Pop()
	pass.Pop()
	op.Defer(gtx.Ops, m.Stop())

	// panel, deferred on top of the scrim; its own hit area swallows
	// clicks so they don't reach the scrim
	m = op.Record(gtx.Ops)
	maxW := gtx.Constraints.Max.X * 3 / 4
	maxH := gtx.Constraints.Max.Y * 3 / 4
	if maxW <= 0 {
		maxW = gtx.Dp(480)
	}
	if maxH <= 0 {
		maxH = gtx.Dp(320)
	}
	panelW := maxW
	pad := gtx.Dp(12)
	radius := gtx.Dp(6)
	cell := gtx.Dp(widget.FontCellDp)
	titleH := 7*cell + gtx.Dp(6) // LED title line + gap

	// measure the body text at decreasing font sizes until the panel
	// fits the height budget
	size := unit.Sp(13)
	var content layout.Dimensions
	for {
		mgtx := layout.Context{
			Ops:         new(op.Ops),
			Metric:      gtx.Metric,
			Now:         gtx.Now,
			Constraints: layout.Constraints{Max: image.Pt(panelW-2*pad, maxH)},
		}
		d := layout.Flex{Axis: layout.Vertical}.Layout(mgtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(0, titleH)}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				lbl := material.Label(docMth, size, doc)
				lbl.Color = th.Label
				lbl.MaxLines = 200
				return lbl.Layout(gtx)
			}),
		)
		content = d
		if d.Size.Y+2*pad <= maxH || size <= unit.Sp(9) {
			break
		}
		size--
	}
	panelH := min(content.Size.Y+2*pad, maxH)

	// center the panel in the window
	off := op.Offset(image.Pt((gtx.Constraints.Max.X-panelW)/2, (gtx.Constraints.Max.Y-panelH)/2)).Push(gtx.Ops)
	area := clip.Rect{Max: image.Pt(panelW, panelH)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &p.panelTag)
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &p.panelTag, Kinds: pointer.Press}); !ok {
			break
		}
		// swallow clicks on the panel itself
	}
	// panel chrome: opaque background + rounded border
	bg := th.PanelTop
	bg.A = 255
	widget.FillRect(gtx, 0, 0, float32(panelW), float32(panelH), bg)
	widget.StrokeRect(gtx, 0, 0, float32(panelW), float32(panelH), radius, th.Border)
	layout.Inset{Top: unit.Dp(8), Left: unit.Dp(8), Right: unit.Dp(8), Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max.X = panelW - 2*pad
		gtx.Constraints.Max.Y = panelH - 2*pad
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				// parameter name as the title, in the LED font
				return widget.DrawPixelTextColor(gtx, key, cell, th.Label, color.NRGBA{})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				lbl := material.Label(docMth, size, doc)
				lbl.Color = th.Label
				lbl.MaxLines = 200
				return lbl.Layout(gtx)
			}),
		)
	})
	area.Pop()
	off.Pop()
	op.Defer(gtx.Ops, m.Stop())
}

// layoutContent lays out the sections of the selected tab in a scrollable
// list.
func (p *patchEditor) layoutContent(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	secs := p.content[p.tabs.Selected]
	tabChanged := false
	if p.tabs.Selected != p.tabIdx || len(p.secH) != len(secs) {
		// Section heights are cached per tab; never reuse another tab's
		// heights for scroll offsets or overlay positioning.
		p.tabIdx = p.tabs.Selected
		p.secH = make([]int, len(secs))
		p.secTop = make([]int, len(secs))
		tabChanged = true
	}
	key := sectionMetricsKey{
		tab:        p.tabs.Selected,
		length:     len(secs),
		minWidth:   gtx.Constraints.Min.X,
		maxWidth:   gtx.Constraints.Max.X,
		metric:     gtx.Metric,
		generation: p.metricsGeneration,
	}
	if !p.metricsValid || key != p.metricsKey {
		p.metricsHeights = p.list.MeasureItemHeights(gtx, len(secs), func(mgtx layout.Context, i int) layout.Dimensions {
			return p.layoutSectionMode(mgtx, th, secs[i], true)
		})
		p.metricsKey = key
		p.metricsValid = true
	}
	p.list.SetExactItemHeights(p.metricsHeights)
	if tabChanged {
		p.list.ScrollTo(0)
	}
	copy(p.secH, p.metricsHeights)

	dims := p.list.Layout(gtx, th, len(secs), func(gtx layout.Context, i int) layout.Dimensions {
		// Native list input is applied before element layout. Reading the
		// offset here keeps section and dropdown geometry on the same frame.
		p.scrollPx = p.list.ScrollOffsetPx(len(secs))
		base := 0
		for j := 0; j < i; j++ {
			base += p.secH[j]
		}
		p.secTop[i] = base
		p.curBaseY = p.listTop + base - p.scrollPx
		d := p.layoutSection(gtx, th, secs[i])
		p.secH[i] = d.Size.Y
		return d
	})

	layoutScrollPx := p.scrollPx
	p.scrollPx = p.list.ScrollOffsetPx(len(secs))
	if layoutScrollPx != p.scrollPx {
		gtx.Execute(op.InvalidateCmd{})
	}
	for i, h := range p.metricsHeights {
		if p.secH[i] != h {
			p.metricsValid = false
			gtx.Execute(op.InvalidateCmd{})
			break
		}
	}
	if key.generation != p.metricsGeneration {
		p.metricsValid = false
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}

// layoutSection lays out one section inside a border, with the section
// title embedded in the top border line ("|---- TITLE ---...---|").
// The items are laid out as knob rows (consecutive knobs/toggles packed
// per row) and full-width rows for the other item kinds.
func (p *patchEditor) layoutSection(gtx layout.Context, th *widget.Theme, sec section) layout.Dimensions {
	return p.layoutSectionMode(gtx, th, sec, false)
}

func (p *patchEditor) layoutSectionMode(gtx layout.Context, th *widget.Theme, sec section, measure bool) layout.Dimensions {
	// secChild is one line of the section plus the items it contains (for
	// recording each item's y offset, used by the dropdown overlays)
	type secChild struct {
		items []item
		w     layout.Widget
	}
	var children []secChild
	// strict grid: each control occupies one cell of KnobDp + 12 dp gap,
	// rows are left-aligned (not spread over the full width) and wrap to a
	// new line when the controls of the section do not fit in one line
	cellW := gtx.Dp(widget.KnobDp) + gtx.Dp(unit.Dp(12))
	perRow := max(1, gtx.Constraints.Max.X/cellW)
	var row []item
	flush := func() {
		if len(row) == 0 {
			return
		}
		r := append([]item(nil), row...)
		row = nil
		children = append(children, secChild{items: r, w: func(gtx layout.Context) layout.Dimensions {
			kids := make([]layout.FlexChild, len(r))
			for i, it := range r {
				it := it
				kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return p.layoutItemMode(gtx, th, it, measure)
					})
				})
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx, kids...)
		}})
	}
	for _, it := range sec.items {
		if !p.showItem(it) {
			continue // e.g. the EQ curve line while another EFX type is selected
		}
		if it.kind == itemKnob || it.kind == itemToggle || it.kind == itemSwitch {
			if len(row) == perRow {
				flush() // row full: wrap to a new line
			}
			row = append(row, it)
			continue
		}
		flush()
		it := it
		children = append(children, secChild{items: []item{it}, w: func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return p.layoutItemMode(gtx, th, it, measure)
			})
		}})
	}
	flush()
	// content with padding; the top inset leaves room for the title
	// embedded in the top border. Children are stacked manually so each
	// item's y offset is known (dropdown overlays need it).
	dims := layout.Inset{Top: unit.Dp(14), Left: unit.Dp(6), Right: unit.Dp(6), Bottom: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		y := 0
		for _, ch := range children {
			if !measure {
				// item y within the window: section base + gap above the
				// border (8 dp) + top inset (14 dp) + row offset
				itemY := p.curBaseY + gtx.Dp(unit.Dp(8)) + gtx.Dp(unit.Dp(14)) + y
				for _, it := range ch.items {
					p.itemTop[it.key] = itemY
					for _, k := range it.keys {
						p.itemTop[k] = itemY
					}
				}
			}
			off := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			d := ch.w(gtx)
			off.Pop()
			y += d.Size.Y
		}
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, y)} // border spans the full width
	})
	// gap above the top border, separating it from the previous section.
	// It must sit inside the section (the list clips at its top edge), so
	// that the straddling title of the first section stays fully visible.
	gap := gtx.Dp(unit.Dp(8))
	if !measure {
		widget.Offset(gtx, 0, gap, func() {
			// border around the section, rounded corners
			widget.StrokeRect(gtx, 0, 0, float32(dims.Size.X), float32(dims.Size.Y), gtx.Dp(unit.Dp(6)), th.Border)
			// section title embedded in the top border: a background patch
			// cuts the border line, the LED text sits on it, straddling the edge
			cell := gtx.Dp(widget.FontCellDp)
			ts := widget.PixelTextSize(sec.title, cell)
			tx, ty := 10, -ts.Y/2
			widget.FillRect(gtx, float32(tx-2), float32(ty-1), float32(ts.X+4), float32(ts.Y+2), th.Background)
			widget.Offset(gtx, tx, ty, func() { widget.DrawPixelText(gtx, sec.title, cell) })
		})
	}
	return layout.Dimensions{Size: image.Pt(dims.Size.X, gap+dims.Size.Y)}
}

// layoutItem lays out a single item and wraps it in a hover area: hovering
// the control starts the 5 s doc-overlay timer, a right-click opens the
// doc overlay immediately.
func (p *patchEditor) layoutItem(gtx layout.Context, th *widget.Theme, it item) layout.Dimensions {
	return p.layoutItemMode(gtx, th, it, false)
}

func (p *patchEditor) layoutItemMode(gtx layout.Context, th *widget.Theme, it item, measure bool) layout.Dimensions {
	if measure {
		return p.layoutItemBodyMode(gtx, th, it, true)
	}
	p.now = gtx.Now // knob OnChange callbacks fire inside layoutItemBody and need the frame time
	// hand the viewport geometry to the dropdown(s) of this item so the
	// open list can pick its direction and cap its height
	if dd, ok := p.dds[it.key]; ok {
		dd.ViewH = p.viewH
		dd.TopY = p.itemTop[it.key]
	}
	dims := p.layoutItemBody(gtx, th, it)
	tag, ok := p.hoverTags[it.key]
	if !ok {
		tag = &hoverTag{key: it.key}
		p.hoverTags[it.key] = tag
	}
	// pass-through: the hover area sits on top of the widget's own hit
	// area and must not block events to it
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	area.Pop()
	pass.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: tag,
			Kinds:  pointer.Enter | pointer.Move | pointer.Leave | pointer.Press,
		})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Enter, pointer.Move:
			p.hover[it.key] = gtx.Now
		case pointer.Leave:
			delete(p.hover, it.key)
		case pointer.Press:
			if pe.Buttons&pointer.ButtonSecondary != 0 {
				if _, ok := LookupParamDoc(p.docs, it.key); ok {
					p.docKey = it.key
				}
			}
		}
	}
	return dims
}

// layoutItemBody lays out the widget of a single item.
func (p *patchEditor) layoutItemBody(gtx layout.Context, th *widget.Theme, it item) layout.Dimensions {
	return p.layoutItemBodyMode(gtx, th, it, false)
}

func (p *patchEditor) layoutItemBodyMode(gtx layout.Context, th *widget.Theme, it item, measure bool) layout.Dimensions {
	lay := itemLayouter{th: th, measure: measure}
	switch it.kind {
	case itemKnob:
		return lay.knob(gtx, p.knobs[it.key], 0)
	case itemToggle:
		return lay.toggle(gtx, p.toggles[it.key])
	case itemDD:
		return lay.dropdown(gtx, p.dds[it.key])
	case itemSwitch:
		return lay.switchKnob(gtx, p.switches[it.key])
	case itemText:
		return lay.textField(gtx, p.name)
	case itemEnv:
		return lay.envelope(gtx, p.envs[it.key])
	case itemDDPair:
		// one line: two dropdowns side by side, each at the nominal box
		// width (a Flex row would shrink the second one to the remaining
		// space, making the boxes different sizes)
		bw := gtx.Dp(widget.DropdownWidthDp)
		gap := gtx.Dp(unit.Dp(12))
		h := 0
		for i, k := range it.keys {
			k := k
			off := op.Offset(image.Pt(i*(bw+gap), 0)).Push(gtx.Ops)
			cgtx := gtx
			cgtx.Constraints.Max.X = bw
			d := p.layoutItemMode(cgtx, th, item{kind: itemDD, key: k}, measure)
			off.Pop()
			if d.Size.Y > h {
				h = d.Size.Y
			}
		}
		return layout.Dimensions{Size: image.Pt(len(it.keys)*(bw+gap)-gap, h)}
	case itemStructRow:
		// one line: STRUCT 12 dropdown, BOOST 12 knob, STRUCT 34 dropdown,
		// BOOST 34 knob. The two dropdowns share the width left over after
		// the knob cells (a Flex row would shrink the second dropdown to
		// the remaining space, making the boxes different sizes)
		keys := it.keys // struct12, booster12, struct34, booster34
		gap := gtx.Dp(unit.Dp(12))
		knobW := gtx.Dp(widget.KnobDp) + gap
		ddW := (gtx.Constraints.Max.X - 2*knobW - 3*gap) / 2
		if max := gtx.Dp(widget.DropdownPicWidthDp); ddW > max {
			ddW = max
		}
		if ddW < gtx.Dp(widget.DropdownWidthDp) {
			ddW = gtx.Dp(widget.DropdownWidthDp)
		}
		kids := make([]layout.FlexChild, len(keys))
		for i, k := range keys {
			k := k
			kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					kind := itemKnob
					if _, ok := p.dds[k]; ok {
						kind = itemDD
						gtx.Constraints.Max.X = ddW // cap the dropdown box width
					}
					return p.layoutItemMode(gtx, th, item{kind: kind, key: k}, measure)
				})
			})
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx, kids...)
	case itemSwitchRow:
		// one line: the switch knobs of the keys, packed like a knob row
		kids := make([]layout.FlexChild, len(it.keys))
		for i, k := range it.keys {
			k := k
			kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return p.layoutItemMode(gtx, th, item{kind: itemSwitch, key: k}, measure)
				})
			})
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx, kids...)
	case itemEQ:
		if p.efxType == efxTypeSpectrum {
			return lay.curve(gtx, p.eqSpec)
		}
		return lay.curve(gtx, p.eq)
	case itemEQKnobs:
		return p.layoutEQKnobsMode(gtx, th, measure)
	case itemEFXPrms:
		// one line with all effect-specific EFXPRM widgets of the
		// current EFX type (unused PRM slots are skipped; two-valued
		// parameters render as 2-way switches), shrunk to fit
		var entries []lineEntry
		specs := jv1080.EFXParamSpecs(p.efxType)
		for i := 1; i <= 12; i++ {
			if specs[i-1].Name == "" {
				continue
			}
			key := commonKey(fmt.Sprintf("efxprm%d", i))
			if p.efxSlotIsSwitch(key) {
				if sw, ok := p.efxPrmSw[key]; ok {
					entries = append(entries, lineEntry{sw: sw})
				}
				continue
			}
			if p.efxSlotIsDropdown(key) {
				if dd, ok := p.efxPrmDD[key]; ok {
					entries = append(entries, lineEntry{dd: dd})
				}
				continue
			}
			if k, ok := p.knobs[key]; ok {
				entries = append(entries, lineEntry{knob: k})
			}
		}
		return p.layoutLineMode(gtx, th, entries, measure)
	case itemEFXShared:
		return p.layoutEFXSharedMode(gtx, th, measure)
	case itemWave:
		// one line: SWITCH toggle, WAVE GRP dropdown, WAVE dropdown
		t, _ := strconv.Atoi(strings.TrimPrefix(it.key, "patch/temp/tone/"))
		w := p.waves[t]
		if !measure {
			w.grp.ViewH, w.grp.TopY = p.viewH, p.itemTop[it.key]
			w.dd.ViewH, w.dd.TopY = p.viewH, p.itemTop[it.key]
		}
		sw := p.toggles[toneKey(t, "", "switch")]
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return lay.toggle(gtx, sw) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return lay.dropdown(gtx, w.grp)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return lay.dropdown(gtx, w.dd)
				})
			}),
		)
	}
	return layout.Dimensions{}
}

// showItem reports whether a section item is rendered for the current EFX
// type: the EQ curve widget and its knob line only for STEREO-EQ, the
// EFXPRM one-liner for every other EFX type; individual EFXPRM knob items
// are only shown for PRM slots that the type actually uses.
func (p *patchEditor) showItem(it item) bool {
	switch it.kind {
	case itemEQ:
		// the curve widget is shown for the two EQ-like types
		return p.efxType == efxTypeStereoEQ || p.efxType == efxTypeSpectrum
	case itemEQKnobs:
		return p.efxType == efxTypeStereoEQ
	case itemEFXPrms:
		return p.efxType != efxTypeStereoEQ
	}
	if it.kind == itemKnob || it.kind == itemToggle {
		if efxPrmSet[it.key] {
			if p.efxType == efxTypeStereoEQ || p.efxSlotIsDropdown(it.key) {
				return false
			}
			spec, ok := p.efxSpec(it.key)
			return ok && spec.Name != ""
		}
	}
	return true
}

// lineEntry is one cell of a one-line widget row: a knob, a 2-way switch
// (toggle), a multi-position switch knob, a dropdown or a static text
// label.
type lineEntry struct {
	knob  *widget.Knob
	sw    *widget.Toggle
	sk    *widget.SwitchKnob
	dd    *widget.Dropdown
	label string
}

// measuredWidget is implemented by widgets whose closed dimensions are
// independent of drawing and input state.
type measuredWidget interface {
	Measure(layout.Context) image.Point
	Layout(layout.Context, *widget.Theme) layout.Dimensions
}

// itemLayouter selects real widget layout or side-effect-free measurement
// while leaving the surrounding Flex and inset constraints unchanged.
type itemLayouter struct {
	th      *widget.Theme
	measure bool
}

func (l itemLayouter) widget(gtx layout.Context, w measuredWidget) layout.Dimensions {
	if l.measure {
		return layout.Dimensions{Size: w.Measure(gtx)}
	}
	return w.Layout(gtx, l.th)
}

func (l itemLayouter) knob(gtx layout.Context, k *widget.Knob, sizeDp int) layout.Dimensions {
	if l.measure {
		return layout.Dimensions{Size: k.MeasureSize(gtx, sizeDp)}
	}
	return k.LayoutSize(gtx, l.th, sizeDp)
}

func (l itemLayouter) toggle(gtx layout.Context, w *widget.Toggle) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) dropdown(gtx layout.Context, w *widget.Dropdown) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) switchKnob(gtx layout.Context, w *widget.SwitchKnob) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) textField(gtx layout.Context, w *widget.TextField) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) envelope(gtx layout.Context, w *widget.Envelope) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) curve(gtx layout.Context, w *widget.Curve) layout.Dimensions {
	return l.widget(gtx, w)
}

func (l itemLayouter) label(gtx layout.Context, s string) layout.Dimensions {
	cell := widget.FitCell(gtx, s, gtx.Dp(unit.Dp(56)))
	if l.measure {
		return layout.Dimensions{Size: widget.PixelTextSize(strings.ToUpper(s), cell)}
	}
	return widget.DrawPixelText(gtx, s, cell)
}

// layoutEQKnobs lays out the STEREO-EQ widgets in one line below the curve
// widget, in band order LOW, P1, P2, HIGH (then LEVEL); two-valued
// parameters (LOW/HI FREQ) render as 2-way switches.
func (p *patchEditor) layoutEQKnobs(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	return p.layoutEQKnobsMode(gtx, th, false)
}

func (p *patchEditor) layoutEQKnobsMode(gtx layout.Context, th *widget.Theme, measure bool) layout.Dimensions {
	var entries []lineEntry
	for _, n := range eqPrmOrder {
		key := commonKey(n)
		if p.efxSlotIsSwitch(key) {
			if sw, ok := p.efxPrmSw[key]; ok {
				entries = append(entries, lineEntry{sw: sw})
			}
			continue
		}
		if p.efxSlotIsDropdown(key) {
			if dd, ok := p.efxPrmDD[key]; ok {
				entries = append(entries, lineEntry{dd: dd})
			}
			continue
		}
		if k, ok := p.knobs[key]; ok {
			entries = append(entries, lineEntry{knob: k})
		}
	}
	return p.layoutLineMode(gtx, th, entries, measure)
}

// layoutLine lays out the given entries in one line, shrinking the
// knob/switch cells so the whole line fits the available width.
func (p *patchEditor) layoutLine(gtx layout.Context, th *widget.Theme, entries []lineEntry) layout.Dimensions {
	return p.layoutLineMode(gtx, th, entries, false)
}

func (p *patchEditor) layoutLineMode(gtx layout.Context, th *widget.Theme, entries []lineEntry, measure bool) layout.Dimensions {
	lay := itemLayouter{th: th, measure: measure}
	const gapDp = 12
	n := len(entries)
	if n == 0 {
		return layout.Dimensions{}
	}
	fixedDp := 0.0
	nFlex := 0
	for _, e := range entries {
		switch {
		case e.knob != nil || e.sw != nil || e.sk != nil:
			nFlex++
		case e.dd != nil:
			if e.dd.WidthDp > 0 {
				fixedDp += float64(e.dd.WidthDp)
			} else {
				fixedDp += float64(widget.DropdownWidthDp)
			}
		case e.label != "":
			fixedDp += float64(widget.PixelTextSize(e.label, 1).X) / float64(gtx.Metric.PxPerDp)
		}
	}
	availDp := float64(gtx.Constraints.Max.X) / float64(gtx.Metric.PxPerDp)
	sizeDp := float64(widget.KnobDp)
	if nFlex > 0 {
		if w := (availDp - fixedDp - float64(n-1)*gapDp) / float64(nFlex); w < sizeDp {
			sizeDp = w
		}
	}
	if sizeDp < 28 { // keep the controls usable even in a narrow window
		sizeDp = 28
	}
	kids := make([]layout.FlexChild, n)
	for i, e := range entries {
		e := e
		kids[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: unit.Dp(gapDp)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				switch {
				case e.knob != nil:
					return lay.knob(gtx, e.knob, int(sizeDp))
				case e.sw != nil || e.sk != nil:
					cgtx := gtx
					cgtx.Constraints.Max.X = gtx.Dp(unit.Dp(int(sizeDp)))
					if e.sw != nil {
						return lay.toggle(cgtx, e.sw)
					}
					return lay.switchKnob(cgtx, e.sk)
				case e.dd != nil:
					return lay.dropdown(gtx, e.dd)
				default:
					return lay.label(gtx, e.label)
				}
			})
		})
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx, kids...)
}

// layoutEFXShared lays out the second line of the EFX section in one
// single row: the EFX parameters every effect has (efxSharedNames, knobs
// shrunk to fit + CTRL SRC dropdowns at compact width), interleaved with
// the static ctrl-target labels:
//
//	<param1> - CTRL1 SRC - CTRL1 DEPTH - <param2> - CTRL2 SRC - CTRL2 DEPTH
//
// where <param1>/<param2> name the effect parameters that EFX Control
// Source 1/2 steer for the current EFX type (p.ctrl1Label/p.ctrl2Label).
func (p *patchEditor) layoutEFXShared(gtx layout.Context, th *widget.Theme) layout.Dimensions {
	return p.layoutEFXSharedMode(gtx, th, false)
}

func (p *patchEditor) layoutEFXSharedMode(gtx layout.Context, th *widget.Theme, measure bool) layout.Dimensions {
	var entries []lineEntry
	for _, n := range efxSharedNames {
		key := commonKey(n)
		switch {
		case key == commonKey("efxctrl1src"):
			entries = append(entries, lineEntry{label: p.ctrl1Label}, lineEntry{dd: p.dds[key]})
		case key == commonKey("efxctrl2src"):
			entries = append(entries, lineEntry{label: p.ctrl2Label}, lineEntry{dd: p.dds[key]})
		default:
			if k, ok := p.knobs[key]; ok {
				entries = append(entries, lineEntry{knob: k})
			} else if d, ok := p.dds[key]; ok {
				entries = append(entries, lineEntry{dd: d})
			} else if sw, ok := p.switches[key]; ok {
				entries = append(entries, lineEntry{sk: sw})
			}
		}
	}
	if !measure {
		// hand the viewport geometry to the CTRL SRC dropdowns so their open
		// lists pick a direction and cap their height
		for _, e := range entries {
			if e.dd != nil {
				e.dd.ViewH, e.dd.TopY = p.viewH, p.itemTop[efxSharedLineKey]
			}
		}
	}
	return p.layoutLineMode(gtx, th, entries, measure)
}

// dirty reports whether the user changed the current patch since it was
// loaded into the editor (any widget edit); selecting another patch would
// then discard those changes.
func (p *patchEditor) dirty() bool { return p.changed }

// loadPatch initializes all widgets with the parameters of the given patch
// and clears the dirty flag.
func (p *patchEditor) loadPatch(patch *jv1080.Patch) {
	for _, param := range jv1080.ListParams() {
		data := paramBytes(patch, param)
		if data == nil {
			continue
		}
		if v, err := param.DecodeValue(data); err == nil {
			p.applyParam(param.Key, v)
		}
	}
	p.changed = false
}

// initDevice reads the whole temporary patch once and applies every
// parameter to its widget.
func (p *patchEditor) initDevice(c *jv1080.Client) {
	patch, err := c.ReadTemporaryPatch()
	if err != nil {
		return
	}
	p.loadPatch(patch)
}

// paramBytes extracts the raw bytes of a parameter from a patch block.
func paramBytes(patch *jv1080.Patch, param jv1080.Param) []byte {
	size := param.Size()
	if param.Block == "common" {
		if param.Offset+size <= len(patch.Common) {
			return patch.Common[param.Offset : param.Offset+size]
		}
		return nil
	}
	segs := strings.Split(param.Block, "/")
	if len(segs) < 2 || segs[0] != "tone" {
		return nil
	}
	t, err := strconv.Atoi(segs[1])
	if err != nil || t < 1 || t > 4 {
		return nil
	}
	tone := patch.Tones[t-1]
	if param.Offset+size <= len(tone) {
		return tone[param.Offset : param.Offset+size]
	}
	return nil
}

// applyParam applies a device-originated parameter update to the widget
// bound to key, without re-sending it.
func (p *patchEditor) applyParam(key string, value any) {
	if tg, ok := p.toggles[key]; ok {
		if n, ok := asInt(value); ok {
			tg.Set(n != 0)
		} else if b, ok := value.(bool); ok {
			tg.Set(b)
		}
		return
	}
	if dd, ok := p.dds[key]; ok {
		if n, ok := asInt(value); ok {
			dd.Set(n)
		}
		if key == efxTypeKey {
			if n, ok := asInt(value); ok {
				p.applyEFXType(n)
			}
		}
		return
	}
	if efxPrmSet[key] {
		// EFXPRM device update: a wire byte; the slot renders as a 2-way
		// switch or a knob depending on the current type's spec
		wire := asKnobValue(value)
		p.efxWire[key] = wire
		spec, _ := p.efxSpec(key)
		ui := spec.FromWire(wire)
		// the knob stays in sync even while the slot renders as a switch
		// or dropdown, so switching EFX type restores the right value
		if k, ok := p.knobs[key]; ok {
			k.Set(ui)
		}
		if p.efxSlotIsSwitch(key) {
			if sw, ok := p.efxPrmSw[key]; ok {
				sw.Set(ui != 0)
			}
		} else if p.efxSlotIsDropdown(key) {
			if dd, ok := p.efxPrmDD[key]; ok {
				dd.Set(wire) // enum: wire value = option index
			}
		}
		if p.eq != nil {
			p.eq.SetByKey(key, wire)
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, wire)
		}
		return
	}
	if sw, ok := p.switches[key]; ok {
		if n, ok := asInt(value); ok {
			sw.Set(n)
		}
		return
	}
	// envelope time/level keys: "<block>/tN" or "<block>/lN" — update the
	// envelope widget and the knob bound to the same parameter; other
	// parameters of an envelope block (e.g. tva/pan, pitch/coarse) fall
	// through to the generic knob branch below
	if block := key[:strings.LastIndex(key, "/")]; block != "" {
		if e, ok := p.envs[block]; ok {
			name := key[strings.LastIndex(key, "/")+1:]
			if len(name) == 2 && (name[0] == 't' || name[0] == 'l') && name[1] >= '1' && name[1] <= '4' {
				i := int(name[1] - '1')
				tv, lv := e.Point(i)
				if n, ok := asInt(value); ok {
					if name[0] == 't' {
						tv = n
					} else {
						lv = n
					}
					if k, ok := p.knobs[key]; ok {
						k.Set(n) // mirror into the knob as well
					}
				}
				e.SetPoint(i, tv, lv)
				return
			}
		}
	}
	if k, ok := p.knobs[key]; ok {
		v := asKnobValue(value)
		k.Set(v)
		// mirror device updates into the EQ curve widgets (efxprm keys, wire units)
		if p.eq != nil {
			p.eq.SetByKey(key, v)
		}
		if p.eqSpec != nil {
			p.eqSpec.SetByKey(key, v)
		}
		return
	}
	if key == nameKey {
		if s, ok := value.(string); ok {
			p.name.Set(s)
		}
		return
	}
	// wave group / group id / number of a tone
	if t, ok := toneNumberOf(key); ok {
		w := p.waves[t]
		base := fmt.Sprintf("patch/temp/tone/%d", t)
		switch key {
		case base + "/number":
			if n, ok := asInt(value); ok {
				w.dd.Set(n - 1)
			}
			return
		case base + "/group":
			if n, ok := asInt(value); ok {
				w.group = n
			}
		case base + "/groupid":
			if n, ok := asInt(value); ok {
				w.groupID = n
			}
		}
		if key == base+"/group" || key == base+"/groupid" {
			if idx := jv1080.WaveSourceIndex(p.expBoards, w.group, w.groupID); idx >= 0 {
				w.grp.Set(idx)
			}
			// wave names resolve by board number even without a config
			w.dd.SetOptions(jv1080.WaveOptions(w.group, w.groupID))
			p.invalidateSectionMetrics()
		}
	}
}

// toneNumberOf extracts the tone number (1-4) from a tone parameter key
// "patch/temp/tone/N/...".
func toneNumberOf(key string) (int, bool) {
	rest, ok := strings.CutPrefix(key, "patch/temp/tone/")
	if !ok {
		return 0, false
	}
	seg, _, _ := strings.Cut(rest, "/")
	t, err := strconv.Atoi(seg)
	if err != nil || t < 1 || t > 4 {
		return 0, false
	}
	return t, true
}

// asInt converts a device UI value to an int.
func asInt(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int32:
		return int(t), true
	case int64:
		return int(t), true
	case float64:
		return int(t), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		return n, err == nil
	}
	return 0, false
}

// asKnobValue converts a device UI value to the knob value, handling the
// pan string forms ("C", "L13", "R13") in addition to signed ints.
func asKnobValue(v any) int {
	if n, ok := asInt(v); ok {
		return n
	}
	if s, ok := v.(string); ok {
		s := strings.ToUpper(strings.TrimSpace(s))
		switch {
		case s == "C" || s == "CENTER" || s == "":
			return 0
		case len(s) >= 2 && (s[0] == 'L' || s[0] == 'R'):
			n, err := strconv.Atoi(s[1:])
			if err != nil {
				return 0
			}
			if s[0] == 'L' {
				return -n
			}
			return n
		}
	}
	return 0
}
