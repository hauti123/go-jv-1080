//go:build windows

package gui

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestUTF16Z(t *testing.T) {
	// multi-part filter: each part NUL-terminated, double NUL at the end
	u := utf16z("MIDI files", "*.mid", "")
	want := []uint16{'M', 'I', 'D', 'I', ' ', 'f', 'i', 'l', 'e', 's', 0, '*', '.', 'm', 'i', 'd', 0, 0}
	if len(u) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(u), len(want), u)
	}
	for i := range want {
		if u[i] != want[i] {
			t.Fatalf("u[%d] = %d, want %d", i, u[i], want[i])
		}
	}
	// empty input must still yield a valid NUL terminator (no panic)
	if p := utf16p(""); p == nil || *p != 0 {
		t.Error("utf16p(\"\") must return a pointer to a NUL")
	}
	// round-trip
	if s := windows.UTF16ToString(utf16z("hello")); s != "hello" {
		t.Errorf("round-trip = %q", s)
	}
}
