package gui

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/jv1080"
)

// sent captures the (key, value) pairs passed to send.
type sent struct {
	key   string
	value any
}

func newTestEditor() (*patchEditor, *[]sent) {
	return newTestEditorDocs(nil)
}

func newTestEditorDocs(docs map[string]string) (*patchEditor, *[]sent) {
	var out []sent
	p := newPatchEditor(func(key string, value any) { out = append(out, sent{key, value}) }, docs)
	return p, &out
}

// covered reports whether a parameter key is handled by the editor:
// a knob, the name field, an envelope point or the wave selection.
func covered(p *patchEditor, key string) bool {
	if _, ok := p.knobs[key]; ok {
		return true
	}
	if _, ok := p.toggles[key]; ok {
		return true
	}
	if _, ok := p.dds[key]; ok {
		return true
	}
	if _, ok := p.switches[key]; ok {
		return true
	}
	if key == nameKey {
		return true
	}
	block := key[:strings.LastIndex(key, "/")]
	if e, ok := p.envs[block]; ok {
		name := key[strings.LastIndex(key, "/")+1:]
		if len(name) == 2 && (name[0] == 't' || name[0] == 'l') && name[1] >= '1' && name[1] <= '4' {
			_ = e
			return true
		}
	}
	if t, ok := toneNumberOf(key); ok && p.waves[t] != nil {
		base := "patch/temp/tone/" + string(rune('0'+t))
		if key == base+"/group" || key == base+"/groupid" || key == base+"/number" {
			return true
		}
	}
	return false
}

func TestPatchEditorCoversAllParams(t *testing.T) {
	p, _ := newTestEditor()
	params := jv1080.ListParams()
	if len(params) == 0 {
		t.Fatal("ListParams is empty")
	}
	for _, param := range params {
		if !covered(p, param.Key) {
			t.Errorf("parameter %q (block %q) is not editable on the screen", param.Key, param.Block)
		}
	}
	// all five tabs have sections
	for i, secs := range p.content {
		if len(secs) == 0 {
			t.Errorf("tab %d has no sections", i)
		}
	}
	// the common tab starts with the NAME section, each tone tab with WAVE
	if p.content[0][0].title != "NAME" {
		t.Errorf("common tab first section = %q, want NAME", p.content[0][0].title)
	}
	for tone := 1; tone <= 4; tone++ {
		if p.content[tone][0].title != "WAVE" {
			t.Errorf("tone %d tab first section = %q, want WAVE", tone, p.content[tone][0].title)
		}
	}
	// 4 wave group dropdowns with 6 sources each
	for tone := 1; tone <= 4; tone++ {
		w := p.waves[tone]
		if w == nil || w.grp == nil || len(w.grp.Options) != 6 || len(w.dd.Options) != 255 {
			t.Errorf("tone %d wave selection: grp options = %d, wave options = %d", tone, len(w.grp.Options), len(w.dd.Options))
		}
	}
}

func TestPatchEditorKnobSends(t *testing.T) {
	p, out := newTestEditor()
	key := "patch/temp/common/level"
	k, ok := p.knobs[key]
	if !ok {
		t.Fatalf("no knob for %q", key)
	}
	k.OnChange(77)
	if len(*out) != 1 || (*out)[0].key != key || (*out)[0].value != 77 {
		t.Errorf("send = %v, want [%s 77]", *out, key)
	}
}

func TestPatchEditorApplyParam(t *testing.T) {
	p, _ := newTestEditor()
	p.applyParam("patch/temp/common/level", 100)
	if got := p.knobs["patch/temp/common/level"].Value(); got != 100 {
		t.Errorf("level knob = %d, want 100", got)
	}
	// pan arrives as signed int from the device layer
	p.applyParam("patch/temp/common/pan", -13)
	if got := p.knobs["patch/temp/common/pan"].Value(); got != -13 {
		t.Errorf("pan knob = %d, want -13", got)
	}
	// pan string form
	p.applyParam("patch/temp/common/pan", "R5")
	if got := p.knobs["patch/temp/common/pan"].Value(); got != 5 {
		t.Errorf("pan knob after \"R5\" = %d, want 5", got)
	}
	// name
	p.applyParam(nameKey, "MY PATCH")
	if got := p.name.Text(); got != "MY PATCH" {
		t.Errorf("name = %q, want %q", got, "MY PATCH")
	}
	// envelope point of tone 2 pitch
	p.applyParam("patch/temp/tone/2/pitch/t2", 50)
	env := p.envs["patch/temp/tone/2/pitch"]
	if tv, _ := env.Point(1); tv != 50 {
		t.Errorf("pitch env t2 = %d, want 50", tv)
	}
	p.applyParam("patch/temp/tone/2/pitch/l3", -20)
	if _, lv := env.Point(2); lv != -20 {
		t.Errorf("pitch env l3 = %d, want -20", lv)
	}
	// wave number of tone 1 (device value 1-based)
	p.applyParam("patch/temp/tone/1/number", 42)
	if got := p.waves[1].dd.Value(); got != 41 {
		t.Errorf("wave dropdown = %d, want 41 (number 42)", got)
	}
	// wave group + group id drive the 6-position switch: EXP-C = (2,12) = index 4
	// (wire group ID 12 = SR-JV80-12, configured in XP-C)
	p.SetExpansionBoards(jv1080.ExpansionConfig{jv1080.BankExpC: "SR-JV80-12"})
	p.applyParam("patch/temp/tone/3/group", 2)
	p.applyParam("patch/temp/tone/3/groupid", 12)
	if got := p.waves[3].grp.Value(); got != 4 {
		t.Errorf("wave switch = %d, want 4 (EXP-C)", got)
	}
	if n := len(p.waves[3].dd.Options); n != 255 {
		t.Errorf("wave dropdown options after EXP-C = %d, want 255", n)
	}
}

func TestPatchEditorWaveNamesFromBoardConfig(t *testing.T) {
	// with XP-C configured to the SR-JV80-12, an EXP tone with wire group ID
	// 12 (the board number) shows EXP-C and the board's wave names
	p, _ := newTestEditor()
	p.SetExpansionBoards(jv1080.ExpansionConfig{jv1080.BankExpC: "SR-JV80-12"})
	p.applyParam("patch/temp/tone/1/group", 2)
	p.applyParam("patch/temp/tone/1/groupid", 12) // board no. 12 = SR-JV80-12 in XP-C
	if got := p.waves[1].grp.Value(); got != 4 {
		t.Errorf("wave switch = %d, want 4 (EXP-C)", got)
	}
	opts := p.waves[1].dd.Options
	if len(opts) != 255 || opts[0] != "001 Phrase MENU1" || opts[254] != "255 TR727Quijada" {
		t.Errorf("EXP-C options = %d entries %q..%q, want 255 \"001 Phrase MENU1\"..\"255 TR727Quijada\"", len(opts), opts[0], opts[254])
	}
	// without a board config the switch does not resolve the slot ...
	p2, _ := newTestEditor()
	p2.applyParam("patch/temp/tone/1/group", 2)
	p2.applyParam("patch/temp/tone/1/groupid", 12)
	if got := p2.waves[1].grp.Value(); got != 0 {
		t.Errorf("unconfigured: wave switch = %d, want 0 (untouched)", got)
	}
	// ... but the wave names still resolve by board number
	if opts := p2.waves[1].dd.Options; len(opts) != 255 || opts[0] != "001 Phrase MENU1" {
		t.Errorf("unconfigured EXP options = %d entries starting %q, want 255 starting \"001 Phrase MENU1\"", len(opts), opts[0])
	}
}

// A patch whose four tones are all (group=2, groupid=12) — as the device
// sends them for an XP-C patch with an SR-JV80-12 — must show EXP-C on
// every tone tab.
func TestPatchEditorAllTonesExpC(t *testing.T) {
	patch := jv1080.NewPatch([4]byte{0x03, 0, 0, 0})
	for i := range patch.Tones {
		patch.Tones[i][0x00] = 1
		patch.Tones[i][0x01] = 2  // wave group EXP
		patch.Tones[i][0x02] = 12 // wave group ID 12 = SR-JV80-12 board no.
	}
	p, _ := newTestEditor()
	p.SetExpansionBoards(jv1080.ExpansionConfig{jv1080.BankExpC: "SR-JV80-12"})
	p.loadPatch(patch)
	for tone := 1; tone <= 4; tone++ {
		w := p.waves[tone]
		if got := w.grp.Value(); got != 4 {
			t.Errorf("tone %d: wave switch = %d, want 4 (EXP-C); group/groupID = %d/%d", tone, got, w.group, w.groupID)
		}
		if w.dd.Options[0] != "001 Phrase MENU1" {
			t.Errorf("tone %d: wave options start %q, want SR-JV80-12 names", tone, w.dd.Options[0])
		}
	}
}

func TestPatchEditorWaveSwitchSends(t *testing.T) {
	p, out := newTestEditor()
	p.SetExpansionBoards(jv1080.ExpansionConfig{jv1080.BankExpB: "SR-JV80-04"})
	p.waves[1].grp.OnChange(3) // EXP-B slot -> board no. 4 of SR-JV80-04
	want := []sent{
		{"patch/temp/tone/1/group", 2},
		{"patch/temp/tone/1/groupid", 4},
	}
	if len(*out) != len(want) {
		t.Fatalf("send = %v, want %v", *out, want)
	}
	for i, w := range want {
		if (*out)[i].key != w.key || (*out)[i].value != w.value {
			t.Errorf("send[%d] = %v, want %v", i, (*out)[i], w)
		}
	}
	if p.waves[1].group != 2 || p.waves[1].groupID != 4 {
		t.Errorf("cached group/id = %d/%d, want 2/4", p.waves[1].group, p.waves[1].groupID)
	}
	// INT-B options after switching to index 1
	p.waves[2].grp.OnChange(1)
	if n := len(p.waves[2].dd.Options); n != 193 {
		t.Errorf("INT-B options = %d, want 193", n)
	}
}

func TestPatchEditorToneSwitchToggle(t *testing.T) {
	p, out := newTestEditor()
	// the tone on/off is a toggle, not a knob, on every tone tab
	for tone := 1; tone <= 4; tone++ {
		key := "patch/temp/tone/" + string(rune('0'+tone)) + "/switch"
		if _, ok := p.knobs[key]; ok {
			t.Errorf("tone %d: %q should not be a knob", tone, key)
		}
		tg, ok := p.toggles[key]
		if !ok {
			t.Fatalf("tone %d: no toggle for %q", tone, key)
		}
		if tg.On() {
			t.Errorf("tone %d: toggle initially on, want off", tone)
		}
		if tg.Key != key {
			t.Errorf("tone %d: toggle key = %q, want %q", tone, tg.Key, key)
		}
		// the WAVE section of the tone tab is the one-line wave row
		// (SWITCH toggle + WAVE GRP + WAVE dropdowns) as its first item
		first := p.content[tone][0].items[0]
		if first.kind != itemWave {
			t.Errorf("tone %d: WAVE section first item kind = %d, want itemWave", tone, first.kind)
		}
	}
	// user toggles tone 2 on: a single bool send for its key
	key := "patch/temp/tone/2/switch"
	p.toggles[key].OnChange(true)
	if len(*out) != 1 || (*out)[0].key != key || (*out)[0].value != true {
		t.Errorf("send = %v, want [%s true]", *out, key)
	}
	// device-originated updates drive the toggle (0/1 wire values)
	p.applyParam(key, 1)
	if !p.toggles[key].On() {
		t.Error("applyParam(..., 1): toggle off, want on")
	}
	p.applyParam(key, 0)
	if p.toggles[key].On() {
		t.Error("applyParam(..., 0): toggle on, want off")
	}
}

func TestPatchEditorAllSwitchParamsAreToggles(t *testing.T) {
	p, out := newTestEditor()
	nSwitch := 0
	for _, param := range jv1080.ListParams() {
		if param.Kind != jv1080.KindRaw || param.Min != 0 || param.Max != 1 {
			continue
		}
		nSwitch++
		if _, ok := p.knobs[param.Key]; ok {
			t.Errorf("0/1 param %q is a knob, want a toggle", param.Key)
		}
		tg, ok := p.toggles[param.Key]
		if !ok {
			t.Errorf("0/1 param %q has no toggle", param.Key)
			continue
		}
		if tg.Key != param.Key || tg.Title == "" {
			t.Errorf("toggle %q: key=%q title=%q", param.Key, tg.Key, tg.Title)
		}
	}
	// the known 0/1 params: 8 common + 6 per tone (incl. switch)
	if want := 8 + 4*6; nSwitch != want {
		t.Errorf("0/1 param count = %d, want %d", nSwitch, want)
	}
	// a toggle sends a bool and applyParam drives it
	key := "patch/temp/common/legato"
	p.toggles[key].OnChange(true)
	if len(*out) != 1 || (*out)[0].key != key || (*out)[0].value != true {
		t.Errorf("send = %v, want [%s true]", *out, key)
	}
	p.applyParam(key, 1)
	if !p.toggles[key].On() {
		t.Error("applyParam(legato, 1): toggle off, want on")
	}
	// sections reference toggles with the right item kind
	for _, secs := range p.content {
		for _, sec := range secs {
			for _, it := range sec.items {
				if it.kind == itemToggle {
					if _, ok := p.toggles[it.key]; !ok {
						t.Errorf("section %q references itemToggle %q with no toggle", sec.title, it.key)
					}
				}
			}
		}
	}
}

func TestControlSwitchLabels(t *testing.T) {
	p, _ := newTestEditor()
	want := map[string]struct{ title, on, off string }{
		"patch/temp/common/assign":     {"KEY ASSIGN", "SOLO", "POLY"},
		"patch/temp/common/legato":     {"LEGATO", "ON", "OFF"},
		"patch/temp/common/portamento": {"PORTA SW", "ON", "OFF"},
		"patch/temp/common/portmode":   {"PORTA MODE", "LEGATO", "NORMAL"},
		"patch/temp/common/porttype":   {"PORTA TYPE", "TIME", "RATE"},
		"patch/temp/common/portstart":  {"PORTA START", "NOTE", "PITCH"},
	}
	for key, w := range want {
		tg, ok := p.toggles[key]
		if !ok {
			t.Errorf("no toggle for %q", key)
			continue
		}
		if tg.Title != w.title || tg.OnLabel != w.on || tg.OffLabel != w.off {
			t.Errorf("toggle %q: title=%q on=%q off=%q, want %q/%q/%q",
				key, tg.Title, tg.OnLabel, tg.OffLabel, w.title, w.on, w.off)
		}
	}
	// switches outside the CONTROL section keep the default ON/OFF labels
	tg := p.toggles["patch/temp/tone/1/switch"]
	if tg.OnLabel != "" || tg.OffLabel != "" {
		t.Errorf("tone switch labels = %q/%q, want empty (default ON/OFF)", tg.OnLabel, tg.OffLabel)
	}
}

func TestControlSourceDropdownsAndHoldSwitches(t *testing.T) {
	p, out := newTestEditor()
	// ctrl2src/ctrl3src are dropdowns with the 16 patch control sources (*P)
	for _, key := range []string{"patch/temp/common/ctrl2src", "patch/temp/common/ctrl3src"} {
		if _, ok := p.knobs[key]; ok {
			t.Errorf("%q is still a knob, want a dropdown", key)
		}
		dd, ok := p.dds[key]
		if !ok {
			t.Errorf("no dropdown for %q", key)
			continue
		}
		if len(dd.Options) != 16 || dd.Options[0] != "OFF" || dd.Options[15] != "PLAYMATE" {
			t.Errorf("%q options = %v", key, dd.Options)
		}
		dd.OnChange(9) // BENDER
		last := (*out)[len(*out)-1]
		if last.key != key || last.value != 9 {
			t.Errorf("send = %v, want last entry [%s 9]", *out, key)
		}
		p.applyParam(key, 3) // MODULATION
		if dd.Value() != 3 {
			t.Errorf("%q value after applyParam = %d, want 3", key, dd.Value())
		}
	}
	// efxhold/ctrl1-3hold are 3-position switch knobs with OFF/HOLD/PEAK
	for _, key := range []string{
		"patch/temp/common/efxhold",
		"patch/temp/common/ctrl1hold",
		"patch/temp/common/ctrl2hold",
		"patch/temp/common/ctrl3hold",
	} {
		if _, ok := p.knobs[key]; ok {
			t.Errorf("%q is still a knob, want a switch knob", key)
		}
		sw, ok := p.switches[key]
		if !ok {
			t.Errorf("no switch knob for %q", key)
			continue
		}
		if sw.Positions() != 3 || sw.Labels[0] != "OFF" || sw.Labels[1] != "HOLD" || sw.Labels[2] != "PEAK" {
			t.Errorf("%q labels = %v, want [OFF HOLD PEAK]", key, sw.Labels)
		}
		sw.OnChange(2) // PEAK
		last := (*out)[len(*out)-1]
		if last.key != key || last.value != 2 {
			t.Errorf("send = %v, want last entry [%s 2]", *out, key)
		}
		p.applyParam(key, 1) // HOLD
		if sw.Value() != 1 {
			t.Errorf("%q value after applyParam = %d, want 1", key, sw.Value())
		}
	}
	// the CONTROL section layout: the hold/peak switches on their own line
	// above the line with the two control source dropdowns
	var ctrl section
	for _, sec := range p.content[0] {
		if sec.title == "CONTROL" {
			ctrl = sec
		}
	}
	var switchRow, ddPair *item
	for i, it := range ctrl.items {
		switch it.kind {
		case itemSwitchRow:
			switchRow = &ctrl.items[i]
		case itemDDPair:
			ddPair = &ctrl.items[i]
		}
	}
	if switchRow == nil || ddPair == nil {
		t.Fatalf("CONTROL section missing switch row or dd pair: %+v", ctrl.items)
	}
	if ddPair == nil || len(ddPair.keys) != 2 || ddPair.keys[0] != "patch/temp/common/ctrl2src" || ddPair.keys[1] != "patch/temp/common/ctrl3src" {
		t.Errorf("dd pair keys = %v", ddPair.keys)
	}
	wantHolds := []string{"patch/temp/common/efxhold", "patch/temp/common/ctrl1hold", "patch/temp/common/ctrl2hold", "patch/temp/common/ctrl3hold"}
	if len(switchRow.keys) != len(wantHolds) {
		t.Errorf("switch row keys = %v", switchRow.keys)
	} else {
		for i, k := range wantHolds {
			if switchRow.keys[i] != k {
				t.Errorf("switch row keys = %v, want %v", switchRow.keys, wantHolds)
				break
			}
		}
	}
	// the hold line comes before the source dropdown line
	for i, it := range ctrl.items {
		if it.kind == itemDDPair {
			if i == 0 || ctrl.items[i-1].kind != itemSwitchRow {
				t.Errorf("item before dd pair = %v, want the switch row", ctrl.items[i-1].kind)
			}
		}
	}
}

// TestStructDropdownsWithPictograms pins the STRUCT section: struct12/34 are
// dropdowns with the 10 structure types, each entry carrying its pictogram;
// selecting an entry sends the 0-based type index and applyParam drives the
// dropdown from a device update.
func TestStructDropdownsWithPictograms(t *testing.T) {
	p, out := newTestEditor()
	for _, key := range []string{"patch/temp/common/struct12", "patch/temp/common/struct34"} {
		if _, ok := p.knobs[key]; ok {
			t.Errorf("%q is still a knob, want a dropdown", key)
		}
		dd, ok := p.dds[key]
		if !ok {
			t.Errorf("no dropdown for %q", key)
			continue
		}
		if len(dd.Options) != 10 || dd.Options[0] != "TYPE 1" || dd.Options[9] != "TYPE 10" {
			t.Errorf("%q options = %v, want TYPE 1..TYPE 10", key, dd.Options)
		}
		if len(dd.Pictograms) != len(dd.Options) {
			t.Errorf("%q pictograms = %d, want one per option (%d)", key, len(dd.Pictograms), len(dd.Options))
		}
		dd.OnChange(2) // type 3 -> wire value 2
		last := (*out)[len(*out)-1]
		if last.key != key || last.value != 2 {
			t.Errorf("send = %v, want last entry [%s 2]", *out, key)
		}
		p.applyParam(key, 7) // device reports type 8
		if dd.Value() != 7 {
			t.Errorf("%q value after applyParam = %d, want 7", key, dd.Value())
		}
	}
	// the STRUCT section holds all four controls in one itemStructRow line
	var structSec section
	for _, sec := range p.content[0] {
		if sec.title == "STRUCT" {
			structSec = sec
		}
	}
	if len(structSec.items) != 1 || structSec.items[0].kind != itemStructRow {
		t.Fatalf("STRUCT section items = %+v, want one itemStructRow", structSec.items)
	}
	wantKeys := []string{
		"patch/temp/common/struct12", "patch/temp/common/booster12",
		"patch/temp/common/struct34", "patch/temp/common/booster34",
	}
	gotKeys := structSec.items[0].keys
	if len(gotKeys) != len(wantKeys) {
		t.Fatalf("struct row keys = %v, want %v", gotKeys, wantKeys)
	}
	for i, k := range wantKeys {
		if gotKeys[i] != k {
			t.Errorf("struct row keys = %v, want %v", gotKeys, wantKeys)
			break
		}
	}
}

// TestBoosterKnobsShowDB pins the booster knob readout: wire values 0-3 are
// displayed as 0 / +6 / +12 / +18 dB.
func TestBoosterKnobsShowDB(t *testing.T) {
	p, _ := newTestEditor()
	want := []string{"0", "+6", "+12", "+18"}
	for _, key := range []string{"patch/temp/common/booster12", "patch/temp/common/booster34"} {
		k, ok := p.knobs[key]
		if !ok {
			t.Fatalf("no knob for %q", key)
		}
		for v, w := range want {
			k.Set(v)
			if got := k.Display(); got != w {
				t.Errorf("%q Set(%d).Display() = %q, want %q", key, v, got, w)
			}
		}
	}
}

// TestPatchEditorKnobUnits checks that the knobs carry the unit of their
// parameter (doc/param-units.md) in Knob.Unit, and that EFX PRM knobs get
// the unit of the current EFX type's parameter kind.
func TestPatchEditorKnobUnits(t *testing.T) {
	p, _ := newTestEditor()
	cases := []struct {
		key  string
		unit string
	}{
		{"patch/temp/common/tempo", "bpm"},
		{"patch/temp/common/octave", "oct"},
		{"patch/temp/common/bendup", "st"},
		{"patch/temp/common/booster12", "dB"},
		{"patch/temp/common/hfdamp", "Hz"}, // knob despite its 18 names
		{"patch/temp/tone/1/gain", "dB"},
		{"patch/temp/tone/4/pitch/coarse", "st"},
		{"patch/temp/tone/2/pitch/fine", "cent"},
		{"patch/temp/tone/1/pitch/velsense", "%"},
		{"patch/temp/common/level", ""},
		{"patch/temp/common/pan", ""},
		{"patch/temp/tone/1/tvf/cutoff", ""},
		{"patch/temp/tone/1/keylower", ""}, // note names, no unit
		{"patch/temp/tone/3/keyupper", ""},
		{"patch/temp/tone/1/fxmdepth", ""},   // knob despite 16 names
		{"patch/temp/tone/1/ctrl1/dst1", ""}, // knob despite 19 names
		{"patch/temp/tone/2/ctrl3/dst4", ""},
	}
	// hfdamp renders as a knob (knobWithNames) and shows its names in the
	// readout: 200..8000, BYPASS
	k := p.knobs["patch/temp/common/hfdamp"]
	if k == nil {
		t.Fatal("no knob for hfdamp")
	}
	for v, w := range map[int]string{0: "200", 11: "2500", 17: "BYPASS"} {
		k.Set(v)
		if got := k.Display(); got != w {
			t.Errorf("hfdamp Set(%d).Display() = %q, want %q", v, got, w)
		}
	}
	if _, ok := p.dds["patch/temp/common/hfdamp"]; ok {
		t.Errorf("hfdamp should not be a dropdown anymore")
	}
	// FXM depth and controller destinations render as knobs and show
	// their names in the readout ("6" at 5, "PCH" at 1)
	kfx := p.knobs["patch/temp/tone/1/fxmdepth"]
	if kfx == nil {
		t.Fatal("no knob for fxmdepth")
	}
	kfx.Set(5)
	if got := kfx.Display(); got != "6" {
		t.Errorf("fxmdepth display at 5 = %q, want 6", got)
	}
	kdst := p.knobs["patch/temp/tone/1/ctrl1/dst1"]
	if kdst == nil {
		t.Fatal("no knob for ctrl1/dst1")
	}
	kdst.Set(1)
	if got := kdst.Display(); got != "PCH" {
		t.Errorf("ctrl1/dst1 display at 1 = %q, want PCH", got)
	}
	for _, key := range []string{"patch/temp/tone/1/fxmdepth", "patch/temp/tone/2/ctrl3/dst4"} {
		if _, ok := p.dds[key]; ok {
			t.Errorf("%s should not be a dropdown anymore", key)
		}
	}
	for _, c := range cases {
		k, ok := p.knobs[c.key]
		if !ok {
			t.Fatalf("no knob for %q", c.key)
		}
		if k.Unit != c.unit {
			t.Errorf("%q: knob unit = %q, want %q", c.key, k.Unit, c.unit)
		}
	}
	// EFX PRM knobs: unit follows the current EFX type's parameter kind
	// (type 0 = STEREO-EQ: PRM1 = LOW FREQ enum, PRM2 = LOW GAIN in dB)
	p.applyEFXType(0)
	if k := p.knobs["patch/temp/common/efxprm1"]; k == nil || k.Unit != "" {
		t.Errorf("efxprm1 unit after applyEFXType(0) = %q, want \"\"", k.Unit)
	}
	if k := p.knobs["patch/temp/common/efxprm2"]; k == nil || k.Unit != "dB" {
		t.Errorf("efxprm2 unit after applyEFXType(0) = %q, want dB", k.Unit)
	}
}

func TestPatchEditorEFXTypeDropdown(t *testing.T) {
	p, out := newTestEditor()
	// efxtype is a dropdown, not a knob; the EFX section starts with it
	if _, ok := p.knobs[efxTypeKey]; ok {
		t.Errorf("%q should not be a knob", efxTypeKey)
	}
	dd, ok := p.dds[efxTypeKey]
	if !ok {
		t.Fatalf("no dropdown for %q", efxTypeKey)
	}
	if len(dd.Options) != jv1080.EFXTypeCount {
		t.Errorf("efxtype dropdown options = %d, want %d", len(dd.Options), jv1080.EFXTypeCount)
	}
	// labels use the device display numbering 01-40, the value sent is 0-based
	if dd.Options[0] != "01 STEREO-EQ" || dd.Options[1] != "02 OVERDRIVE" || dd.Options[39] != "40 CHORUS/FLANGER" {
		t.Errorf("options = %q, %q, %q", dd.Options[0], dd.Options[1], dd.Options[39])
	}
	if p.content[0][3].title != "EFX" || p.content[0][3].items[0].kind != itemDD {
		t.Errorf("EFX section first item = %+v, want itemDD", p.content[0][3].items[0])
	}
	// initial labels come from EFX type 0 (STEREO-EQ)
	if got := p.knobs["patch/temp/common/efxprm1"].Title; got != "LOW FREQ" {
		t.Errorf("efxprm1 title initially = %q, want LOW FREQ", got)
	}
	// user selects type 2 (DISTORTION): one send + relabel to DRIVE/LEVEL/...
	dd.OnChange(2)
	if len(*out) != 1 || (*out)[0].key != efxTypeKey || (*out)[0].value != 2 {
		t.Errorf("send = %v, want [%s 2]", *out, efxTypeKey)
	}
	// DRIVE is EFX-Control-Source assignable, so the title carries the
	// manual's asterisk
	if got := p.knobs["patch/temp/common/efxprm1"].Title; got != "*DRIVE" {
		t.Errorf("efxprm1 title after type 2 = %q, want *DRIVE", got)
	}
	// unused PRM slots keep a fallback title but are hidden by showItem
	if got := p.knobs["patch/temp/common/efxprm7"].Title; got != "PRM7" {
		t.Errorf("efxprm7 title after type 2 = %q, want PRM7 (unused)", got)
	}
	if p.showItem(item{kind: itemKnob, key: commonKey("efxprm7")}) {
		t.Error("unused PRM7 knob of DISTORTION should be hidden")
	}
	// used PRM knobs get the type's ranges/formats: PRM5 = AMP TYPE enum 0..3
	amp := p.knobs["patch/temp/common/efxprm5"]
	if amp.Min != 0 || amp.Max != 3 {
		t.Errorf("AMP TYPE knob range = %d..%d, want 0..3", amp.Min, amp.Max)
	}
	amp.Set(2)
	if got := amp.Display(); got != "2-STACK" {
		t.Errorf("AMP TYPE display at 2 = %q, want 2-STACK", got)
	}
	// PRM6 = *PAN: pan knob style with signed UI range
	pan := p.knobs["patch/temp/common/efxprm6"]
	if pan.Style != widget.KnobPan || pan.Min != -64 || pan.Max != 63 || pan.Title != "*PAN" {
		t.Errorf("PAN knob = style %v range %d..%d title %q, want KnobPan -64..63 *PAN", pan.Style, pan.Min, pan.Max, pan.Title)
	}
	pan.Set(-64)
	if got := pan.Display(); got != "L64" {
		t.Errorf("PAN display at -64 = %q, want L64", got)
	}
	// pan knob sends the wire byte (UI+64), not the signed UI value
	pan.OnChange(-64)
	if len(*out) != 2 || (*out)[1].key != commonKey("efxprm6") || (*out)[1].value != 0 {
		t.Errorf("send after pan OnChange(-64) = %v, want [%s 0] (wire L64)", *out, commonKey("efxprm6"))
	}
	// device-originated wire value maps back to the signed UI value
	p.applyParam(commonKey("efxprm6"), 127) // wire R63
	if got := p.knobs[commonKey("efxprm6")].Value(); got != 63 {
		t.Errorf("PAN knob after applyParam(127) = %d, want 63 (R63)", got)
	}
	// device-originated efxtype update drives dropdown + labels
	p.applyParam(efxTypeKey, 24) // GATE-REVERB
	if dd.Value() != 24 {
		t.Errorf("dropdown value after applyParam = %d, want 24", dd.Value())
	}
	if got := p.knobs["patch/temp/common/efxprm1"].Title; got != "TYPE" {
		t.Errorf("efxprm1 title after GATE-REVERB = %q, want TYPE", got)
	}
	// efxprm params remain knobs and take device values
	p.applyParam("patch/temp/common/efxprm3", 99)
	if got := p.knobs["patch/temp/common/efxprm3"].Value(); got != 99 {
		t.Errorf("efxprm3 knob = %d, want 99", got)
	}
}

// TestPatchEditorEFXCtrlSrcDropdowns pins the EFX Control Source 1/2
// parameters as dropdowns with the 11 source names (wire = option index).
func TestPatchEditorEFXCtrlSrcDropdowns(t *testing.T) {
	p, out := newTestEditor()
	for _, key := range []string{commonKey("efxctrl1src"), commonKey("efxctrl2src")} {
		if _, ok := p.knobs[key]; ok {
			t.Errorf("%q should not be a knob", key)
		}
		dd, ok := p.dds[key]
		if !ok {
			t.Fatalf("no dropdown for %q", key)
		}
		if len(dd.Options) != len(jv1080.EFXCtrlSourceNames) {
			t.Errorf("%s options = %d, want %d", key, len(dd.Options), len(jv1080.EFXCtrlSourceNames))
		}
		if dd.Options[0] != "OFF" || dd.Options[10] != "AFTERTOUCH" {
			t.Errorf("%s options = %q..%q, want OFF..AFTERTOUCH", key, dd.Options[0], dd.Options[10])
		}
		// the EFX section's shared line (second line) carries them
		found := false
		for _, sec := range p.content[0] {
			if sec.title != "EFX" {
				continue
			}
			for _, it := range sec.items {
				if it.kind == itemEFXShared {
					found = true
				}
			}
		}
		if !found {
			t.Error("EFX section has no shared-params line item")
		}
		if dd.WidthDp <= 0 {
			t.Errorf("%s dropdown WidthDp = %d, want compact override for the one-line row", key, dd.WidthDp)
		}
		// selecting an option sends the wire value (index); the dropdown
		// value itself is set by its own choose() during layout, device
		// updates set it via applyParam
		dd.OnChange(8) // EXPRESSION
		p.applyParam(key, 3)
		if dd.Value() != 3 {
			t.Errorf("%s dropdown value after applyParam(3) = %d, want 3 (MODULATION)", key, dd.Value())
		}
	}
	if len(*out) != 2 || (*out)[0].value != 8 || (*out)[1].value != 8 {
		t.Errorf("sends = %v, want two CTRL SRC sends of 8", *out)
	}
	// the depth knobs are renamed CTRL1/2 DEPTH (not EFXCTRL1DEPTH)
	if got := p.knobs[commonKey("efxctrl1depth")].Title; got != "CTRL1 DEPTH" {
		t.Errorf("efxctrl1depth title = %q, want CTRL1 DEPTH", got)
	}
	if got := p.knobs[commonKey("efxctrl2depth")].Title; got != "CTRL2 DEPTH" {
		t.Errorf("efxctrl2depth title = %q, want CTRL2 DEPTH", got)
	}
}

// TestPatchEditorSpectrumEQ pins the SPECTRUM EFX (type 4): the curve
// widget shows one fixed-frequency point per band (PRM1-8 = band gains,
// x locked to the band frequency, only y moves), the band knobs are
// labeled with the band frequency instead of BANDx, and the PRM line is
// still shown.
func TestPatchEditorSpectrumEQ(t *testing.T) {
	p, out := newTestEditor()
	p.applyEFXType(efxTypeSpectrum)
	if !p.showItem(item{kind: itemEQ, key: eqKey}) {
		t.Error("SPECTRUM: curve widget should be shown")
	}
	if p.showItem(item{kind: itemEQKnobs, key: eqKey}) {
		t.Error("SPECTRUM: the STEREO-EQ knob line should be hidden")
	}
	if !p.showItem(item{kind: itemEFXPrms, key: efxPrmLineKey}) {
		t.Error("SPECTRUM: the PRM line should be shown")
	}
	// 8 fixed-x points bound to efxprm1..8 at the band frequencies
	if len(p.eqSpec.Points) != 8 {
		t.Fatalf("eqSpec points = %d, want 8", len(p.eqSpec.Points))
	}
	for i, pt := range p.eqSpec.Points {
		if !pt.FixedX || pt.XKey != "" {
			t.Errorf("point %d = %+v, want FixedX with empty XKey", i, pt)
		}
		if pt.YKey != commonKey(fmt.Sprintf("efxprm%d", i+1)) {
			t.Errorf("point %d YKey = %q, want efxprm%d", i, pt.YKey, i+1)
		}
		if pt.XDisp != jv1080.SpectrumBandFreqs[i] {
			t.Errorf("point %d XDisp = %v, want %v", i, pt.XDisp, jv1080.SpectrumBandFreqs[i])
		}
	}
	// band knob titles are the band frequencies
	if got := p.knobs[commonKey("efxprm1")].Title; got != "250" {
		t.Errorf("efxprm1 title = %q, want 250", got)
	}
	if got := p.knobs[commonKey("efxprm8")].Title; got != "8000" {
		t.Errorf("efxprm8 title = %q, want 8000", got)
	}
	// band gains keep the dB range/format
	gk := p.knobs[commonKey("efxprm3")]
	if gk.Min != 0 || gk.Max != 30 {
		t.Errorf("band gain knob range = %d..%d, want 0..30", gk.Min, gk.Max)
	}
	gk.Set(18)
	if got := gk.Display(); got != "+3" {
		t.Errorf("band gain display at 18 = %q, want +3", got)
	}
	// curve -> knob sync (+ send)
	p.eqSpec.OnChange(commonKey("efxprm3"), 22)
	if got := p.knobs[commonKey("efxprm3")].Value(); got != 22 {
		t.Errorf("efxprm3 knob after eqSpec change = %d, want 22", got)
	}
	if n := len(*out); n == 0 || (*out)[n-1].key != commonKey("efxprm3") || (*out)[n-1].value != 22 {
		t.Errorf("send after eqSpec change = %v", *out)
	}
	// device update -> curve point
	p.applyParam(commonKey("efxprm5"), 10)
	if _, y := p.eqSpec.Point(4); y != 10 {
		t.Errorf("eqSpec point 4 y after applyParam = %d, want 10", y)
	}
	// knob -> curve sync
	p.knobs[commonKey("efxprm6")].OnChange(25)
	if _, y := p.eqSpec.Point(5); y != 25 {
		t.Errorf("eqSpec point 5 y after knob change = %d, want 25", y)
	}
}

// TestPatchEditorEFXTwoWaySwitches pins that EFXPRM slots whose spec for
// the current type has exactly two values render as 2-way switches with
// the option names as state labels (and send the wire value 0/1).
func TestPatchEditorEFXTwoWaySwitches(t *testing.T) {
	p, out := newTestEditor()
	// STEREO-EQ PRM1 LOW FREQ: 200/400 -> switch
	p.applyEFXType(efxTypeStereoEQ)
	key := commonKey("efxprm1")
	if !p.efxSlotIsSwitch(key) {
		t.Fatal("STEREO-EQ PRM1 should be a 2-way switch")
	}
	sw := p.efxPrmSw[key]
	if sw.Title != "LOW FREQ" || sw.OffLabel != "200" || sw.OnLabel != "400" {
		t.Errorf("LOW FREQ switch = title %q off %q on %q, want LOW FREQ 200 400", sw.Title, sw.OffLabel, sw.OnLabel)
	}
	sw.OnChange(true)
	if n := len(*out); n == 0 || (*out)[n-1].key != key || (*out)[n-1].value != 1 {
		t.Errorf("send after switch on = %v, want [%s 1]", *out, key)
	}
	p.applyParam(key, 0)
	if sw.On() {
		t.Error("switch still on after applyParam(0)")
	}
	// OVERDRIVE PRM1 DRIVE is raw 0-127 -> knob, not a switch
	p.applyEFXType(1)
	if p.efxSlotIsSwitch(key) {
		t.Error("OVERDRIVE PRM1 DRIVE should not be a switch")
	}
	if got := p.knobs[key].Title; got != "*DRIVE" {
		t.Errorf("OVERDRIVE PRM1 knob title = %q, want *DRIVE", got)
	}
	// STEREO-DELAY PRM1 MODE: NORMAL/CROSS -> switch
	p.applyEFXType(16)
	if !p.efxSlotIsSwitch(key) {
		t.Fatal("STEREO-DELAY PRM1 should be a 2-way switch")
	}
	sw = p.efxPrmSw[key]
	if sw.OffLabel != "NORMAL" || sw.OnLabel != "CROSS" || sw.Title != "MODE" {
		t.Errorf("MODE switch = %q %q/%q, want MODE NORMAL/CROSS", sw.Title, sw.OffLabel, sw.OnLabel)
	}
}

// TestPatchEditorEFXEnumDropdowns pins that an EFXPRM slot whose enum for
// the current EFX type has more than two options renders as a dropdown when
// the options do not fit a knob readout (>5 chars) or exceed 6 entries, and
// stays a knob otherwise (slots named in efxSlotKnobNames always stay
// knobs, issue #45); the widget sends the wire value (option index)
// and mirrors into the knob and the EQ curve widget.
func TestPatchEditorEFXEnumDropdowns(t *testing.T) {
	p, out := newTestEditor()
	// issue #45: STEREO-EQ PRM5 P1 FREQ / PRM8 P2 FREQ: 17 frequency
	// options -> knobs with the frequency name in the readout; the knob
	// sends the wire value (option index) and mirrors into the EQ curve
	p.applyEFXType(efxTypeStereoEQ)
	key := commonKey("efxprm5")
	if p.efxSlotIsDropdown(key) || p.efxSlotIsSwitch(key) {
		t.Fatal("STEREO-EQ PRM5 P1 FREQ should be a knob (issue #45)")
	}
	k := p.knobs[key]
	if k.Title != "P1 FREQ" {
		t.Errorf("P1 FREQ knob title = %q, want P1 FREQ", k.Title)
	}
	k.OnChange(10)
	if n := len(*out); n == 0 || (*out)[n-1].key != key || (*out)[n-1].value != 10 {
		t.Errorf("send after knob change = %v, want [%s 10]", *out, key)
	}
	if x, _ := p.eq.Point(1); x != 10 {
		t.Errorf("eq P1 x after knob change = %d, want 10", x)
	}
	p.applyParam(key, 12)
	if got := k.Display(); got != "3150" {
		t.Errorf("P1 FREQ knob after applyParam(12) = %q, want 3150", got)
	}
	if x, _ := p.eq.Point(1); x != 12 {
		t.Errorf("eq P1 x after applyParam(12) = %d, want 12", x)
	}
	if key = commonKey("efxprm8"); p.efxSlotIsDropdown(key) {
		t.Error("STEREO-EQ PRM8 P2 FREQ should be a knob (issue #45)")
	}
	// OVERDRIVE PRM5 AMP TYPE: 4 options but "BUILT-IN" is 8 chars -> dropdown
	p.applyEFXType(1)
	key = commonKey("efxprm5")
	if !p.efxSlotIsDropdown(key) {
		t.Fatal("OVERDRIVE PRM5 AMP TYPE should be a dropdown (BUILT-IN > 5 chars)")
	}
	if dd := p.efxPrmDD[key]; dd.Title != "AMP TYPE" || len(dd.Options) != 4 {
		t.Errorf("AMP TYPE dropdown = title %q %d options, want AMP TYPE 4 options", dd.Title, len(dd.Options))
	}
	// SPECTRUM PRM9 WIDTH: 5 options "1".."5" -> knob, not a dropdown
	p.applyEFXType(efxTypeSpectrum)
	key = commonKey("efxprm9")
	if p.efxSlotIsDropdown(key) || p.efxSlotIsSwitch(key) {
		t.Error("SPECTRUM PRM9 WIDTH should stay a knob (5 short options)")
	}
	if got := p.knobs[key].Title; got != "WIDTH" {
		t.Errorf("WIDTH knob title = %q, want WIDTH", got)
	}
	// issue #45: the acceleration and HF damp slots stay knobs despite
	// their >6 options — the readout shows the option name
	p.applyEFXType(20) // TIME-CONTROL-DELAY: PRM2 ACCEL, PRM5 HF DAMP
	accel := commonKey("efxprm2")
	if p.efxSlotIsDropdown(accel) || p.efxSlotIsSwitch(accel) {
		t.Error("TIME-CONTROL-DELAY PRM2 ACCEL should be a knob (issue #45)")
	}
	p.applyParam(accel, 15)
	if got := p.knobs[accel].Display(); got != "15" {
		t.Errorf("ACCEL knob display at 15 = %q, want 15", got)
	}
	hfdamp := commonKey("efxprm5")
	if p.efxSlotIsDropdown(hfdamp) {
		t.Error("TIME-CONTROL-DELAY PRM5 HF DAMP should be a knob (issue #45)")
	}
	p.applyParam(hfdamp, 17)
	if got := p.knobs[hfdamp].Display(); got != "BYPASS" {
		t.Errorf("HF DAMP knob display at 17 = %q, want BYPASS", got)
	}
	p.applyEFXType(7) // ROTARY: PRM3 LOW ACCL, PRM7 HI ACCL
	for _, k := range []string{commonKey("efxprm3"), commonKey("efxprm7")} {
		if p.efxSlotIsDropdown(k) {
			t.Errorf("ROTARY %s (LOW/HI ACCL) should be a knob (issue #45)", k)
		}
	}
	p.applyEFXType(10) // HEXA-CHORUS: PRM4 DLY DEV, PRM6 PAN DEV
	for _, k := range []string{commonKey("efxprm4"), commonKey("efxprm6")} {
		if p.efxSlotIsDropdown(k) {
			t.Errorf("HEXA-CHORUS %s (DLY/PAN DEV) should be a knob (issue #45)", k)
		}
	}
	p.applyParam(commonKey("efxprm4"), 20)
	if got := p.knobs[commonKey("efxprm4")].Display(); got != "20" {
		t.Errorf("DLY DEV knob display at 20 = %q, want 20", got)
	}
}

// TestPatchEditorValueNames pins that parameters with known value names
// show names instead of numbers: names of at most 5 chars in lists of at
// most 6 entries stay on the knob as its readout format, everything else
// becomes a dropdown, two-valued params become 2-way switches with the
// names as state labels.
func TestPatchEditorValueNames(t *testing.T) {
	// knob readout fits up to 5 chars per name ...
	if !namesFitKnob([]string{"OFF", "LPF", "PKG"}) || !namesFitKnob([]string{"OFF", "CLOCK", "TAP"}) || namesFitKnob([]string{"OFF", "NORMAL"}) {
		t.Errorf("namesFitKnob broken (limit is 5 chars)")
	}
	// ... but more than 6 entries always force a dropdown
	if namesUseDropdown([]string{"1", "2", "3", "4", "5", "6"}) || !namesUseDropdown([]string{"1", "2", "3", "4", "5", "6", "7"}) || !namesUseDropdown([]string{"OFF", "NORMAL"}) {
		t.Errorf("namesUseDropdown broken (>6 entries or >5 chars -> dropdown)")
	}
	p, out := newTestEditor()
	// 8-entry LFO wave list -> knob with name readout (issue #45:
	// knobWithNames), SAW at 2
	wk := p.knobs["patch/temp/tone/1/lfo1/wave"]
	if wk == nil {
		t.Fatal("lfo1 wave should be a knob (knobWithNames, issue #45)")
	}
	if _, ok := p.dds["patch/temp/tone/1/lfo1/wave"]; ok {
		t.Error("lfo1 wave should not be a dropdown anymore (issue #45)")
	}
	wk.Set(2)
	if got := wk.Display(); got != "SAW" {
		t.Errorf("lfo1 wave display at 2 = %q, want SAW", got)
	}
	wk.OnChange(2)
	if n := len(*out); n == 0 || (*out)[n-1].key != "patch/temp/tone/1/lfo1/wave" || (*out)[n-1].value != 2 {
		t.Errorf("lfo1 wave send = %v, want value 2", *out)
	}
	p.applyParam("patch/temp/tone/1/lfo1/wave", 2)
	if got := wk.Display(); got != "SAW" {
		t.Errorf("lfo1 wave knob after applyParam(2) = %q, want SAW", got)
	}
	// issue #45: further knobWithNames additions — lfo2 wave, TVA bias
	// point (note names) and envelope curve, TVF velocity curve
	for _, key := range []string{
		"patch/temp/tone/1/lfo2/wave",
		"patch/temp/tone/1/tva/biaspoint",
		"patch/temp/tone/1/tva/envcurve",
		"patch/temp/tone/1/tvf/velcurve",
	} {
		if p.knobs[key] == nil {
			t.Errorf("%s should be a knob (knobWithNames, issue #45)", key)
		}
		if _, ok := p.dds[key]; ok {
			t.Errorf("%s should not be a dropdown anymore (issue #45)", key)
		}
	}
	bp := p.knobs["patch/temp/tone/1/tva/biaspoint"]
	bp.Set(60)
	if got := bp.Display(); got != "C4" {
		t.Errorf("biaspoint display at 60 = %q, want C4", got)
	}
	ec := p.knobs["patch/temp/tone/1/tva/envcurve"]
	ec.Set(6)
	if got := ec.Display(); got != "7" {
		t.Errorf("envcurve display at 6 = %q, want 7", got)
	}
	// issue #45: chorus output routing -> knob; "MIX+REV" (7 chars) shrinks
	// in the readout
	co := p.knobs["patch/temp/common/chorusout"]
	if co == nil {
		t.Fatal("chorusout should be a knob (knobWithNames, issue #45)")
	}
	if _, ok := p.dds["patch/temp/common/chorusout"]; ok {
		t.Error("chorusout should not be a dropdown anymore (issue #45)")
	}
	co.Set(2)
	if got := co.Display(); got != "MIX+REV" {
		t.Errorf("chorusout display at 2 = %q, want MIX+REV", got)
	}
	// short names in a short list -> knob with name readout: LFO1 SYNC, CLOCK at 1
	sk := p.knobs["patch/temp/tone/1/lfo1/sync"]
	if sk == nil {
		t.Fatal("lfo1 sync should be a knob (3 names, <=5 chars)")
	}
	sk.Set(1)
	if got := sk.Display(); got != "CLOCK" {
		t.Errorf("lfo1 sync display at 1 = %q, want CLOCK", got)
	}
	// TVF FILTERTYPE: knob, PKG at 4
	fk := p.knobs["patch/temp/tone/1/tvf/filtertype"]
	fk.Set(4)
	if got := fk.Display(); got != "PKG" {
		t.Errorf("filtertype display at 4 = %q, want PKG", got)
	}
	// key range: 128 note names, but rendered as a knob (knobWithNames),
	// C4 at 60
	kk := p.knobs["patch/temp/tone/1/keylower"]
	if kk == nil {
		t.Fatal("keylower should be a knob (knobWithNames), not a dropdown")
	}
	kk.Set(60)
	if got := kk.Display(); got != "C4" {
		t.Errorf("keylower display at 60 = %q, want C4", got)
	}
	if _, ok := p.dds["patch/temp/tone/1/keylower"]; ok {
		t.Error("keylower should not be a dropdown anymore")
	}
	// long names -> dropdown: tone delay mode, reverb type
	if _, ok := p.dds["patch/temp/tone/1/delaymode"]; !ok {
		t.Error("delaymode should be a dropdown")
	}
	if _, ok := p.dds["patch/temp/common/reverbtype"]; !ok {
		t.Error("reverbtype should be a dropdown")
	}
	dd := p.dds["patch/temp/common/reverbtype"]
	if len(dd.Options) != 8 || dd.Options[7] != "PAN-DLY" {
		t.Errorf("reverbtype options = %v", dd.Options)
	}
	dd.OnChange(5)
	if n := len(*out); n == 0 || (*out)[n-1].value != 5 {
		t.Errorf("reverbtype send = %v, want value 5", *out)
	}
	p.applyParam("patch/temp/common/reverbtype", 2)
	if dd.Value() != 2 {
		t.Errorf("reverbtype dropdown after applyParam(2) = %d", dd.Value())
	}
	// two-valued -> 2-way switch with name labels: priority LAST/LOUDEST
	tg := p.toggles["patch/temp/common/priority"]
	if tg == nil {
		t.Fatal("priority should be a 2-way switch")
	}
	if tg.OffLabel != "LAST" || tg.OnLabel != "LOUDEST" {
		t.Errorf("priority labels = %q/%q, want LAST/LOUDEST", tg.OffLabel, tg.OnLabel)
	}
	// lfo keytrig (declared 0-127, two names) -> switch too
	if p.toggles["patch/temp/tone/1/lfo1/keytrig"] == nil {
		t.Error("lfo1 keytrig should be a 2-way switch")
	}
}

// TestStripSectionPrefix pins the section-name stripping of widget titles
// (EFXOUT -> OUT etc.) and that it is applied to the built sections.
func TestStripSectionPrefix(t *testing.T) {
	cases := []struct{ sec, title, want string }{
		{"EFX", "EFXOUT", "OUT"},
		{"EFX", "EFXLEVEL", "LEVEL"},
		{"CHORUS", "CHORUSLEVEL", "LEVEL"},
		{"REVERB", "REVERBTYPE", "TYPE"},
		{"LFO 1", "LFO1 RATE", "RATE"},
		{"PITCH", "PITCH COARSE", "COARSE"},
		{"EFX", "LEVEL", "LEVEL"},  // no section prefix
		{"EFX", "EFX", "EFX"},      // title == section name: unchanged
		{"CONTROL", "KEY ASSIGN", "KEY ASSIGN"},
	}
	for _, c := range cases {
		if got := stripSectionPrefix(c.sec, c.title); got != c.want {
			t.Errorf("stripSectionPrefix(%q, %q) = %q, want %q", c.sec, c.title, got, c.want)
		}
	}
	// applied to the built sections: LFO 1 section knob RATE, PITCH COARSE
	p, _ := newTestEditor()
	if got := p.knobs["patch/temp/tone/1/lfo1/rate"].Title; got != "RATE" {
		t.Errorf("tone/1/lfo1/rate title = %q, want RATE", got)
	}
	if got := p.knobs["patch/temp/tone/1/pitch/coarse"].Title; got != "COARSE" {
		t.Errorf("tone/1/pitch/coarse title = %q, want COARSE", got)
	}
	if got := p.knobs["patch/temp/common/choruslevel"].Title; got != "LEVEL" {
		t.Errorf("choruslevel title = %q, want LEVEL", got)
	}
	// the EFX type dropdown in the EFX section: EFX TYPE -> TYPE
	if got := p.dds[efxTypeKey].Title; got != "TYPE" {
		t.Errorf("efxtype dropdown title = %q, want TYPE", got)
	}
}

// TestPatchEditorEFXCtrlTargetLabels pins the static ctrl-target labels of
// the shared EFX line: <param1> - CTRL1 SRC - CTRL1 DEPTH - <param2> -
// CTRL2 SRC - CTRL2 DEPTH, with <paramN> from the guide's ctrl-src table.
func TestPatchEditorEFXCtrlTargetLabels(t *testing.T) {
	p, _ := newTestEditor()
	// default type 0 (STEREO-EQ): CTRL1 -> LEVEL, CTRL2 -> none
	if p.ctrl1Label != "LEVEL" || p.ctrl2Label != "-" {
		t.Errorf("STEREO-EQ labels = %q/%q, want LEVEL/-", p.ctrl1Label, p.ctrl2Label)
	}
	p.applyEFXType(1) // OVERDRIVE: Drive, Pan
	if p.ctrl1Label != "DRIVE" || p.ctrl2Label != "PAN" {
		t.Errorf("OVERDRIVE labels = %q/%q, want DRIVE/PAN", p.ctrl1Label, p.ctrl2Label)
	}
	p.applyEFXType(6) // AUTO-WAH: Rate, Manual
	if p.ctrl1Label != "RATE" || p.ctrl2Label != "MANUAL" {
		t.Errorf("AUTO-WAH labels = %q/%q, want RATE/MANUAL", p.ctrl1Label, p.ctrl2Label)
	}
	p.applyEFXType(34) // CHORUS->DELAY: CHO BAL, DELAY BAL
	if p.ctrl1Label != "CHO BAL" || p.ctrl2Label != "DELAY BAL" {
		t.Errorf("CHORUS->DELAY labels = %q/%q, want CHO BAL/DELAY BAL", p.ctrl1Label, p.ctrl2Label)
	}
	// device-originated type changes update the labels too
	p.applyParam(efxTypeKey, 21) // 2VOICE-PITCH-SHIFTER: COARSE A, COARSE B
	if p.ctrl1Label != "COARSE A" || p.ctrl2Label != "COARSE B" {
		t.Errorf("2VOICE labels = %q/%q, want COARSE A/COARSE B", p.ctrl1Label, p.ctrl2Label)
	}
}

// TestPatchEditorEQSection pins the EFX section structure for STEREO-EQ:
// after the EFX type dropdown comes the EQ curve widget and its knob line,
// the curve is bound to the efxprm keys with a log frequency axis, and the
// EQ items are shown only for EFX type STEREO-EQ while the generic PRM
// knobs are shown for every other type.
func TestPatchEditorEQSection(t *testing.T) {
	p, _ := newTestEditor()
	var efx *section
	for i := range p.content[0] {
		if p.content[0][i].title == "EFX" {
			efx = &p.content[0][i]
		}
	}
	if efx == nil {
		t.Fatal("common tab has no EFX section")
	}
	if efx.items[0].kind != itemDD || efx.items[0].key != efxTypeKey {
		t.Errorf("EFX items[0] = %+v, want itemDD %s", efx.items[0], efxTypeKey)
	}
	if efx.items[1].kind != itemEQ || efx.items[2].kind != itemEQKnobs {
		t.Errorf("EFX items[1..2] = %+v, %+v, want itemEQ, itemEQKnobs", efx.items[1], efx.items[2])
	}
	// items[3] is the one-line row of all effect-specific EFXPRM knobs;
	// items[4] is the second line: one row with all EFX params every
	// effect has (knobs + CTRL SRC dropdowns)
	if efx.items[3].kind != itemEFXPrms || efx.items[3].key != efxPrmLineKey {
		t.Errorf("EFX items[3] = %+v, want itemEFXPrms %s", efx.items[3], efxPrmLineKey)
	}
	if len(efx.items) != 5 || efx.items[4].kind != itemEFXShared || efx.items[4].key != efxSharedLineKey {
		t.Errorf("EFX items[4] = %+v (len %d), want itemEFXShared %s as the last item", efx.items[4], len(efx.items), efxSharedLineKey)
	}
	// the shared line binds every shared param (knob, dropdown or switch)
	for _, n := range efxSharedNames {
		key := commonKey(n)
		if _, ok := p.knobs[key]; !ok {
			if _, ok := p.dds[key]; !ok {
				if _, ok := p.switches[key]; !ok {
					t.Errorf("shared EFX param %q has no widget", key)
				}
			}
		}
	}
	// EFXOUT is a 3-position switch knob with MIX/OUT1/OUT2, titled OUT
	out := p.switches[commonKey("efxout")]
	if out == nil {
		t.Fatal("efxout should be a switch knob")
	}
	if out.Title != "OUT" || len(out.Labels) != 3 || out.Labels[0] != "MIX" || out.Labels[2] != "OUT2" {
		t.Errorf("efxout switch = title %q labels %v, want OUT [MIX OUT1 OUT2]", out.Title, out.Labels)
	}
	out.OnChange(2)
	// the shared EFX params carry the stripped titles (EFXLEVEL -> LEVEL)
	if got := p.knobs[commonKey("efxlevel")].Title; got != "LEVEL" {
		t.Errorf("efxlevel title = %q, want LEVEL", got)
	}
	if got := p.knobs[commonKey("efxchorus")].Title; got != "CHORUS" {
		t.Errorf("efxchorus title = %q, want CHORUS", got)
	}
	// the curve widget and its key bindings
	if p.eq == nil {
		t.Fatal("no EQ curve widget")
	}
	want := []struct{ name, x, y, q string }{
		{"LOW", "patch/temp/common/efxprm1", "patch/temp/common/efxprm2", ""},
		{"P1", "patch/temp/common/efxprm5", "patch/temp/common/efxprm7", "patch/temp/common/efxprm6"},
		{"P2", "patch/temp/common/efxprm8", "patch/temp/common/efxprm10", "patch/temp/common/efxprm9"},
		{"HIGH", "patch/temp/common/efxprm3", "patch/temp/common/efxprm4", ""},
	}
	if len(p.eq.Points) != len(want) {
		t.Fatalf("eq points = %d, want %d", len(p.eq.Points), len(want))
	}
	for i, w := range want {
		pt := p.eq.Points[i]
		if pt.Name != w.name || pt.XKey != w.x || pt.YKey != w.y || pt.QKey != w.q {
			t.Errorf("eq point %d = %+v, want %+v", i, pt, w)
		}
	}
	if !p.eq.LogX || p.eq.DispMin != 200 || p.eq.DispMax != 8000 {
		t.Errorf("eq axis: LogX=%v disp=%v..%v, want true 200..8000 Hz", p.eq.LogX, p.eq.DispMin, p.eq.DispMax)
	}
	if p.eq.YZero != jv1080.EQGainZero || p.eq.YMax != jv1080.EQGainWireMax {
		t.Errorf("eq y: zero=%d max=%d, want %d/%d (0 dB at 15 of 0..30)", p.eq.YZero, p.eq.YMax, jv1080.EQGainZero, jv1080.EQGainWireMax)
	}
	if p.eq.QMin != 0 || p.eq.QMax != len(jv1080.EQQFactors)-1 {
		t.Errorf("eq q range = %d..%d, want 0..%d", p.eq.QMin, p.eq.QMax, len(jv1080.EQQFactors)-1)
	}
	// each curve point snaps to the discrete STEREO-EQ frequency ticks
	if len(p.eq.Points[0].XTicks) != 2 || len(p.eq.Points[1].XTicks) != 17 || len(p.eq.Points[3].XTicks) != 2 {
		t.Errorf("eq XTicks lens = %d/%d/%d/%d, want 2/17/17/2",
			len(p.eq.Points[0].XTicks), len(p.eq.Points[1].XTicks), len(p.eq.Points[2].XTicks), len(p.eq.Points[3].XTicks))
	}
	// STEREO-EQ knobs have discrete wire ranges and displayed units
	gk := p.knobs[commonKey("efxprm2")] // LOW GAIN
	if gk.Min != 0 || gk.Max != 30 {
		t.Errorf("gain knob range = %d..%d, want 0..30", gk.Min, gk.Max)
	}
	gk.Set(18)
	if got := gk.Display(); got != "+3" {
		t.Errorf("gain knob display at 18 = %q, want \"+3\" dB", got)
	}
	gk.Set(15)
	if got := gk.Display(); got != "0" {
		t.Errorf("gain knob display at 15 = %q, want \"0\" dB", got)
	}
	qk := p.knobs[commonKey("efxprm6")] // P1 Q
	if qk.Min != 0 || qk.Max != 4 {
		t.Errorf("Q knob range = %d..%d, want 0..4", qk.Min, qk.Max)
	}
	qk.Set(4)
	if got := qk.Display(); got != "9.0" {
		t.Errorf("Q knob display at 4 = %q, want \"9.0\"", got)
	}
	fk := p.knobs[commonKey("efxprm5")] // P1 FREQ
	if fk.Min != 0 || fk.Max != 16 {
		t.Errorf("peaking freq knob range = %d..%d, want 0..16", fk.Min, fk.Max)
	}
	fk.Set(8)
	if got := fk.Display(); got != "1250" {
		t.Errorf("freq knob display at 8 = %q, want \"1250\" Hz", got)
	}
	// switching to another EFX type applies that type's specs: DISTORTION
	// PRM2 = LEVEL (raw 0-127), PRM5 = AMP TYPE (enum 0..3)
	p.applyEFXType(2)
	if gk.Max != 127 || gk.Min != 0 {
		t.Errorf("after type 2: LEVEL knob = %d..%d, want 0..127", gk.Min, gk.Max)
	}
	gk.Set(42)
	if got := gk.Display(); got != "42" {
		t.Errorf("LEVEL display at 42 = %q, want \"42\"", got)
	}
	if fk.Max != 3 || fk.Min != 0 {
		t.Errorf("after type 2: AMP TYPE knob = %d..%d, want 0..3", fk.Min, fk.Max)
	}
	fk.Set(1)
	if got := fk.Display(); got != "BUILT-IN" {
		t.Errorf("AMP TYPE display at 1 = %q, want BUILT-IN", got)
	}
	p.applyEFXType(efxTypeStereoEQ)
	// the EQ knob line order: LOW, P1, P2, HIGH, LEVEL
	wantOrder := []string{"efxprm1", "efxprm2", "efxprm5", "efxprm6", "efxprm7", "efxprm8", "efxprm9", "efxprm10", "efxprm3", "efxprm4", "efxprm11"}
	if strings.Join(eqPrmOrder, ",") != strings.Join(wantOrder, ",") {
		t.Errorf("eqPrmOrder = %v, want %v", eqPrmOrder, wantOrder)
	}
	// visibility gating: default EFX type is 0 (STEREO-EQ)
	eqItem := item{kind: itemEQ, key: eqKey}
	eqKnobItem := item{kind: itemEQKnobs, key: eqKey}
	prmLine := item{kind: itemEFXPrms, key: efxPrmLineKey}
	prmKnob := item{kind: itemKnob, key: commonKey("efxprm1")}
	if !p.showItem(eqItem) || !p.showItem(eqKnobItem) || p.showItem(prmLine) || p.showItem(prmKnob) {
		t.Errorf("STEREO-EQ: showItem = eq %v, eqKnobs %v, prmLine %v, prmKnob %v, want true, true, false, false",
			p.showItem(eqItem), p.showItem(eqKnobItem), p.showItem(prmLine), p.showItem(prmKnob))
	}
	p.applyEFXType(2) // DISTORTION
	if p.showItem(eqItem) || p.showItem(eqKnobItem) || !p.showItem(prmLine) || !p.showItem(prmKnob) {
		t.Errorf("type 2: showItem = eq %v, eqKnobs %v, prmLine %v, prmKnob %v, want false, false, true, true",
			p.showItem(eqItem), p.showItem(eqKnobItem), p.showItem(prmLine), p.showItem(prmKnob))
	}
	// non-EFX items are always shown
	p.applyEFXType(efxTypeStereoEQ)
	if !p.showItem(item{kind: itemKnob, key: commonKey("level")}) {
		t.Error("showItem(level knob) = false, want true")
	}
}

// TestPatchEditorEQSync pins the two-way sync between the EQ curve widget
// and the efxprm knobs: knob -> curve, curve -> knob, device -> both, and
// that every change is sent to the device exactly once.
func TestPatchEditorEQSync(t *testing.T) {
	p, out := newTestEditor()
	// knob -> curve widget (+ send); P1 FREQ wire range is 0-16
	p.knobs[commonKey("efxprm5")].OnChange(10)
	if x, _ := p.eq.Point(1); x != 10 {
		t.Errorf("eq P1 x after knob change = %d, want 10", x)
	}
	if len(*out) != 1 || (*out)[0].key != commonKey("efxprm5") || (*out)[0].value != 10 {
		t.Errorf("send = %v, want [%s 10]", *out, commonKey("efxprm5"))
	}
	// curve widget -> knob (+ send)
	p.eq.OnChange(commonKey("efxprm7"), 30) // P1 GAIN
	if got := p.knobs[commonKey("efxprm7")].Value(); got != 30 {
		t.Errorf("efxprm7 knob after curve change = %d, want 30", got)
	}
	if len(*out) != 2 || (*out)[1].key != commonKey("efxprm7") || (*out)[1].value != 30 {
		t.Errorf("send = %v, want [... %s 30]", *out, commonKey("efxprm7"))
	}
	// device-originated update -> both widgets, no send
	p.applyParam(commonKey("efxprm8"), 12) // P2 FREQ
	if x, _ := p.eq.Point(2); x != 12 {
		t.Errorf("eq P2 x after applyParam = %d, want 12", x)
	}
	if got := p.knobs[commonKey("efxprm8")].Value(); got != 12 {
		t.Errorf("efxprm8 knob after applyParam = %d, want 12", got)
	}
	if len(*out) != 2 {
		t.Errorf("applyParam sent %d updates, want 0 (now %d)", len(*out)-2, len(*out))
	}
	// Q parameter drives the curve steepness and has a knob (wire range 0-4)
	p.applyParam(commonKey("efxprm6"), 2) // P1 Q
	if q := p.eq.Q(1); q != 2 {
		t.Errorf("eq P1 q after applyParam = %d, want 2", q)
	}
	if got := p.knobs[commonKey("efxprm6")].Value(); got != 2 {
		t.Errorf("efxprm6 knob after applyParam = %d, want 2", got)
	}
	// curve Q change -> knob (Q wire range 0-4)
	p.eq.OnChange(commonKey("efxprm9"), 3) // P2 Q
	if got := p.knobs[commonKey("efxprm9")].Value(); got != 3 {
		t.Errorf("efxprm9 knob after curve Q change = %d, want 3", got)
	}
	// loadPatch applies the whole patch to both widget kinds (clamped to
	// the discrete STEREO-EQ ranges)
	patch := jv1080.NewPatch(jv1080.TemporaryPatchArea())
	patch.Common[0x0C+5] = 8 // efxprm5 (P1 FREQ) at patch common offset 0x0C+5 -> 1250 Hz
	p.loadPatch(patch)
	if x, _ := p.eq.Point(1); x != 8 {
		t.Errorf("eq P1 x after loadPatch = %d, want 8", x)
	}
	if got := p.knobs[commonKey("efxprm5")].Value(); got != 8 {
		t.Errorf("efxprm5 knob after loadPatch = %d, want 8", got)
	}
	// the curve snaps the loaded freq to its tick position on the axis
	wantNX := math.Log(1250.0/200.0) / math.Log(8000.0/200.0)
	if got := p.eq.NormX(1); math.Abs(got-wantNX) > 1e-9 {
		t.Errorf("eq P1 axis pos = %v, want %v (1250 Hz tick)", got, wantNX)
	}
	// layout smoke for both EFX type states (EQ line vs. generic PRM knobs)
	th := widget.DefaultTheme()
	layoutTab := func() {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Exact(image.Pt(780, 40000)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		p.tabs.Select(0)
		if d := p.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
			t.Errorf("layout dims = %v", d.Size)
		}
	}
	p.applyEFXType(efxTypeStereoEQ)
	layoutTab()
	p.applyEFXType(2)
	layoutTab()
}

// isEnvPointKey reports whether key is a tN/lN envelope point of base.
func isEnvPointKey(key, base string) bool {
	if !strings.HasPrefix(key, base+"/") {
		return false
	}
	name := key[len(base)+1:]
	return len(name) == 2 && (name[0] == 't' || name[0] == 'l') && name[1] >= '1' && name[1] <= '4'
}

func TestPatchEditorEnvelopeKnobSync(t *testing.T) {
	p, out := newTestEditor()
	base := "patch/temp/tone/1/pitch"
	env := p.envs[base]
	if env == nil {
		t.Fatal("no pitch envelope for tone 1")
	}
	// 8 knobs exist for the same parameters, in the rows under the envelope
	sec := p.content[1]
	var foundEnv bool
	var knobItems int
	for _, s := range sec {
		for _, it := range s.items {
			if it.kind == itemEnv && it.key == base {
				foundEnv = true
			}
			if it.kind == itemKnob && isEnvPointKey(it.key, base) {
				knobItems++
			}
		}
	}
	if !foundEnv || knobItems != 8 {
		t.Errorf("pitch section: env item = %v, env knob items = %d, want true/8", foundEnv, knobItems)
	}
	// knob -> envelope: changing the T2 knob moves envelope point 1 and sends
	k := p.knobs[base+"/t2"]
	if k == nil {
		t.Fatal("no knob for t2")
	}
	k.OnChange(90)
	if tv, _ := env.Point(1); tv != 90 {
		t.Errorf("env t2 after knob change = %d, want 90", tv)
	}
	if len(*out) != 1 || (*out)[0].key != base+"/t2" || (*out)[0].value != 90 {
		t.Errorf("send = %v, want [%s 90]", *out, base+"/t2")
	}
	// knob -> envelope for a level (bipolar for pitch env)
	kl := p.knobs[base+"/l3"]
	kl.OnChange(-30)
	if _, lv := env.Point(2); lv != -30 {
		t.Errorf("env l3 after knob change = %d, want -30", lv)
	}
	// envelope -> knobs: dragging a point updates the knobs and sends both axes
	env.OnChange(base+"/t4", 100, base+"/l4", 40)
	if p.knobs[base+"/t4"].Value() != 100 || p.knobs[base+"/l4"].Value() != 40 {
		t.Errorf("knobs after env change = t4 %d, l4 %d, want 100/40", p.knobs[base+"/t4"].Value(), p.knobs[base+"/l4"].Value())
	}
	// device update -> both widgets
	p.applyParam(base+"/t1", 55)
	if tv, _ := env.Point(0); tv != 55 || p.knobs[base+"/t1"].Value() != 55 {
		t.Errorf("after applyParam: env t1 = %d, knob t1 = %d, want 55/55", tv, p.knobs[base+"/t1"].Value())
	}
	// tvf env levels are 0..127 (raw), not bipolar
	kt := p.knobs["patch/temp/tone/1/tvf/l1"]
	if kt == nil || kt.Min != 0 || kt.Max != 127 {
		t.Errorf("tvf l1 knob range = %v..%v, want 0..127", kt.Min, kt.Max)
	}
}

func TestPatchEditorWaveDropdownSendsNumber(t *testing.T) {
	p, out := newTestEditor()
	p.waves[4].dd.OnChange(99) // index 99 = wave number 100
	if len(*out) != 1 || (*out)[0].key != "patch/temp/tone/4/number" || (*out)[0].value != 100 {
		t.Errorf("send = %v, want [patch/temp/tone/4/number 100]", *out)
	}
}

func TestPatchEditorSectionGridWraps(t *testing.T) {
	p, _ := newTestEditor()
	th := widget.DefaultTheme()
	// a section with 10 knob items
	var items []item
	for key := range p.knobs {
		if len(items) >= 10 {
			break
		}
		items = append(items, item{kind: itemKnob, key: key})
	}
	sec := section{title: "GRID", items: items}
	heightAt := func(w int) int {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Constraints{Max: image.Pt(w, 40000)},
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		return p.layoutSection(gtx, &th, sec).Size.Y
	}
	cellW := 72 + 12 // KnobDp + gap at 1 px/dp
	wide := heightAt(cellW * 10)  // all 10 fit in one row
	narrow := heightAt(cellW * 5) // must wrap to a second line: 2 rows, not 3
	// row height = KnobDp + title row (10 dp) at 1 px/dp; the bordered
	// section adds 8 dp gap above the border + top inset 14 (title in the
	// border) + bottom inset 14
	const titleH, rowH = 8 + 14 + 14, 72 + 10
	if want := titleH + rowH; wide != want {
		t.Errorf("wide width height = %d, want %d (one row)", wide, want)
	}
	if want := titleH + 2*rowH; narrow != want {
		t.Errorf("narrow width height = %d, want %d (exactly two rows, no lonely middle line)", narrow, want)
	}
}

func TestPatchEditorLayoutSmoke(t *testing.T) {
	p, _ := newTestEditor()
	th := widget.DefaultTheme()
	for tab := 0; tab < 5; tab++ {
		p.tabs.Select(tab)
		// a very tall viewport so the list lays out every section
		// (envelopes, wave dropdown, name field included)
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Exact(image.Pt(780, 40000)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		if d := p.Layout(gtx, &th); d.Size.X <= 0 || d.Size.Y <= 0 {
			t.Errorf("tab %d layout dims = %v", tab, d.Size)
		}
	}
}

func TestParamBytes(t *testing.T) {
	patch := jv1080.NewPatch(jv1080.TemporaryPatchArea())
	patch.SetPatchLevel(100)
	patch.SetWaveNumber(2, 42)
	param, err := jv1080.ResolveParam("patch/temp/common/level")
	if err != nil {
		t.Fatal(err)
	}
	if b := paramBytes(patch, param); len(b) != 1 || b[0] != 100 {
		t.Errorf("common level bytes = %v, want [100]", b)
	}
	param, err = jv1080.ResolveParam("patch/temp/tone/2/number")
	if err != nil {
		t.Fatal(err)
	}
	b := paramBytes(patch, param)
	if len(b) != 2 {
		t.Fatalf("wave number bytes = %v, want 2 nibble bytes", b)
	}
	v, err := param.DecodeValue(b)
	if err != nil || v != 42 {
		t.Errorf("decoded wave number = %v, %v; want 42", v, err)
	}
}

// TestPatchEditorTVAEnvelope pins the TVA envelope widget added in issue
// #45: every tone gets a tva envelope with the 0..127 level range, T1-T4
// and L1-L3 knobs (no L4 — the TVA has no l4 parameter, its release point
// stays at the target 0), and device updates for tva parameters outside
// the envelope (e.g. pan) still reach their knobs.
func TestPatchEditorTVAEnvelope(t *testing.T) {
	p, _ := newTestEditor()
	for tone := 1; tone <= 4; tone++ {
		base := fmt.Sprintf("patch/temp/tone/%d/tva", tone)
		e := p.envs[base]
		if e == nil {
			t.Fatalf("tone %d: no TVA envelope", tone)
		}
		if e.LevelMin != 0 || e.LevelMax != 127 {
			t.Errorf("tone %d: TVA envelope level range = %d..%d, want 0..127", tone, e.LevelMin, e.LevelMax)
		}
		if e.LevelKeys[3] != "" {
			t.Errorf("tone %d: TVA envelope L4 key = %q, want unbound", tone, e.LevelKeys[3])
		}
		for i := 1; i <= 4; i++ {
			if p.knobs[fmt.Sprintf("%s/t%d", base, i)] == nil {
				t.Errorf("tone %d: no T%d knob", tone, i)
			}
		}
		for i := 1; i <= 3; i++ {
			if p.knobs[fmt.Sprintf("%s/l%d", base, i)] == nil {
				t.Errorf("tone %d: no L%d knob", tone, i)
			}
		}
		if p.knobs[base+"/l4"] != nil {
			t.Errorf("tone %d: unexpected L4 knob", tone)
		}
	}
	// pitch keeps the bipolar range, tvf gets 0..127 (issue #45)
	if e := p.envs["patch/temp/tone/1/pitch"]; e.LevelMin != -63 || e.LevelMax != 63 {
		t.Errorf("pitch envelope range = %d..%d, want -63..63", e.LevelMin, e.LevelMax)
	}
	if e := p.envs["patch/temp/tone/1/tvf"]; e.LevelMin != 0 || e.LevelMax != 127 {
		t.Errorf("tvf envelope range = %d..%d, want 0..127", e.LevelMin, e.LevelMax)
	}
	// device updates reach the envelope and the non-envelope tva knobs
	e := p.envs["patch/temp/tone/1/tva"]
	p.applyParam("patch/temp/tone/1/tva/t2", 90)
	if tv, _ := e.Point(1); tv != 90 {
		t.Errorf("tva envelope t2 after applyParam = %d, want 90", tv)
	}
	p.applyParam("patch/temp/tone/1/tva/l3", 100)
	if _, lv := e.Point(2); lv != 100 {
		t.Errorf("tva envelope l3 after applyParam = %d, want 100", lv)
	}
	p.applyParam("patch/temp/tone/1/tva/pan", -10)
	if got := p.knobs["patch/temp/tone/1/tva/pan"].Value(); got != -10 {
		t.Errorf("tva pan knob after applyParam = %d, want -10", got)
	}
	// the unbound L4 point stays at the release target 0
	p.applyParam("patch/temp/tone/1/tva/t4", 70)
	if tv, lv := e.Point(3); tv != 70 || lv != 0 {
		t.Errorf("tva envelope release point = (%d,%d), want (70,0)", tv, lv)
	}
}
