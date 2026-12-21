// Command jv1080-gui is the JV-1080 editor GUI: a thin command that opens
// the MIDI device, wires it to the device client and starts the
// application window. The window, layout and the patch edit screen (a
// COMMON tab and one tab per tone with all patch parameters) live in
// internal/gui. Changes made with the widgets are sent to the device
// immediately (single-parameter DT1 writes); changes made on the device
// itself are reflected in the widgets immediately.
//
// Usage:
//
//	jv1080-gui [flags]
//
// Flags:
//
//	-out string    MIDI output port name (default "SERIES 208i MIDI")
//	-in string     MIDI input port name (default "SERIES 208i MIDI")
//	-outnum int    MIDI output port number, used when -out is empty (default 0)
//	-innum int     MIDI input port number, used when -in is empty (default 0)
//	-devid string  device ID in hex (default "10" = unit 17)
//	-doc string    parameter documentation file for hover overlays (default "doc/param-docs.md")
//	-config string YAML config file with the installed expansion boards (default "config.yaml")
//
// Without a connected device the app still starts and shows the widgets;
// they then just do not send anything (an error is shown in the status
// line). The GUI talks to the device only through the jv1080.Client,
// keeping the widget layer independent of the MIDI layer.
//
// Raw MIDI logging is on by default and can be disabled per direction
// with the environment variables LOG_MIDI_RX=0 / LOG_MIDI_TX=0; widget
// debug logging is enabled with LOG_GUI_WIDGETS=1.
package main

import (
	"flag"
	"log"
	"strconv"

	"gioui.org/unit"

	"go-jv-1080/internal/gui"
	"go-jv-1080/internal/jv1080"
	"go-jv-1080/internal/midi"
	"go-jv-1080/internal/midi/message"
)

var (
	outName  = flag.String("out", "SERIES 208i MIDI", "MIDI output port name")
	inName   = flag.String("in", "SERIES 208i MIDI", "MIDI input port name")
	outNum   = flag.Int("outnum", 0, "MIDI output port number (used when -out is empty)")
	inNum    = flag.Int("innum", 0, "MIDI input port number (used when -in is empty)")
	deviceID = flag.String("devid", "10", "device ID in hex")
	docFile  = flag.String("doc", "doc/param-docs.md", "parameter documentation file for hover overlays")
	cfgFile  = flag.String("config", "config.yaml", "YAML config file with the installed expansion boards (SR-JV80-xx per slot)")
)

func main() {
	flag.Parse()
	docs, err := gui.LoadParamDocs(*docFile)
	if err != nil {
		log.Printf("jv1080-gui: cannot load parameter docs (%v); hover overlays disabled", err)
		docs = nil
	}
	a := gui.NewApp(docs)

	boards, err := jv1080.LoadExpansionConfig(*cfgFile)
	if err != nil {
		log.Printf("jv1080-gui: cannot load config %s (%v); no expansion boards configured, XP subtabs hidden", *cfgFile, err)
	}
	a.SetExpansionBoards(boards)

	dev, err := midi.OpenDevice(*outName, *inName, *outNum, *inNum)
	if err != nil {
		log.Printf("jv1080-gui: cannot open MIDI device (%v); running without device", err)
	} else {
		// Close the device when the window is closed: app.Main never
		// returns on desktop, so a deferred Close in main would never run
		// and the MIDI listener goroutine would keep the process alive.
		a.OnExit = func() {
			if err := dev.Close(); err != nil {
				log.Printf("jv1080-gui: closing MIDI device failed: %v", err)
			}
		}
		// Log all raw MIDI messages sent and received in hex (default on;
		// disable per direction with LOG_MIDI_RX=0 / LOG_MIDI_TX=0).
		logRX := midi.LogEnabled("RX")
		logTX := midi.LogEnabled("TX")
		dev.SetLogger(func(direction string, msg []byte) {
			if direction == "RX" && !logRX || direction == "TX" && !logTX {
				return
			}
			log.Printf("MIDI %s: [%s]", direction, message.Hex(msg))
		})
		id, err := strconv.ParseUint(*deviceID, 16, 8)
		if err != nil {
			log.Fatalf("jv1080-gui: invalid device ID %q: %v", *deviceID, err)
		}
		a.SetDevice(jv1080.NewClient(dev, uint8(id)))
	}

	// width doubled vs. the original 780; height is the doubled 1240 reduced by 1/3
	a.Main("JV-1080 Patch Editor", unit.Dp(1560), unit.Dp(1240*2/3))
}
