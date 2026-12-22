package gui

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"sync"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"go-jv-1080/internal/gui/widget"
	"go-jv-1080/internal/jv1080"
	"go-jv-1080/internal/midi/player"
	"go-jv-1080/internal/version"
)

// channelSender adapts the jv1080 client to the player.Sender interface:
// raw channel messages are sent straight to the device.
type channelSender struct{ c *jv1080.Client }

func (s channelSender) Send(msg []byte) error { return s.c.SendChannel(msg) }

// screen is one screen of the app (the patch edit screen). A screen
// renders itself and applies device-originated parameter updates to its
// widgets.
type screen interface {
	Layout(gtx layout.Context, th *widget.Theme) layout.Dimensions
	applyParam(key string, value any)
	initDevice(c *jv1080.Client)
	// needsFrame reports whether the screen needs continuous frames
	// (e.g. for hover timers); the window is event-driven otherwise.
	needsFrame() bool
	// dirty reports whether the user changed the current patch since it
	// was loaded (selecting another patch would discard the changes).
	dirty() bool
	// loadPatch initializes the screen with the parameters of a patch.
	loadPatch(p *jv1080.Patch)
}

// App is the JV-1080 editor application: the window, the status line, the
// hidable patch/performance sidebar and the current screen. All widget
// change callbacks run on the GUI goroutine. The widgets are bound to
// device parameters by path-like keys; all address/offset handling and
// value conversion happens in internal/jv1080.
type App struct {
	th      widget.Theme
	screen  screen
	sidebar *sidebar
	player  *player.Player
	bar     *playerBar
	mixer   *mixer

	// pending is a sidebar selection that waits for confirmation because
	// the current patch has unsaved changes (see the warning dialog).
	pending *pendingSelection

	mu       sync.Mutex
	client   *jv1080.Client
	status   string
	updates  chan paramUpdate
	loads    chan loadResult
	nameUps  chan nameUpdate
	groupUps chan groupUpdate
	nameGen  int // generation counter to abort stale name loads
	w        *app.Window // set once the window exists, for Invalidate

	// event tags of the warning dialog
	dlgScrim   dialogTag
	dlgDiscard dialogTag
	dlgCancel  dialogTag

	// OnExit, if set, is called when the window is closed, right before
	// the process is terminated (see Main). Use it for cleanup that a
	// deferred call in the caller's main function would never reach.
	OnExit func()
}

// dialogTag is the event tag of a warning dialog button or the scrim.
type dialogTag struct{}

// paramUpdate is a device-originated parameter change, delivered to the
// GUI goroutine.
type paramUpdate struct {
	key   string
	value any
}

// pendingSelection is a sidebar selection waiting for the user to confirm
// discarding the changes of the current patch.
type pendingSelection struct {
	kind   sidebarKind
	group  int
	number int
}

// loadResult carries the outcome of an asynchronous sidebar load (a patch
// read or a performance select) back to the GUI goroutine.
type loadResult struct {
	kind   sidebarKind
	group  int
	number int
	patch  *jv1080.Patch // set for a successful patch read
	err    error
}

// nameUpdate carries one device-read sidebar entry name to the GUI
// goroutine.
type nameUpdate struct {
	kind   sidebarKind
	group  int
	number int
	name   string
}

// groupUpdate reports whether the reads of a sidebar group's entries
// succeeded (available = true, e.g. data card inserted) or failed
// (available = false, e.g. no card inserted), so the sidebar can show or
// hide the group's subtab.
type groupUpdate struct {
	group     int
	available bool
}

// NewApp returns the app with the patch edit screen and the sidebar
// installed. docs maps parameter keys to their manual description
// (doc/param-docs.md) and may be nil; it is shown in the GUI as a doc
// overlay on hover / right-click.
func NewApp(docs map[string]string) *App {
	a := &App{
		th:       widget.DefaultTheme(),
		updates:  make(chan paramUpdate, 16),
		loads:    make(chan loadResult, 4),
		nameUps:  make(chan nameUpdate, 256),
		groupUps: make(chan groupUpdate, 16),
		status:   "patch/temp",
	}
	a.screen = newPatchEditor(a.send, docs)
	a.sidebar = newSidebar(a.requestSelect)
	a.sidebar.OnShow = a.loadNames
	a.player = player.New(nil)
	a.player.OnChange = func() {
		if a.w != nil {
			a.w.Invalidate()
		}
	}
	a.bar = newPlayerBar(a.player, &a.th)
	a.bar.onStatus = a.setStatus
	a.mixer = newMixer(a.send)
	return a
}

// Main creates the application window and runs the event loop until the
// window is closed. It must be called from the main goroutine.
//
// On desktop platforms app.Main blocks forever, so Main never returns:
// once the window is closed (DestroyEvent), the event-loop goroutine runs
// the OnExit hook (if set) and then terminates the process with os.Exit.
// Without that, lingering goroutines (e.g. the MIDI listener) would keep
// the process alive after the window is gone.
func (a *App) Main(title string, width, height unit.Dp) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title), app.Size(width, height))
		a.w = w
		err := a.run(w)
		if a.OnExit != nil {
			a.OnExit()
		}
		if err != nil {
			log.Print(err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

// SetDevice installs the device client, registers for parameter updates
// and lets the screen read its current values once. It also starts loading
// the sidebar entry names of the visible list.
func (a *App) SetDevice(c *jv1080.Client) {
	a.mu.Lock()
	a.client = c
	a.mu.Unlock()
	a.player.SetSender(channelSender{c})
	c.OnParameterChange(func(key string, value any) {
		// The MIDI receive callback runs on the driver's goroutine;
		// hand the update to the GUI goroutine and wake it up.
		select {
		case a.updates <- paramUpdate{key: key, value: value}:
		default:
		}
		if a.w != nil {
			a.w.Invalidate()
		}
	})
	a.screen.initDevice(c)
	a.mixer.initDevice(c)
	a.loadNames(a.sidebar.kind, a.sidebar.group)
}

// SetExpansionBoards installs the expansion board configuration (slot ->
// board model, e.g. "SR-JV80-12") read from the YAML config file. The
// sidebar shows a subtab for every configured expansion slot and hides
// the others; expansion patches are not read from the device (their lists
// are static per board).
func (a *App) SetExpansionBoards(boards jv1080.ExpansionConfig) {
	a.sidebar.SetExpansionBoards(boards)
	if pe, ok := a.screen.(*patchEditor); ok {
		pe.SetExpansionBoards(boards)
	}
	if a.w != nil {
		a.w.Invalidate()
	}
}

// sendGroupAvailable reports to the GUI goroutine whether the reads of a
// group's entries succeeded or failed, so the sidebar can show or hide the
// group's subtab.
func (a *App) sendGroupAvailable(group int, available bool) {
	select {
	case a.groupUps <- groupUpdate{group: group, available: available}:
	default:
	}
	if a.w != nil {
		a.w.Invalidate()
	}
}

// send writes a changed parameter to the device immediately, addressed by
// its path-like key with the UI value. The device does not echo local DT1
// writes back, so the value is also applied to all widgets bound to the
// key (screen and mixer): the originating widget is already up to date,
// and Set is idempotent and does not call OnChange, so there is no loop.
func (a *App) send(key string, value any) {
	a.mu.Lock()
	c := a.client
	a.mu.Unlock()
	if c == nil {
		a.setStatus("no device connected")
	} else if err := c.SetParameter(key, value); err != nil {
		a.setStatus(fmt.Sprintf("write %s failed: %v", key, err))
	}
	a.screen.applyParam(key, value)
	a.mixer.applyParam(key, value)
}

func (a *App) setStatus(s string) {
	a.mu.Lock()
	a.status = s
	a.mu.Unlock()
}

// requestSelect is called by the sidebar when an entry is double-clicked.
// If a patch is being selected while the current patch has unsaved changes,
// the selection is deferred until the user confirms discarding the changes
// in the warning dialog.
func (a *App) requestSelect(kind sidebarKind, group, number int) {
	if kind == sidebarPatch && a.screen.dirty() {
		a.pending = &pendingSelection{kind: kind, group: group, number: number}
		return
	}
	a.doSelect(kind, group, number)
}

// doSelect performs a sidebar selection. A patch is selected on the device
// (program change loads it into the temporary patch buffer), read back
// and loaded into the editor asynchronously; a performance is selected on
// the device's control channel asynchronously.
func (a *App) doSelect(kind sidebarKind, group, number int) {
	a.mu.Lock()
	c := a.client
	// abort any in-flight sidebar name load: its stream of RQ1s would
	// otherwise queue up on the device ahead of the selection's requests
	// and make the selection stall until timeouts
	a.nameGen++
	a.mu.Unlock()
	if c == nil {
		a.setStatus("no device connected")
		return
	}
	bank := sidebarGroups[group].bank
	if kind == sidebarPatch {
		a.setStatus(fmt.Sprintf("loading %s %03d ...", bank, number))
		go func() {
			patch, err := c.ReadPatch(bank, number)
			a.loads <- loadResult{kind: kind, group: group, number: number, patch: patch, err: err}
			if a.w != nil {
				a.w.Invalidate()
			}
		}()
		return
	}
	go func() {
		err := c.SelectPerformance(0, bank, number)
		a.loads <- loadResult{kind: kind, group: group, number: number, err: err}
		if a.w != nil {
			a.w.Invalidate()
		}
	}()
}

// discardChanges runs the pending sidebar selection after the user
// confirmed to discard the changes of the current patch.
func (a *App) discardChanges() {
	p := a.pending
	a.pending = nil
	if p != nil {
		a.doSelect(p.kind, p.group, p.number)
	}
}

// cancelPending dismisses the warning dialog without selecting anything.
func (a *App) cancelPending() { a.pending = nil }

// applyLoad applies a finished sidebar load on the GUI goroutine.
func (a *App) applyLoad(lr loadResult) {
	if lr.err != nil {
		a.setStatus(fmt.Sprintf("select failed: %v", lr.err))
		return
	}
	if lr.patch != nil {
		a.screen.loadPatch(lr.patch)
		a.mixer.loadPatch(lr.patch)
		a.sidebar.setSelected(lr.kind, lr.group, lr.number)
		a.setStatus(fmt.Sprintf("%s %03d loaded", sidebarGroups[lr.group].label, lr.number))
		// resume filling the visible list's entry names (aborted by the
		// selection above)
		a.loadNames(lr.kind, lr.group)
		return
	}
	a.sidebar.setSelected(lr.kind, lr.group, lr.number)
	a.setStatus(fmt.Sprintf("%s %03d selected", sidebarGroups[lr.group].label, lr.number))
}

// loadNames asynchronously reads the entry names of the visible sidebar
// list from the device (user and card banks only; preset/GM names come
// from the factory table, expansion slots are static via the board config)
// and delivers them one by one to the GUI goroutine. A new call aborts the
// previous load via the generation counter. When a card group's reads
// fail (no card inserted), the group is reported unavailable so its subtab
// is hidden.
func (a *App) loadNames(kind sidebarKind, group int) {
	a.mu.Lock()
	c := a.client
	a.nameGen++
	gen := a.nameGen
	a.mu.Unlock()
	if c == nil {
		return
	}
	bank := sidebarGroups[group].bank
	if bank != jv1080.BankUser && bank != jv1080.BankCardA && bank != jv1080.BankCardB {
		return // no readable name area (preset/GM/expansion banks)
	}
	count := jv1080.PatchCount
	if kind == sidebarPerformance {
		count = jv1080.PerformanceCount
	}
	go func() {
		anyOK := false
		for n := 1; n <= count; n++ {
			a.mu.Lock()
			stop := a.nameGen != gen
			a.mu.Unlock()
			if stop {
				return
			}
			var name string
			var err error
			if kind == sidebarPerformance {
				name, err = c.ReadPerformanceName(bank, n)
			} else {
				name, err = c.ReadPatchName(bank, n)
			}
			if err != nil {
				if bank != jv1080.BankUser {
					// card probably not inserted: stop the load and
					// hide the group's subtab
					a.sendGroupAvailable(group, false)
					return
				}
				continue
			}
			if bank != jv1080.BankUser && !anyOK {
				anyOK = true
				a.sendGroupAvailable(group, true)
			}
			select {
			case a.nameUps <- nameUpdate{kind: kind, group: group, number: n, name: name}:
			default:
			}
			if a.w != nil {
				a.w.Invalidate()
			}
		}
	}()
}

func (a *App) run(w *app.Window) error {
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.layout(gtx, w)
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) layout(gtx layout.Context, w *app.Window) layout.Dimensions {
	// apply device-originated updates and finished loads (drain the
	// channels); the callbacks already carry the key and the UI value, so
	// only the one changed widget is updated
	dirty := false
	for {
		select {
		case up := <-a.updates:
			a.screen.applyParam(up.key, up.value)
			a.mixer.applyParam(up.key, up.value)
			dirty = true
		default:
			goto drained
		}
	}
drained:
	for {
		select {
		case lr := <-a.loads:
			a.applyLoad(lr)
			dirty = true
		case nu := <-a.nameUps:
			a.sidebar.SetName(nu.kind, nu.group, nu.number, nu.name)
			dirty = true
		default:
			goto drained2
		}
	}
drained2:
	for {
		select {
		case gu := <-a.groupUps:
			a.sidebar.SetGroupAvailable(gu.group, gu.available)
			dirty = true
		default:
			goto drained3
		}
	}
drained3:
	if dirty || a.screen.needsFrame() || a.bar.needsFrame() {

		// keep producing frames while there is new data or something
		// time-based to update (e.g. a pending doc-overlay hover timer,
		// or the MIDI player is playing so the progress marker advances)
		w.Invalidate()
	}

	paint.Fill(gtx.Ops, a.th.Background)
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(18)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						// Header row: always visible above the GUI parts; the
						// build version (commit + build date/time) sits in the
						// upper left corner, the tone mixer and the MIDI player
						// as blocks on the right side (mixer directly left of
						// the player bar)
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								cell := gtx.Dp(widget.FontCellDp)
								return widget.DrawPixelTextColor(gtx, version.String(), cell, a.th.Sub, color.NRGBA{})
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								// must return the full share so the mixer and
								// the bar are placed at the right edge
								return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(barRow1Dp + barRow2Dp + barRow3Dp)))}
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								// tone mixer directly left of the MIDI player
								return a.mixer.Layout(gtx, &a.th)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Dimensions{Size: image.Pt(gtx.Dp(unit.Dp(6)), gtx.Dp(unit.Dp(barRow1Dp + barRow2Dp + barRow3Dp)))}
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.bar.Layout(gtx, &a.th)
							}),
						)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.sidebar.layoutToggle(gtx, &a.th)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !a.sidebar.visible {
									return layout.Dimensions{}
								}
								return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.sidebar.Layout(gtx, &a.th)
								})
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return a.screen.Layout(gtx, &a.th)
							}),
						)
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			// message line at the bottom (issue #42): a full-width bar at
			// the bottom edge of the window, outside the content inset;
			// as a rigid row it stays visible even when the window is too
			// small for the content above it
			return a.layoutStatus(gtx)
		}),
	)
	// the warning dialog and the player modals are drawn as modal overlays
	// on top of everything
	if a.pending != nil {
		a.layoutDialog(gtx)
	}
	a.bar.layoutModals(gtx)
	return dims
}

// layoutStatus draws the message line as a bar along the bottom edge of the
// window. It is laid out outside the content inset, so it spans the whole
// window width; as the last rigid row of the outer layout it is always
// visible, even when the window is too small for the content above it.
func (a *App) layoutStatus(gtx layout.Context) layout.Dimensions {
	a.mu.Lock()
	s := a.status
	a.mu.Unlock()
	cell := gtx.Dp(widget.FontCellDp)
	sz := widget.PixelTextSize(s, cell)
	pad := gtx.Dp(unit.Dp(6))
	h := sz.Y + 2*pad
	w := gtx.Constraints.Max.X
	// bar background with a separator line on top, so the message line
	// reads as a distinct strip across the whole window width
	widget.FillRect(gtx, 0, 0, float32(w), float32(h), a.th.PanelBot)
	widget.FillRect(gtx, 0, 0, float32(w), 1, a.th.Border)
	widget.Offset(gtx, pad, (h-sz.Y)/2, func() { widget.DrawPixelText(gtx, s, cell) })
	return layout.Dimensions{Size: image.Point{X: w, Y: h}}
}

// layoutDialog draws the "discard changes?" warning as a modal overlay
// (deferred to the end of the frame, so it paints on top of all other
// widgets) and handles its buttons: "DISCARD CHANGES" runs the pending
// selection, "CANCEL" dismisses the dialog.
func (a *App) layoutDialog(gtx layout.Context) {
	th := &a.th
	p := a.pending

	// handle the button and scrim events before drawing
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &a.dlgDiscard, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			a.discardChanges()
		}
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &a.dlgCancel, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary {
			a.cancelPending()
		}
	}
	// the scrim consumes all presses while the dialog is open, so the
	// widgets below stay blocked
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &a.dlgScrim, Kinds: pointer.Press}); !ok {
			break
		}
	}

	m := op.Record(gtx.Ops)
	// scrim: a full-area hit area above all other widgets
	cs := clip.Rect{Min: image.Pt(-1<<20, -1<<20), Max: image.Pt(1<<20, 1<<20)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &a.dlgScrim)
	cs.Pop()
	// dim the background
	scrim := th.Background
	scrim.A = 160
	paint.FillShape(gtx.Ops, scrim, clip.Rect{Min: image.Pt(-1 << 20, -1 << 20), Max: image.Pt(1 << 20, 1 << 20)}.Op())

	// centered panel
	win := gtx.Constraints.Max
	pw := gtx.Dp(unit.Dp(340))
	ph := gtx.Dp(unit.Dp(132))
	x := (win.X - pw) / 2
	if x < 0 {
		x = 0
	}
	y := (win.Y - ph) / 2
	if y < 0 {
		y = 0
	}
	widget.Offset(gtx, x, y, func() {
		widget.FillRect(gtx, 0, 0, float32(pw), float32(ph), th.PanelTop)
		widget.StrokeRect(gtx, 0, 0, float32(pw), float32(ph), gtx.Dp(unit.Dp(6)), th.Border)
		cell := gtx.Dp(widget.FontCellDp)
		widget.Offset(gtx, 12, 12, func() { widget.DrawPixelText(gtx, "UNSAVED CHANGES", cell) })
		line2 := "The current patch has been changed."
		line3 := fmt.Sprintf("Discard changes and load %s %03d?", sidebarGroups[p.group].label, p.number)
		if p.kind == sidebarPerformance {
			line3 = fmt.Sprintf("Discard changes and select %s %03d?", sidebarGroups[p.group].label, p.number)
		}
		widget.Offset(gtx, 12, 32, func() { widget.DrawPixelText(gtx, line2, cell) })
		widget.Offset(gtx, 12, 44, func() { widget.DrawPixelText(gtx, line3, cell) })
		// buttons along the bottom: DISCARD CHANGES left, CANCEL right
		bw := gtx.Dp(unit.Dp(150))
		bh := gtx.Dp(unit.Dp(22))
		by := ph - bh - 12
		a.dialogButton(gtx, th, 12, by, bw, bh, "DISCARD CHANGES", &a.dlgDiscard)
		a.dialogButton(gtx, th, pw-12-bw, by, bw, bh, "CANCEL", &a.dlgCancel)
	})
	op.Defer(gtx.Ops, m.Stop())
}

// dialogButton draws one dialog button (bezel, label, hit area) inside the
// deferred dialog macro.
func (a *App) dialogButton(gtx layout.Context, th *widget.Theme, x, y, w, h int, label string, tag *dialogTag) {
	cs := clip.Rect{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	cs.Pop()
	widget.FillRect(gtx, float32(x), float32(y), float32(w), float32(h), th.PanelEdge)
	widget.FillRect(gtx, float32(x)+1, float32(y)+1, float32(w)-2, float32(h)-2, th.PanelBot)
	cell := widget.FitCell(gtx, label, w-12)
	sz := widget.PixelTextSize(label, cell)
	widget.Offset(gtx, x+(w-sz.X)/2, y+(h-sz.Y)/2, func() { widget.DrawPixelText(gtx, label, cell) })
}
