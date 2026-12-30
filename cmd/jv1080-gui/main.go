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
//	-out string    MIDI output port name (default: midi.out in the config file)
//	-in string     MIDI input port name (default: midi.in in the config file)
//	-outnum int    MIDI output port number, used when -out is empty (default: midi.outnum)
//	-innum int     MIDI input port number, used when -in is empty (default: midi.innum)
//	-synthdevid string  synth device ID in hex (default: midi.synthdevid, "10" = unit 17)
//	-doc string    parameter documentation file for hover overlays (default "doc/param-docs.md")
//	-config string YAML config file with the MIDI interface and the installed expansion boards (default "config.yaml")
//
// The MIDI port and device ID defaults come from the "midi" section of
// the config file; flags given on the command line override them.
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
	outName  = flag.String("out", "", "MIDI output port name (default: from config.yaml)")
	inName   = flag.String("in", "", "MIDI input port name (default: from config.yaml)")
	outNum   = flag.Int("outnum", 0, "MIDI output port number, used when -out is empty (default: from config.yaml)")
	inNum    = flag.Int("innum", 0, "MIDI input port number, used when -in is empty (default: from config.yaml)")
	deviceID = flag.String("synthdevid", "", "synth device ID in hex (default: from config.yaml)")
	docFile  = flag.String("doc", "doc/param-docs.md", "parameter documentation file for hover overlays")
	cfgFile  = flag.String("config", "config.yaml", "YAML config file with the MIDI interface and the installed expansion boards (SR-JV80-xx per slot)")
)

func main() {
	flag.Parse()
	// MIDI interface defaults come from the "midi" section of the config
	// file; flags given on the command line override them.
	mcfg, err := midi.LoadConfig(*cfgFile)
	if err != nil {
		log.Printf("jv1080-gui: cannot load MIDI config from %s (%v); using flag values only", *cfgFile, err)
	}
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if !set["out"] {
		*outName = mcfg.Out
	}
	if !set["in"] {
		*inName = mcfg.In
	}
	if !set["outnum"] {
		*outNum = mcfg.OutNum
	}
	if !set["innum"] {
		*inNum = mcfg.InNum
	}
	if !set["synthdevid"] {
		*deviceID = mcfg.SynthDevID
	}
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
		if *deviceID == "" {
			log.Fatalf("jv1080-gui: no synth device ID configured (set -synthdevid or midi.synthdevid in %s)", *cfgFile)
		}
		id, err := strconv.ParseUint(*deviceID, 16, 8)
		if err != nil {
			log.Fatalf("jv1080-gui: invalid synth device ID %q: %v", *deviceID, err)
		}
		a.SetDevice(jv1080.NewClient(dev, uint8(id)))
	}

	// width doubled vs. the original 780; height is the doubled 1240 reduced by 1/3
	a.Main("JV-1080 Patch Editor", unit.Dp(1560), unit.Dp(1240*2/3))
}
