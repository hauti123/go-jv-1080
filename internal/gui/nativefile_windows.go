//go:build windows

package gui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// OPENFILENAMEW flags (commdlg.h).
const (
	ofnHideReadonly  = 0x00000004
	ofnPathMustExist = 0x00000800
	ofnFileMustExist = 0x00001000
	ofnExplorer      = 0x00080000
)

// openFileNameW mirrors the Windows OPENFILENAMEW structure.
type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         windows.Handle
	hInstance         windows.Handle
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

var (
	comdlg32             = windows.NewLazySystemDLL("comdlg32.dll")
	procGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
)

// utf16z converts the parts to UTF-16, each part NUL-terminated, and
// returns the combined buffer (for double-NUL-terminated API strings
// pass a final empty part). The result always has at least one element.
func utf16z(parts ...string) []uint16 {
	var out []uint16
	for _, p := range parts {
		u, err := windows.UTF16FromString(p)
		if err != nil {
			continue
		}
		out = append(out, u...) // includes the terminating NUL
	}
	if len(out) == 0 {
		out = []uint16{0}
	}
	return out
}

// utf16p returns a pointer to a NUL-terminated UTF-16 string.
func utf16p(s string) *uint16 {
	u := utf16z(s)
	return &u[0]
}

// pickMIDIFile shows the native Windows "Open file" dialog (comdlg32
// GetOpenFileNameW) so the user can browse the whole computer for a MIDI
// file. On Windows handled is always true; path is empty when the user
// cancelled the dialog.
func pickMIDIFile(initialDir string) (path string, handled bool) {
	filterBuf := utf16z("MIDI files (*.mid;*.midi)", "*.mid;*.midi", "All files (*.*)", "*.*", "")
	filter := &filterBuf[0]
	title := utf16p("Select MIDI file")
	defExt := utf16p("mid")
	buf := make([]uint16, 32768)
	var initial *uint16
	if initialDir != "" {
		initial = utf16p(initialDir)
	}
	ofn := openFileNameW{
		lStructSize:     uint32(unsafe.Sizeof(openFileNameW{})),
		lpstrFilter:     filter,
		nFilterIndex:    1,
		lpstrFile:       &buf[0],
		nMaxFile:        uint32(len(buf)),
		lpstrInitialDir: initial,
		lpstrTitle:      title,
		flags:           ofnExplorer | ofnPathMustExist | ofnFileMustExist | ofnHideReadonly,
		lpstrDefExt:     defExt,
	}
	ret, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		// cancelled (or error; CommDlgExtendedError would tell which)
		return "", true
	}
	return windows.UTF16ToString(buf), true
}
