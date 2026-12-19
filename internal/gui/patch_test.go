package gui

import (
	"image"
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
	// wave group + group id drive the 6-position switch: EXP-C = (2,3) = index 4
	p.applyParam("patch/temp/tone/3/group", 2)
	p.applyParam("patch/temp/tone/3/groupid", 3)
	if got := p.waves[3].grp.Value(); got != 4 {
		t.Errorf("wave switch = %d, want 4 (EXP-C)", got)
	}
	if n := len(p.waves[3].dd.Options); n != 255 {
		t.Errorf("wave dropdown options after EXP-C = %d, want 255", n)
	}
}

func TestPatchEditorWaveSwitchSends(t *testing.T) {
	p, out := newTestEditor()
	p.waves[1].grp.OnChange(3) // EXP-B = group 2, id 2
	want := []sent{
		{"patch/temp/tone/1/group", 2},
		{"patch/temp/tone/1/groupid", 2},
	}
	if len(*out) != len(want) {
		t.Fatalf("send = %v, want %v", *out, want)
	}
	for i, w := range want {
		if (*out)[i].key != w.key || (*out)[i].value != w.value {
			t.Errorf("send[%d] = %v, want %v", i, (*out)[i], w)
		}
	}
	if p.waves[1].group != 2 || p.waves[1].groupID != 2 {
		t.Errorf("cached group/id = %d/%d, want 2/2", p.waves[1].group, p.waves[1].groupID)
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
	if got := p.knobs["patch/temp/common/efxprm1"].Title; got != "DRIVE" {
		t.Errorf("efxprm1 title after type 2 = %q, want DRIVE", got)
	}
	if got := p.knobs["patch/temp/common/efxprm7"].Title; got != "PRM7" {
		t.Errorf("efxprm7 title after type 2 = %q, want PRM7 (unused)", got)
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
