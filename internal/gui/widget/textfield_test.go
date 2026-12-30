package widget

import (
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
)

// TestTextFieldTypingLoop simulates the full gioui window IME loop
// headlessly: the window keeps its own selection state, synced from the
// router's EditorState at frame end (app/window.go updateState), and
// typing a character is callbacks.EditorInsert — an EditEvent at the
// window selection plus a SelectionEvent with the advanced selection.
// Typing "hallo" must yield "hallo", not reversed text with a caret
// stuck at the left border.
func TestTextFieldTypingLoop(t *testing.T) {
	th := DefaultTheme()
	tf := NewTextField("NAME", "patch/temp/common/name", 12)
	h := newHarness()
	var imeSel key.Range // window-side selection state (w.imeState.Selection.Range)
	frame := func() {
		h.frame(400, 100, func(gtx layout.Context) { tf.Layout(gtx, &th) })
		// window frame-end sync: w.imeState.EditorState = q.EditorState()
		imeSel = h.r.EditorState().Selection.Range
	}
	typeChar := func(c string) {
		// callbacks.EditorInsert: replace at the window selection, then
		// advance it and send SelectionEvent
		h.queue(key.EditEvent{Range: imeSel, Text: c})
		n := imeSel.Start + len([]rune(c))
		if imeSel.End < imeSel.Start {
			n = imeSel.End + len([]rune(c))
		}
		imeSel = key.Range{Start: n, End: n}
		h.queue(key.SelectionEvent(imeSel))
		frame()
	}
	frame()
	// click into the field (260x22 box + title at origin; editor inset 4px)
	h.click(100, 10, time.Second)
	frame()
	for _, c := range []string{"h", "a", "l", "l", "o"} {
		typeChar(c)
	}
	if got := tf.Text(); got != "hallo" {
		t.Errorf("typed text = %q, want %q", got, "hallo")
	}
	if start, end := tf.editor.Selection(); start != 5 || end != 5 {
		t.Errorf("caret = (%d,%d), want (5,5) after typing", start, end)
	}
}

// TestTextFieldTypingLoopWithEcho simulates the app's echo path: every
// change is sent and mirrored back through applyParam → Set (app.go send,
// patch.go applyParam nameKey branch). Set must not disturb the editor
// when the text is unchanged — otherwise each keystroke resets the caret
// to (0,0) and typed text comes out reversed ("hallo" → "ollah") with
// the caret stuck at the left border.
func TestTextFieldTypingLoopWithEcho(t *testing.T) {
	th := DefaultTheme()
	tf := NewTextField("NAME", "patch/temp/common/name", 12)
	// wire the echo like the app: OnChange → send → applyParam → Set
	tf.OnChange = func(s string) { tf.Set(s) }
	h := newHarness()
	var imeSel key.Range
	frame := func() {
		h.frame(400, 100, func(gtx layout.Context) { tf.Layout(gtx, &th) })
		imeSel = h.r.EditorState().Selection.Range
	}
	typeChar := func(c string) {
		h.queue(key.EditEvent{Range: imeSel, Text: c})
		n := imeSel.Start + len([]rune(c))
		if imeSel.End < imeSel.Start {
			n = imeSel.End + len([]rune(c))
		}
		imeSel = key.Range{Start: n, End: n}
		h.queue(key.SelectionEvent(imeSel))
		frame()
	}
	frame()
	h.click(100, 10, time.Second)
	frame()
	for _, c := range []string{"h", "a", "l", "l", "o"} {
		typeChar(c)
	}
	if got := tf.Text(); got != "hallo" {
		t.Errorf("typed text with echo = %q, want %q", got, "hallo")
	}
	if start, end := tf.editor.Selection(); start != 5 || end != 5 {
		t.Errorf("caret with echo = (%d,%d), want (5,5)", start, end)
	}
}

// TestTextFieldFullRejectsTyping pins the max-length behavior: when the
// field is full, further keystrokes are rejected and the caret stays at
// the end — instead of jumping to position 0 and pushing the existing
// chars out to the right.
func TestTextFieldFullRejectsTyping(t *testing.T) {
	th := DefaultTheme()
	tf := NewTextField("NAME", "patch/temp/common/name", 12)
	tf.OnChange = func(s string) { tf.Set(s) } // app echo
	h := newHarness()
	var imeSel key.Range
	frame := func() {
		h.frame(400, 100, func(gtx layout.Context) { tf.Layout(gtx, &th) })
		imeSel = h.r.EditorState().Selection.Range
	}
	typeChar := func(c string) {
		h.queue(key.EditEvent{Range: imeSel, Text: c})
		n := imeSel.Start + len([]rune(c))
		if imeSel.End < imeSel.Start {
			n = imeSel.End + len([]rune(c))
		}
		imeSel = key.Range{Start: n, End: n}
		h.queue(key.SelectionEvent(imeSel))
		frame()
	}
	frame()
	h.click(100, 10, time.Second)
	frame()
	for _, c := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L"} {
		typeChar(c)
	}
	if got := tf.Text(); got != "ABCDEFGHIJKL" {
		t.Fatalf("text after 12 chars = %q, want %q", got, "ABCDEFGHIJKL")
	}
	// field is full: further keystrokes must be rejected, caret stays at end
	for _, c := range []string{"M", "N", "O"} {
		typeChar(c)
	}
	if got := tf.Text(); got != "ABCDEFGHIJKL" {
		t.Errorf("full field text = %q, want %q (extra keystrokes rejected)", got, "ABCDEFGHIJKL")
	}
	if start, end := tf.editor.Selection(); start != 12 || end != 12 {
		t.Errorf("caret when full = (%d,%d), want (12,12) (stays at end)", start, end)
	}
}
