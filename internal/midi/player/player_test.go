package player

import (
	"sync"
	"testing"
	"time"

	"gitlab.com/gomidi/midi/v2/smf"
)

// fakeSender records all sent messages with timestamps.
type fakeSender struct {
	mu   sync.Mutex
	msgs [][]byte
}

func (f *fakeSender) Send(msg []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.msgs = append(f.msgs, append([]byte(nil), msg...))
	return nil
}

func (f *fakeSender) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.msgs)
}

func (f *fakeSender) all() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]byte(nil), f.msgs...)
}

// testSong builds a song with a simple tempo map: 120 BPM, PPQ 480,
// quarter-note notes C4, E4, G4 starting at ticks 0, 480, 960.
func testSong() *Song {
	return &Song{
		Name:   "test",
		PPQ:    480,
		tempos: []tempoPoint{{0, 500000}}, // 120 BPM
		Events: []Event{
			{Tick: 0, Msg: []byte{0x90, 60, 100}},
			{Tick: 480, Msg: []byte{0x80, 60, 0}},
			{Tick: 480, Msg: []byte{0x90, 64, 100}},
			{Tick: 960, Msg: []byte{0x80, 64, 0}},
			{Tick: 960, Msg: []byte{0x90, 67, 100}},
			{Tick: 1440, Msg: []byte{0x80, 67, 0}},
		},
		endTick: 1440,
		BaseBPM: 120,
	}
}

func TestSongDurationAndTickAt(t *testing.T) {
	s := testSong()
	if d := s.Duration(); d != 3*500*time.Millisecond {
		t.Fatalf("duration = %v, want 1.5s", d)
	}
	if tick := s.TickAt(500 * time.Millisecond); tick != 480 {
		t.Fatalf("TickAt(500ms) = %d, want 480", tick)
	}
	if d := s.DurationAt(960); d != time.Second {
		t.Fatalf("DurationAt(960) = %v, want 1s", d)
	}
}

func TestSongTempoMap(t *testing.T) {
	s := testSong()
	s.tempos = []tempoPoint{{0, 500000}, {960, 250000}} // 240 BPM from tick 960
	// ticks 0..960 at 120 BPM = 1s, ticks 960..1440 at 240 BPM = 0.25s
	if d := s.Duration(); d != 1250*time.Millisecond {
		t.Fatalf("duration = %v, want 1.25s", d)
	}
	// 0.1s past the tempo change at 240 BPM = 100000us * 480 / 250000 = 192 ticks
	if tick := s.TickAt(1100 * time.Millisecond); tick != 960+192 {
		t.Fatalf("TickAt(1.1s) = %d, want 1152", tick)
	}
	if bpm := s.BPMAt(1000); bpm != 240 {
		t.Fatalf("BPMAt(1000) = %v, want 240", bpm)
	}
}

func TestPlaySendsEventsAndStops(t *testing.T) {
	fs := &fakeSender{}
	p := New(fs)
	defer p.Close()
	p.SetSong(testSong())
	p.Play()
	// wait until the song ended (1.5s at factor 1)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if p.State() == Stopped {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if p.State() != Stopped {
		t.Fatalf("state = %v, want stopped", p.State())
	}
	msgs := fs.all()
	// 6 note events + all-notes-off CCs from the initial Stop in SetSong
	if len(msgs) < 6 {
		t.Fatalf("sent %d messages, want at least the 6 note events", len(msgs))
	}
	var firstOn []byte
	for _, m := range msgs {
		if m[0]&0xF0 == 0x90 && m[2] > 0 {
			firstOn = m
			break
		}
	}
	if firstOn == nil || firstOn[1] != 60 || firstOn[2] != 100 {
		t.Fatalf("first note on = % X, want 90 3C 64", firstOn)
	}
	pos, total := p.Position()
	if pos != total || total != 1500*time.Millisecond {
		t.Fatalf("pos=%v total=%v, want 1.5s/1.5s", pos, total)
	}
}

func TestPauseResumeSeekStop(t *testing.T) {
	fs := &fakeSender{}
	p := New(fs)
	defer p.Close()
	p.SetSong(testSong())

	p.Play()
	time.Sleep(100 * time.Millisecond)
	p.Pause()
	if p.State() != Paused {
		t.Fatalf("state = %v, want paused", p.State())
	}
	pos1, _ := p.Position()
	if pos1 <= 0 || pos1 >= 1500*time.Millisecond {
		t.Fatalf("pos after pause = %v", pos1)
	}
	n := fs.count()
	time.Sleep(300 * time.Millisecond)
	if fs.count() != n {
		t.Fatalf("messages sent while paused")
	}
	p.Play() // resume
	time.Sleep(50 * time.Millisecond)
	p.Seek(-10 * time.Second) // clamp to 0
	pos, _ := p.Position()
	if pos != 0 {
		t.Fatalf("pos after seek back = %v, want 0", pos)
	}
	p.SeekTo(1000 * time.Millisecond)
	pos, _ = p.Position()
	if pos != time.Second {
		t.Fatalf("pos after SeekTo(1s) = %v", pos)
	}
	p.Stop()
	if p.State() != Stopped {
		t.Fatalf("state = %v, want stopped", p.State())
	}
	pos, _ = p.Position()
	if pos != 0 {
		t.Fatalf("pos after stop = %v, want 0", pos)
	}
}

func TestTempoFactorAndTap(t *testing.T) {
	fs := &fakeSender{}
	p := New(fs)
	defer p.Close()
	p.SetSong(testSong())
	p.SetTempoFactor(2)
	if f := p.TempoFactor(); f != 2 {
		t.Fatalf("factor = %v, want 2", f)
	}
	if bpm := p.BPM(); bpm != 240 {
		t.Fatalf("BPM = %v, want 240", bpm)
	}
	// tap at 120 BPM (500ms interval) -> factor 1
	base := time.Now()
	p.TapAt(base)
	p.TapAt(base.Add(500 * time.Millisecond))
	p.TapAt(base.Add(1000 * time.Millisecond))
	if f := p.TempoFactor(); f < 0.9 || f > 1.1 {
		t.Fatalf("factor after tapping 120 BPM = %v, want ~1", f)
	}
	// clamp
	p.SetTempoFactor(100)
	if f := p.TempoFactor(); f != 4 {
		t.Fatalf("factor = %v, want clamped to 4", f)
	}
}

// TestPlayWithTempoFactorBelowOne is a regression test for issue #38:
// with a factor in (0, 1), time.Duration(factor) truncated to 0 and the
// engine panicked with "integer divide by zero" when play was pressed.
func TestPlayWithTempoFactorBelowOne(t *testing.T) {
	for _, factor := range []float64{0.5, 0.25} {
		fs := &fakeSender{}
		p := New(fs)
		// A minor, chord arpeggio up/down, as in the issue report
		c := DefaultAutoConfig()
		c.Root = 9
		c.Minor = true
		c.Pattern = PatternChordArp
		c.Dir = DirUpDown
		p.SetSong(c.Song())
		p.SetTempoFactor(factor)
		p.Play()
		// the engine goroutine panics crash the test binary, so reaching
		// this point already proves the fix; also require a note-on
		deadline := time.Now().Add(2 * time.Second)
		sent := false
		for time.Now().Before(deadline) && !sent {
			for _, m := range fs.all() {
				if m[0]&0xF0 == 0x90 && m[2] > 0 {
					sent = true
					break
				}
			}
			if !sent {
				time.Sleep(10 * time.Millisecond)
			}
		}
		p.Stop()
		p.Close()
		if !sent {
			t.Fatalf("factor %v: no note-on sent, engine did not run", factor)
		}
	}
}

func TestAutoConfigSong(t *testing.T) {
	c := DefaultAutoConfig()
	s := c.Song()
	if len(s.Events) == 0 {
		t.Fatal("no events generated")
	}
	if !s.Loop {
		t.Fatal("auto song should loop")
	}
	// every note on must have a matching note off at a later tick
	on := map[uint8]uint32{}
	for _, ev := range s.Events {
		switch ev.Msg[0] & 0xF0 {
		case 0x90:
			on[ev.Msg[1]] = ev.Tick
		case 0x80:
			start, ok := on[ev.Msg[1]]
			if !ok || ev.Tick <= start {
				t.Fatalf("note off for %d without note on or wrong order", ev.Msg[1])
			}
			delete(on, ev.Msg[1])
		}
	}
	// C major scale, C3..C5: notes C D E F G A B C ... all in scale
	for _, ev := range s.Events {
		if ev.Msg[0]&0xF0 != 0x90 {
			continue
		}
		semis := ((int(ev.Msg[1]) - 0) % 12 + 12) % 12
		if !contains(majorIntervals, semis) {
			t.Fatalf("note %d (%s) not in C major", ev.Msg[1], NoteName(ev.Msg[1]))
		}
		if int(ev.Msg[1]) < int(c.LowBase) || int(ev.Msg[1]) > int(c.HighBase)+12 {
			t.Fatalf("note %d out of range %d..%d", ev.Msg[1], c.LowBase, c.HighBase+12)
		}
	}
	if d := s.Duration(); d <= 0 {
		t.Fatalf("duration = %v", d)
	}
	if c.Describe() == "" {
		t.Fatal("empty description")
	}
}

func TestAutoScaleDownMinor(t *testing.T) {
	c := DefaultAutoConfig()
	c.Root = 9 // A
	c.Minor = true
	c.Pattern = PatternScale
	c.Dir = DirDown
	c.LowBase, c.HighBase = 57, 69 // A3..A4
	s := c.Song()
	// collect note ons in order
	var notes []uint8
	for _, ev := range s.Events {
		if ev.Msg[0]&0xF0 == 0x90 {
			notes = append(notes, ev.Msg[1])
		}
	}
	// A minor down from A4: A G F E D C B(A3?) ... first note should be the highest = 69
	if len(notes) == 0 || notes[0] != 69 {
		t.Fatalf("first note = %v, want [69 ...]", notes)
	}
	for i := 1; i < len(notes); i++ {
		if notes[i] >= notes[i-1] {
			t.Fatalf("not descending at %d: %v", i, notes)
		}
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.mid"
	out := smf.NewSMF1()
	out.TimeFormat = smf.MetricTicks(480)
	tr := smf.Track{}
	tr.Add(0, smf.MetaTempo(120))
	tr.Add(0, []byte{0x90, 60, 100})
	tr.Add(480, []byte{0x80, 60, 0})
	tr.Add(0, []byte{0x90, 64, 100})
	tr.Add(480, []byte{0x80, 64, 0})
	tr.Close(0)
	if err := out.Add(tr); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	s, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.PPQ != 480 {
		t.Fatalf("PPQ = %d, want 480", s.PPQ)
	}
	if d := s.Duration(); d != time.Second {
		t.Fatalf("duration = %v, want 1s", d)
	}
	if len(s.Events) != 4 {
		t.Fatalf("events = %d, want 4 (meta tempo dropped)", len(s.Events))
	}
	if s.BaseBPM != 120 {
		t.Fatalf("BaseBPM = %v, want 120", s.BaseBPM)
	}
}
