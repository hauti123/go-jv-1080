package player

import (
	"fmt"
	"time"
)

// Auto-play patterns and directions of the generated note mode.
const (
	PatternChordFull = iota // base chord, all notes together
	PatternChordArp         // base chord as arpeggio
	PatternScale           // scale run
)

const (
	DirUp = iota
	DirDown
	DirUpDown
)

// Note names for the 12 scale roots, C = 0.
var NoteNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// NoteName returns the name of a MIDI note number (e.g. 60 -> "C4").
func NoteName(n uint8) string {
	return fmt.Sprintf("%s%d", NoteNames[n%12], n/12-1)
}

// scale intervals (semitones from the root)
var (
	majorIntervals = [7]int{0, 2, 4, 5, 7, 9, 11}
	minorIntervals = [7]int{0, 2, 3, 5, 7, 8, 10}
)

// AutoConfig is the configuration of the auto-play mode, set in the
// modal config dialog of the GUI.
type AutoConfig struct {
	Root     int    // scale root, 0 = C .. 11 = B
	Minor    bool   // minor instead of major scale
	Pattern  int    // PatternChordFull / PatternChordArp / PatternScale
	Dir      int    // DirUp / DirDown / DirUpDown
	LowBase  uint8  // lowest base note (MIDI note number)
	HighBase uint8  // highest base note (MIDI note number, >= LowBase)
	BPM      float64
	Channel  uint8
	Velocity uint8
}

// DefaultAutoConfig returns a usable default configuration (C major,
// chord arpeggio up, C3..C5, 120 BPM, channel 1, velocity 100).
func DefaultAutoConfig() AutoConfig {
	return AutoConfig{
		Root:     0,
		Minor:    false,
		Pattern:  PatternChordArp,
		Dir:      DirUp,
		LowBase:  48, // C3
		HighBase: 72, // C5
		BPM:      120,
		Channel:  0,
		Velocity: 100,
	}
}

// Describe returns a short human-readable description shown in the
// header's display field while this auto mode is selected.
func (c AutoConfig) Describe() string {
	mode := "major"
	if c.Minor {
		mode = "minor"
	}
	var pattern string
	switch c.Pattern {
	case PatternChordFull:
		pattern = "chord"
	case PatternChordArp:
		pattern = "chord arp"
	default:
		pattern = "scale"
	}
	var dir string
	switch c.Dir {
	case DirUp:
		dir = "up"
	case DirDown:
		dir = "down"
	default:
		dir = "up/down"
	}
	return fmt.Sprintf("auto: %s %s %s %s (%s-%s, %d BPM)",
		NoteNames[c.Root%12], mode, pattern, dir,
		NoteName(c.LowBase), NoteName(c.HighBase), int(c.BPM))
}

// Song generates the note sequence of the auto mode as a Song. The
// generated song loops (see Song.Loop) so playback continues until the
// user stops it.
func (c AutoConfig) Song() *Song {
	if c.HighBase < c.LowBase {
		c.HighBase = c.LowBase
	}
	if c.BPM <= 0 {
		c.BPM = 120
	}
	ppq := uint32(480)
	beat := ppq
	usPerQuarter := int64(60000000 / c.BPM)

	intervals := majorIntervals
	if c.Minor {
		intervals = minorIntervals
	}
	// scaleNotes holds all notes of the scale within [LowBase, HighBase],
	// ascending.
	var scaleNotes []uint8
	for n := int(c.LowBase); n <= int(c.HighBase); n++ {
		semis := ((n - int(c.Root)) % 12 + 12) % 12
		if contains(intervals, semis) {
			scaleNotes = append(scaleNotes, uint8(n))
		}
	}
	if len(scaleNotes) == 0 {
		scaleNotes = []uint8{c.LowBase}
	}

	// chords: one triad per scale note (root, third, fifth of the scale)
	var chords [][]uint8
	for i := range scaleNotes {
		chord := []uint8{
			scaleNotes[i%len(scaleNotes)],
			scaleNotes[(i+2)%len(scaleNotes)] + 12*uint8((i+2)/len(scaleNotes)),
			scaleNotes[(i+4)%len(scaleNotes)] + 12*uint8((i+4)/len(scaleNotes)),
		}
		// keep chord tones within the base range plus one octave
		for len(chord) > 1 && int(chord[len(chord)-1]) > int(c.HighBase)+12 {
			chord = chord[:len(chord)-1]
		}
		chords = append(chords, chord)
	}

	// sequence of steps; each step is a list of notes played together
	var steps [][]uint8
	switch c.Pattern {
	case PatternChordFull, PatternChordArp:
		add := func(seq [][]uint8) [][]uint8 { return seq }
		fwd := append([][]uint8{}, chords...)
		switch c.Dir {
		case DirUp:
			steps = add(fwd)
		case DirDown:
			rev := make([][]uint8, len(fwd))
			for i, ch := range fwd {
				rev[len(fwd)-1-i] = ch
			}
			steps = add(rev)
		default: // up then down
			rev := make([][]uint8, len(fwd))
			for i, ch := range fwd {
				rev[len(fwd)-1-i] = ch
			}
			if len(rev) > 0 {
				rev = rev[1:] // avoid repeating the top chord
			}
			steps = append(fwd, rev...)
		}
	default: // scale run
		notes := append([]uint8{}, scaleNotes...)
		switch c.Dir {
		case DirUp:
			steps = toSteps(notes)
		case DirDown:
			rev := make([]uint8, len(notes))
			for i, n := range notes {
				rev[len(notes)-1-i] = n
			}
			steps = toSteps(rev)
		default:
			rev := make([]uint8, len(notes))
			for i, n := range notes {
				rev[len(notes)-1-i] = n
			}
			if len(rev) > 0 {
				rev = rev[1:]
			}
			steps = append(toSteps(notes), toSteps(rev)...)
		}
	}

	s := &Song{
		Name:    c.Describe(),
		PPQ:     ppq,
		tempos:  []tempoPoint{{0, usPerQuarter}},
		BaseBPM: c.BPM,
		Loop:    true,
	}
	var tick uint32
	for _, step := range steps {
		var stepDur uint32 // length of one step (the beat is split for arps)
		switch c.Pattern {
		case PatternChordArp:
			stepDur = beat / uint32(len(step))
		case PatternScale:
			stepDur = beat / 2 // eighth notes
		default:
			stepDur = beat // full chord for one beat
		}
		for i, n := range step {
			start := tick
			if c.Pattern == PatternChordArp {
				start = tick + stepDur*uint32(i) // arp slots inside the beat
			}
			s.Events = append(s.Events,
				Event{Tick: start, Msg: []byte{0x90 | c.Channel, n, c.Velocity}},
				Event{Tick: start + stepDur, Msg: []byte{0x80 | c.Channel, n, 0}},
			)
		}
		if c.Pattern == PatternChordArp {
			tick += beat // the arp fills the whole beat
		} else {
			tick += stepDur
		}
	}
	// recompute end tick
	for _, ev := range s.Events {
		if ev.Tick > s.endTick {
			s.endTick = ev.Tick
		}
	}
	return s
}

func toSteps(notes []uint8) [][]uint8 {
	out := make([][]uint8, len(notes))
	for i, n := range notes {
		out[i] = []uint8{n}
	}
	return out
}

func contains(intervals [7]int, semis int) bool {
	for _, iv := range intervals {
		if iv == semis {
			return true
		}
	}
	return false
}

// AutoDuration is a helper for the GUI/tests: duration of one pass.
func (c AutoConfig) AutoDuration() time.Duration {
	return c.Song().Duration()
}
