//go:build !windows

package gui

// pickMIDIFile is the non-Windows fallback: no native dialog available,
// so the caller should show the built-in modal file selection dialog.
func pickMIDIFile(initialDir string) (path string, handled bool) {
	return "", false
}
