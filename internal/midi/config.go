package midi

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the MIDI interface configuration, read from the "midi"
// section of the YAML config file:
//
//	midi:
//	  out: JV1080        # MIDI output port name
//	  in: JV1080         # MIDI input port name
//	  outnum: 0          # output port number (used when out is empty)
//	  innum: 0           # input port number (used when in is empty)
//	  synthdevid: "0x10" # synth device ID, decimal or 0x hex
//
// Out and In name the MIDI ports to open; when a name is empty the
// respective port number (OutNum/InNum) is used instead (see
// OpenDevice). SynthDevID is the synth's device ID as a decimal number
// or 0x-prefixed hex string, e.g. "0x10" for unit 17 (parsed with
// message.ParseDeviceID). An empty or missing "midi" section yields the
// zero Config.
type Config struct {
	Out        string `yaml:"out"`
	In         string `yaml:"in"`
	OutNum     int    `yaml:"outnum"`
	InNum      int    `yaml:"innum"`
	SynthDevID string `yaml:"synthdevid"`
}

// LoadConfig reads the YAML config file at path and returns its "midi"
// section. Other sections of the file (e.g. "expansion") are ignored.
// A missing file or invalid YAML yields an error; a file without a
// "midi" section yields the zero Config and no error.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var f struct {
		Midi Config `yaml:"midi"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return Config{}, fmt.Errorf("midi: parse config %s: %w", path, err)
	}
	return f.Midi, nil
}
