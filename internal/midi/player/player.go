package player

import (
	"math"
	"sort"
	"sync"
	"time"
)

// Sender is the MIDI output the player sends to (implemented by
// midi.Device via Send, or wired through the jv1080 client).
type Sender interface {
	Send(msg []byte) error
}

// State is the transport state of the player.
type State int

const (
	Stopped State = iota
	Playing
	Paused
)

func (s State) String() string {
	switch s {
	case Playing:
		return "playing"
	case Paused:
		return "paused"
	default:
		return "stopped"
	}
}

// noteKey identifies an active note (channel, note).
type noteKey struct {
	ch, note uint8
}

// Player plays a Song on a Sender. All transport methods are safe to
// call from any goroutine (typically the GUI goroutine); the engine
// goroutine sends the note events. OnChange, when set, is called after
// every state change and every sent event batch so the GUI can redraw.
type Player struct {
	mu      sync.Mutex
	sender  Sender
	song    *Song
	state   State
	pos     time.Duration // song position (at factor 1) at anchor time
	anchor  time.Time     // wall clock when pos was last exact
	factor  float64       // tempo factor, 1 = as written in the song
	cursor  int           // index of the next event to play
	active  map[noteKey]bool
	taps    []time.Time
	wake    chan struct{}
	done    chan struct{}
	quit    bool
	started bool

	// OnChange is called (from the engine goroutine) whenever the state
	// or position changed; it must be non-blocking.
	OnChange func()
}

// New returns a player without a sender; set one with SetSender before
// playing (a nil sender plays silently, e.g. without a connected device).
func New(sender Sender) *Player {
	return &Player{
		sender: sender,
		state:  Stopped,
		factor: 1,
		active: make(map[noteKey]bool),
		wake:   make(chan struct{}),
		done:   make(chan struct{}),
	}
}

// SetSender installs or replaces the MIDI output.
func (p *Player) SetSender(s Sender) {
	p.mu.Lock()
	p.sender = s
	p.mu.Unlock()
}

// SetSong installs a new song and stops playback. Name is shown by the
// GUI; pass the song's Name when already set.
func (p *Player) SetSong(s *Song) {
	p.Stop()
	p.mu.Lock()
	p.song = s
	p.cursor = 0
	p.mu.Unlock()
	p.signal()
}

// Song returns the current song (may be nil).
func (p *Player) Song() *Song {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.song
}

// State returns the transport state.
func (p *Player) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// Position returns the current position and the total duration. While
// playing, the position advances continuously with wall clock time.
func (p *Player) Position() (pos, total time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.song == nil {
		return 0, 0
	}
	return p.effectivePosLocked(), p.song.Duration()
}

// effectivePosLocked returns the position at the current wall clock time.
func (p *Player) effectivePosLocked() time.Duration {
	if p.state != Playing {
		return p.pos
	}
	pos := p.pos + time.Duration(float64(time.Since(p.anchor))*p.factor)
	if total := p.song.Duration(); pos > total {
		pos = total
	}
	return pos
}

// reanchorLocked makes the current wall clock position the new exact
// anchor (used when the tempo factor changes while playing).
func (p *Player) reanchorLocked() {
	p.pos = p.effectivePosLocked()
	p.anchor = time.Now()
}

// TempoFactor returns the current tempo factor (1 = original tempo).
func (p *Player) TempoFactor() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.factor
}

// BPM returns the effective playback tempo in beats per minute.
func (p *Player) BPM() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.song == nil {
		return 0
	}
	return p.song.BPMAt(p.song.TickAt(p.effectivePosLocked())) * p.factor
}

// Play starts or resumes playback.
func (p *Player) Play() {
	p.mu.Lock()
	if p.song == nil || p.state == Playing {
		p.mu.Unlock()
		return
	}
	p.state = Playing
	p.anchor = time.Now()
	p.scanLocked()
	p.startLocked()
	p.mu.Unlock()
	p.signal()
}

// Pause pauses playback and releases all notes.
func (p *Player) Pause() {
	p.mu.Lock()
	if p.state != Playing {
		p.mu.Unlock()
		return
	}
	p.pos = p.effectivePosLocked()
	p.anchor = time.Now()
	p.state = Paused
	p.allNotesOffLocked()
	p.mu.Unlock()
	p.signal()
}

// Stop stops playback and rewinds to the beginning.
func (p *Player) Stop() {
	p.mu.Lock()
	p.state = Stopped
	p.pos = 0
	p.anchor = time.Now()
	p.allNotesOffLocked()
	p.mu.Unlock()
	p.signal()
}

// Seek moves the playback position by delta (may be negative), clamped
// to the song, and releases all notes.
func (p *Player) Seek(delta time.Duration) {
	p.mu.Lock()
	if p.song == nil {
		p.mu.Unlock()
		return
	}
	if p.state == Playing {
		p.pos = p.effectivePosLocked()
	}
	p.pos += delta
	p.anchor = time.Now()
	p.clampLocked()
	p.scanLocked()
	p.allNotesOffLocked()
	p.mu.Unlock()
	p.signal()
}

// SeekTo sets the absolute playback position, clamped to the song.
func (p *Player) SeekTo(pos time.Duration) {
	p.mu.Lock()
	if p.song == nil {
		p.mu.Unlock()
		return
	}
	if p.state == Playing {
		p.pos = p.effectivePosLocked()
	}
	p.pos = pos
	p.anchor = time.Now()
	p.clampLocked()
	p.scanLocked()
	p.allNotesOffLocked()
	p.mu.Unlock()
	p.signal()
}

// SetTempoFactor sets the tempo factor (1 = original tempo, 2 = twice
// as fast). The position is kept.
func (p *Player) SetTempoFactor(f float64) {
	if math.IsNaN(f) || f < 0.25 {
		f = 0.25
	}
	if f > 4 {
		f = 4
	}
	p.mu.Lock()
	if p.state == Playing {
		p.reanchorLocked()
	}
	p.factor = f
	p.mu.Unlock()
	p.signal()
}

// Tap registers a tap-tempo tap at the current time.
func (p *Player) Tap() { p.TapAt(time.Now()) }

// TapAt registers a tap-tempo tap at the given time. From the average
// interval of the last taps (within 2 s) the tempo factor is set so
// that the effective BPM matches the tapped BPM.
func (p *Player) TapAt(now time.Time) {
	p.mu.Lock()
	p.taps = append(p.taps, now)
	if len(p.taps) > 4 {
		p.taps = p.taps[len(p.taps)-4:]
	}
	if len(p.taps) >= 2 && p.song != nil {
		first, last := p.taps[0], p.taps[len(p.taps)-1]
		d := last.Sub(first)
		if d > 0 && d < 2*time.Second {
			bpm := 60 * float64(len(p.taps)-1) / d.Seconds()
			if p.state == Playing {
				p.reanchorLocked()
			}
			base := p.song.BPMAt(p.song.TickAt(p.pos))
			if base > 0 {
				p.factor = bpm / base
				if p.factor < 0.25 {
					p.factor = 0.25
				}
				if p.factor > 4 {
					p.factor = 4
				}
			}
		}
	}
	p.mu.Unlock()
	p.signal()
}

// Close stops the engine goroutine.
func (p *Player) Close() {
	p.mu.Lock()
	if p.quit {
		p.mu.Unlock()
		return
	}
	p.quit = true
	close(p.done)
	p.allNotesOffLocked()
	p.mu.Unlock()
}

func (p *Player) clampLocked() {
	if p.song == nil {
		p.pos = 0
		return
	}
	total := p.song.Duration()
	if p.pos < 0 {
		p.pos = 0
	}
	if p.pos > total {
		p.pos = total
	}
}

// signal wakes the engine goroutine.
func (p *Player) signal() {
	p.mu.Lock()
	close(p.wake)
	p.wake = make(chan struct{})
	p.mu.Unlock()
	p.notify()
}

func (p *Player) notify() {
	if p.OnChange != nil {
		p.OnChange()
	}
}

// startLocked makes sure the engine goroutine runs.
func (p *Player) startLocked() {
	if p.started {
		return
	}
	p.started = true
	go p.engine()
}

// engine is the playback goroutine: it waits for the next event and
// sends it at the right time. p.cursor is the index of the next event
// to play; it is recomputed from the position whenever playback (re)starts
// or the position is moved, and incremented after each sent event.
func (p *Player) engine() {
	for {
		p.mu.Lock()
		if p.quit {
			p.mu.Unlock()
			return
		}
		if p.state != Playing || p.song == nil {
			wake := p.wake
			p.mu.Unlock()
			select {
			case <-wake:
				continue
			case <-p.done:
				return
			}
		}
		if p.cursor >= len(p.song.Events) {
			// end of song
			total := p.song.Duration()
			if p.song.Loop && p.state == Playing {
				p.pos = 0
				p.anchor = time.Now()
				p.cursor = 0
				p.mu.Unlock()
				p.notify()
				continue
			}
			p.pos = total
			p.anchor = time.Now()
			p.state = Stopped
			p.allNotesOffLocked()
			p.mu.Unlock()
			p.notify()
			continue
		}
		ev := p.song.Events[p.cursor]
		wait := p.song.DurationAt(ev.Tick) - p.effectivePosLocked()
		// divide in float space: time.Duration(p.factor) truncates any
		// factor in (0, 1) to 0 and would cause an integer divide by zero
		f := p.factor
		if f <= 0 || math.IsNaN(f) {
			f = 1
		}
		wait = time.Duration(float64(wait) / f)
		if wait < 0 {
			wait = 0
		}
		wake := p.wake
		p.mu.Unlock()

		t := time.NewTimer(wait)
		select {
		case <-t.C:
			p.mu.Lock()
			if p.state != Playing || p.quit {
				p.mu.Unlock()
				continue
			}
			p.pos = p.song.DurationAt(ev.Tick)
			p.anchor = time.Now()
			p.sendLocked(ev.Msg)
			p.cursor++
			p.mu.Unlock()
			p.notify()
		case <-wake:
			t.Stop()
		case <-p.done:
			t.Stop()
			return
		}
	}
}

// scanLocked recomputes the event cursor from the current position: the
// first event at or after the position's tick (events at the exact seek
// position are replayed).
func (p *Player) scanLocked() {
	if p.song == nil {
		p.cursor = 0
		return
	}
	tick := p.song.TickAt(p.pos)
	p.cursor = sort.Search(len(p.song.Events), func(i int) bool {
		return p.song.Events[i].Tick >= tick
	})
}

// sendLocked sends one raw message and tracks active notes.
func (p *Player) sendLocked(msg []byte) {
	if p.sender == nil || len(msg) == 0 {
		return
	}
	switch msg[0] & 0xF0 {
	case 0x90:
		key := noteKey{msg[0] & 0x0F, msg[1]}
		if msg[2] > 0 {
			p.active[key] = true
		} else {
			delete(p.active, key)
		}
	case 0x80:
		delete(p.active, noteKey{msg[0] & 0x0F, msg[1]})
	}
	_ = p.sender.Send(msg)
}

// allNotesOffLocked releases all active notes and sends all-notes-off
// control changes on all 16 channels.
func (p *Player) allNotesOffLocked() {
	for key := range p.active {
		p.sendLocked([]byte{0x80 | key.ch, key.note, 0})
	}
	p.active = make(map[noteKey]bool)
	if p.sender == nil {
		return
	}
	for ch := uint8(0); ch < 16; ch++ {
		_ = p.sender.Send([]byte{0xB0 | ch, 123, 0}) // all notes off
		_ = p.sender.Send([]byte{0xB0 | ch, 120, 0}) // all sound off
	}
}
