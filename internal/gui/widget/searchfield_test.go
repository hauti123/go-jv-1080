package widget

import (
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
)

func TestSearchFieldChangeAndClear(t *testing.T) {
	th := DefaultTheme()
	s := NewSearchField("SEARCH")
	var changes []string
	s.OnChange = func(text string) { changes = append(changes, text) }
	h := newHarness()
	frame := func() {
		h.frame(300, 40, func(gtx layout.Context) { s.Layout(gtx, &th) })
	}

	frame()
	h.click(100, 10, time.Second) // focus the editor
	frame()
	h.queue(key.EditEvent{Range: key.Range{Start: 0, End: s.editor.Len()}, Text: "abc"})
	frame()
	if got := s.Text(); got != "abc" {
		t.Fatalf("text after typing = %q, want abc", got)
	}
	if len(changes) == 0 || changes[len(changes)-1] != "abc" {
		t.Fatalf("OnChange calls after typing = %v, want last call abc", changes)
	}

	// The field is 260 px wide and reserves an 18 px clear button at its
	// right edge whenever text is present.
	h.click(251, 11, 2*time.Second)
	frame()
	if got := s.Text(); got != "" {
		t.Errorf("text after clear click = %q, want empty", got)
	}
	if len(changes) == 0 || changes[len(changes)-1] != "" {
		t.Errorf("OnChange calls after clear = %v, want last call empty", changes)
	}
}

func TestSearchFieldSubmitKeys(t *testing.T) {
	for _, name := range []key.Name{key.NameReturn, key.NameEnter} {
		t.Run(string(name), func(t *testing.T) {
			th := DefaultTheme()
			s := NewSearchField("SEARCH")
			submits := 0
			s.OnSubmit = func() { submits++ }
			h := newHarness()
			frame := func() {
				h.frame(300, 40, func(gtx layout.Context) { s.Layout(gtx, &th) })
			}

			frame()
			h.click(100, 10, time.Second)
			frame()
			h.pressKey(name)
			frame()
			if submits != 1 {
				t.Errorf("OnSubmit calls = %d, want 1", submits)
			}
		})
	}
}
