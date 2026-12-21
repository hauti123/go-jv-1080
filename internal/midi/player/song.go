// Package player implements playback of Standard MIDI Files and of
// generated note sequences (auto-play scales/chords) on a MIDI output.
// It sits at the MIDI layer: the GUI hands it a Sender (usually the
// device connection via the jv1080 client) and a Song, and calls the
// transport controls (play/pause/stop/seek/tempo) from its event loop.
package player

import (
	"fmt"
	"sort"
	"time"

	"gitlab.com/gomidi/midi/v2/smf"
)

// Event is one playable MIDI message at an absolute tick of the song.
type Event struct {
	Tick uint32
	Msg  []byte // raw wire bytes (channel voice message or SysEx)
}

// tempoPoint is one entry of the song's tempo map.
type tempoPoint struct {
	tick         uint32
	usPerQuarter int64
}

// Song is a flat, time-ordered sequence of MIDI events with a tempo map.
// It is either loaded from a Standard MIDI File (LoadFile) or generated
// (see autoplay.go).
type Song struct {
	Name   string
	Events []Event // sorted by tick
	PPQ    uint32  // pulses (ticks) per quarter note

	tempos  []tempoPoint // sorted by tick, first entry at tick 0
	endTick uint32

	// BaseBPM is the tempo of the song at factor 1 (the first tempo
	// of the tempo map, 120 for generated songs unless configured).
	BaseBPM float64
	// Loop restarts playback at the beginning when the end is reached
	// (used for the auto-play mode); file playback stops at the end.
	Loop bool
}

// LoadFile reads a Standard MIDI File and flattens all tracks into a
// single event list (channel voice messages and SysEx are kept, meta
// events except tempo are dropped; tempo meta events build the tempo
// map).
func LoadFile(path string) (*Song, error) {
	f, err := smf.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("player: cannot read %s: %w", path, err)
	}
	mt, ok := f.TimeFormat.(smf.MetricTicks)
	if !ok {
		return nil, fmt.Errorf("player: %s: SMPTE time format not supported", path)
	}
	s := &Song{PPQ: uint32(mt.Resolution()), tempos: []tempoPoint{{0, 500000}}, BaseBPM: 120}
	for _, track := range f.Tracks {
		var abs uint32
		for _, ev := range track {
			abs += ev.Delta
			msg := ev.Message.Bytes()
			if len(msg) > 0 && msg[0] == 0xFF && len(msg) >= 6 && msg[1] == 0x51 && msg[2] == 3 {
				us := int64(msg[3])<<16 | int64(msg[4])<<8 | int64(msg[5])
				if us > 0 {
					s.tempos = append(s.tempos, tempoPoint{abs, us})
				}
				continue
			}
			if ev.Message.IsPlayable() {
				s.Events = append(s.Events, Event{Tick: abs, Msg: append([]byte(nil), msg...)})
			}
			if abs > s.endTick {
				s.endTick = abs
			}
		}
	}
	sort.SliceStable(s.Events, func(i, j int) bool { return s.Events[i].Tick < s.Events[j].Tick })
	sort.SliceStable(s.tempos, func(i, j int) bool { return s.tempos[i].tick < s.tempos[j].tick })
	if len(s.tempos) > 0 && s.tempos[0].tick != 0 {
		s.tempos = append([]tempoPoint{{0, 500000}}, s.tempos...)
	}
	if len(s.tempos) > 0 {
		s.BaseBPM = 60000000 / float64(s.tempos[0].usPerQuarter)
	}
	return s, nil
}

// Duration returns the total length of the song at tempo factor 1.
func (s *Song) Duration() time.Duration { return s.DurationAt(s.endTick) }

// DurationAt converts an absolute tick to a duration at factor 1 using
// the tempo map.
func (s *Song) DurationAt(tick uint32) time.Duration {
	if tick == 0 {
		return 0
	}
	var us int64
	prevTick := uint32(0)
	prevUs := s.tempos[0].usPerQuarter
	for _, tp := range s.tempos {
		if tp.tick >= tick {
			break
		}
		us += int64(tp.tick-prevTick) * prevUs / int64(s.PPQ)
		prevTick, prevUs = tp.tick, tp.usPerQuarter
	}
	us += int64(tick-prevTick) * prevUs / int64(s.PPQ)
	return time.Duration(us) * time.Microsecond
}

// TickAt converts a duration at factor 1 back to an absolute tick using
// the tempo map.
func (s *Song) TickAt(d time.Duration) uint32 {
	us := d.Microseconds()
	if us <= 0 {
		return 0
	}
	var prevTick uint32
	prevUs := s.tempos[0].usPerQuarter
	acc := int64(0)
	for _, tp := range s.tempos {
		seg := int64(tp.tick-prevTick) * prevUs / int64(s.PPQ)
		if acc+seg >= us {
			return prevTick + uint32((us-acc)*int64(s.PPQ)/prevUs)
		}
		acc += seg
		prevTick, prevUs = tp.tick, tp.usPerQuarter
	}
	return prevTick + uint32((us-acc)*int64(s.PPQ)/prevUs)
}

// BPMAt returns the song tempo (factor 1) at the given tick.
func (s *Song) BPMAt(tick uint32) float64 {
	bpm := 120.0
	for _, tp := range s.tempos {
		if tp.tick > tick {
			break
		}
		bpm = 60000000 / float64(tp.usPerQuarter)
	}
	return bpm
}
