package jv1080

import (
	"fmt"
	"sync"
	"time"

	"go-jv-1080/internal/midi"
	"go-jv-1080/internal/midi/controlchange"
	"go-jv-1080/internal/midi/message"
	"go-jv-1080/internal/util"
)

// DefaultTimeout is the default time to wait for the device to answer a
// data request.
const DefaultTimeout = 2 * time.Second

// Client is a high level API to control a JV-1080 over a MIDI device
// connection. It supports reading full dumps of the user banks, reading
// single patches and performances, updating single parameters and
// triggering the storing of a changed user patch or performance.
type Client struct {
	dev      *midi.Device
	deviceID uint8
	timeout  time.Duration

	mu       sync.Mutex
	paramCbs []func(key string, value any)

	// reqMu serializes RQ1/DT1 round trips: the JV-1080 answers data
	// requests one at a time, and concurrent requests would queue up
	// on the device and hit the timeout (making the GUI unresponsive).
	reqMu sync.Mutex
}

// NewClient returns a client talking to the device with the given device
// ID (0x10 = factory default, unit 17). The client listens on the device
// for unsolicited parameter changes (see OnParameterChange).
func NewClient(dev *midi.Device, deviceID uint8) *Client {
	c := &Client{dev: dev, deviceID: deviceID, timeout: DefaultTimeout}
	dev.RegisterCallback(c.handleDeviceMessage)
	return c
}

// SetTimeout sets the timeout for data requests.
func (c *Client) SetTimeout(d time.Duration) { c.timeout = d }

// DeviceID returns the device ID the client talks to.
func (c *Client) DeviceID() uint8 { return c.deviceID }

// request sends an RQ1 and waits for the DT1 answer. Requests are
// serialized (reqMu): concurrent RQ1s would queue on the device and
// could time out even though the device is alive.
func (c *Client) request(addr message.Address, size int) (message.DataSet, error) {
	c.reqMu.Lock()
	defer c.reqMu.Unlock()
	req := message.DataRequest{DeviceID: c.deviceID, Address: addr, Size: size}
	return c.dev.Request(req, c.timeout, func(ds message.DataSet) bool {
		return len(ds.Data) == size
	})
}

// sendDataSet writes a data block to the device.
func (c *Client) sendDataSet(addr message.Address, data []byte) error {
	return c.dev.SendMessage(message.DataSet{DeviceID: c.deviceID, Address: addr, Data: data})
}

// Identity sends an identity request and returns the device's reply.
func (c *Client) Identity() (message.IdentityReply, error) {
	return c.dev.RequestIdentity(c.deviceID, c.timeout)
}

// patchSelect returns the bank select MSB/LSB and the program change value
// for selecting patch number of a bank on a channel. Expansion boards hold
// 256 patches: numbers 129-256 live in the board's second half and are
// selected with LSB+1 (see the bank select table in doc/jv-1080-midi.md).
func patchSelect(bank Bank, number int) (msb, lsb, program uint8) {
	msb, lsb = bank.bankSelect()
	if IsExpansionBank(bank) && number > PatchCount {
		lsb++
		number -= PatchCount
	}
	return msb, lsb, uint8(util.Clamp(number, 1, PatchCount) - 1)
}

// SelectPatch sends bank select (CC0/CC32) and program change to select a
// patch (number 1-128, or 1-256 on expansion boards) on the given channel
// (0-15).
func (c *Client) SelectPatch(channel uint8, bank Bank, number int) error {
	msb, lsb, program := patchSelect(bank, number)
	if err := c.dev.SendMessage(controlchange.NewBankSelect(channel, msb, lsb)); err != nil {
		return err
	}
	return c.dev.SendMessage(message.ProgramChange{Channel: channel, Program: program})
}

// SelectPerformance sends bank select and program change to select a
// performance on the control channel (0-15).
func (c *Client) SelectPerformance(channel uint8, bank Bank, number int) error {
	msb, lsb := bank.performanceBankSelect()
	if err := c.dev.SendMessage(controlchange.NewBankSelect(channel, msb, lsb)); err != nil {
		return err
	}
	return c.dev.SendMessage(message.ProgramChange{Channel: channel, Program: uint8(util.Clamp(number, 1, 32) - 1)})
}

// ReadPatch reads a single patch into the patch-mode temporary patch
// buffer and returns it. The number is 1-128.
func (c *Client) ReadPatch(bank Bank, number int) (*Patch, error) {
	if err := c.SelectPatch(0, bank, number); err != nil {
		return nil, err
	}
	// Wait for the device to load the patch into the temporary patch
	// before reading it back.
	time.Sleep(200 * time.Millisecond)
	return c.ReadTemporaryPatch()
}

// ReadTemporaryPatch reads the patch-mode temporary patch (common block
// plus four tones).
func (c *Client) ReadTemporaryPatch() (*Patch, error) {
	area := TemporaryPatchArea()
	p := NewPatch(area)
	addr, size := patchCommonBlock(area)
	ds, err := c.request(addr, size)
	if err != nil {
		return nil, fmt.Errorf("jv1080: read patch common: %w", err)
	}
	copy(p.Common, ds.Data)
	for t := 1; t <= 4; t++ {
		addr, size := patchToneBlock(area, t)
		ds, err := c.request(addr, size)
		if err != nil {
			return nil, fmt.Errorf("jv1080: read patch tone %d: %w", t, err)
		}
		copy(p.Tones[t-1], ds.Data)
	}
	return p, nil
}

// ReadUserPatch reads a user patch (number 1-128) directly from the user
// memory area.
func (c *Client) ReadUserPatch(number int) (*Patch, error) {
	area := userPatchArea(number)
	p := NewPatch(area)
	addr, size := patchCommonBlock(area)
	ds, err := c.request(addr, size)
	if err != nil {
		return nil, fmt.Errorf("jv1080: read user patch %d common: %w", number, err)
	}
	copy(p.Common, ds.Data)
	for t := 1; t <= 4; t++ {
		addr, size := patchToneBlock(area, t)
		ds, err := c.request(addr, size)
		if err != nil {
			return nil, fmt.Errorf("jv1080: read user patch %d tone %d: %w", number, t, err)
		}
		copy(p.Tones[t-1], ds.Data)
	}
	return p, nil
}

// ReadPatchName reads only the 12-byte name of a patch directly from its
// memory area and returns it. Only the user and card banks have a
// readable patch name area; preset, GM and expansion patches are
// addressed through the temporary patch after a program change (their
// factory names are available via BankPatchName instead).
func (c *Client) ReadPatchName(bank Bank, number int) (string, error) {
	area, ok := patchNameArea(bank, number)
	if !ok {
		return "", fmt.Errorf("jv1080: bank %s has no readable patch name area", bank)
	}
	ds, err := c.request(area, 12)
	if err != nil {
		return "", fmt.Errorf("jv1080: read %s patch %d name: %w", bank, number, err)
	}
	return decodeName(ds.Data), nil
}

// patchNameArea returns the address of the 12-byte name of a patch in a
// bank whose patches can be read directly (user and card banks).
func patchNameArea(bank Bank, number int) (message.Address, bool) {
	switch bank {
	case BankUser:
		return userPatchArea(number), true
	case BankCardA, BankCardB:
		return message.Address{areaCardPatch, byte(number - 1), 0x00, 0x00}, true
	}
	return message.Address{}, false
}

// ReadPerformanceName reads only the 12-byte name of a performance
// directly from its memory area (user and card banks only; preset, GM and
// expansion performances are addressed through the temporary performance
// after a program change).
func (c *Client) ReadPerformanceName(bank Bank, number int) (string, error) {
	var area message.Address
	switch bank {
	case BankUser:
		area = userPerformanceArea(number)
	case BankCardA, BankCardB:
		area = message.Address{areaCardPerformance, byte(number - 1), 0x00, 0x00}
	default:
		return "", fmt.Errorf("jv1080: bank %s has no readable performance name area", bank)
	}
	ds, err := c.request(area, 12)
	if err != nil {
		return "", fmt.Errorf("jv1080: read %s performance %d name: %w", bank, number, err)
	}
	return decodeName(ds.Data), nil
}

// DumpUserPatchBank reads all 128 user patches (the full user patch bank).
func (c *Client) DumpUserPatchBank() ([]*Patch, error) {
	patches := make([]*Patch, 0, 128)
	for n := 1; n <= 128; n++ {
		p, err := c.ReadUserPatch(n)
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}
	return patches, nil
}

// ReadUserPerformance reads a user performance (number 1-32) directly
// from the user memory area.
func (c *Client) ReadUserPerformance(number int) (*Performance, error) {
	area := userPerformanceArea(number)
	perf := NewPerformance(area)
	addr, size := performanceCommonBlock(area)
	ds, err := c.request(addr, size)
	if err != nil {
		return nil, fmt.Errorf("jv1080: read user performance %d common: %w", number, err)
	}
	copy(perf.Common, ds.Data)
	for n := 1; n <= 16; n++ {
		addr, size := performancePartBlock(area, n)
		ds, err := c.request(addr, size)
		if err != nil {
			return nil, fmt.Errorf("jv1080: read user performance %d part %d: %w", number, n, err)
		}
		copy(perf.Parts[n-1], ds.Data)
	}
	return perf, nil
}

// ReadTemporaryPerformance reads the temporary performance.
func (c *Client) ReadTemporaryPerformance() (*Performance, error) {
	area := TemporaryPerformanceArea()
	perf := NewPerformance(area)
	addr, size := performanceCommonBlock(area)
	ds, err := c.request(addr, size)
	if err != nil {
		return nil, fmt.Errorf("jv1080: read temporary performance common: %w", err)
	}
	copy(perf.Common, ds.Data)
	for n := 1; n <= 16; n++ {
		addr, size := performancePartBlock(area, n)
		ds, err := c.request(addr, size)
		if err != nil {
			return nil, fmt.Errorf("jv1080: read temporary performance part %d: %w", n, err)
		}
		copy(perf.Parts[n-1], ds.Data)
	}
	return perf, nil
}

// DumpUserPerformanceBank reads all 32 user performances.
func (c *Client) DumpUserPerformanceBank() ([]*Performance, error) {
	perfs := make([]*Performance, 0, 32)
	for n := 1; n <= 32; n++ {
		p, err := c.ReadUserPerformance(n)
		if err != nil {
			return nil, err
		}
		perfs = append(perfs, p)
	}
	return perfs, nil
}

// WritePatchToTemporary writes a whole patch to the patch-mode temporary
// patch buffer. Blocks larger than 128 bytes are split into packets of at
// most 128 bytes with a 20 ms pause between them, as the MIDI
// implementation requires.
func (c *Client) WritePatchToTemporary(p *Patch) error {
	if err := c.writeBlock(TemporaryPatchArea(), p.Common); err != nil {
		return err
	}
	for t := 1; t <= 4; t++ {
		if err := c.writeBlock(patchToneArea(TemporaryPatchArea(), t), p.Tones[t-1]); err != nil {
			return err
		}
	}
	return nil
}

// WritePerformanceToTemporary writes a whole performance to the temporary
// performance buffer.
func (c *Client) WritePerformanceToTemporary(p *Performance) error {
	if err := c.writeBlock(TemporaryPerformanceArea(), p.Common); err != nil {
		return err
	}
	for n := 1; n <= 16; n++ {
		addr, _ := performancePartBlock(TemporaryPerformanceArea(), n)
		if err := c.writeBlock(addr, p.Parts[n-1]); err != nil {
			return err
		}
	}
	return nil
}

// maxDataSetBytes is the maximum number of data bytes per DT1 message.
const maxDataSetBytes = 128

// writeBlock writes a block of data, splitting it into DT1 packets of at
// most 128 data bytes with a 20 ms interval between them.
func (c *Client) writeBlock(addr message.Address, data []byte) error {
	for off := 0; off < len(data); off += maxDataSetBytes {
		end := off + maxDataSetBytes
		if end > len(data) {
			end = len(data)
		}
		if err := c.sendDataSet(addr.Add(off), data[off:end]); err != nil {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil
}

// StorePatch triggers storing the patch-mode temporary patch into the
// given user patch number (1-128). The JV-1080 stores the temporary patch
// when it receives a data set for the user patch area whose address and
// size match the whole patch; the recommended way is to write the patch to
// the user area directly.
func (c *Client) StorePatch(number int, p *Patch) error {
	if number < 1 || number > 128 {
		return fmt.Errorf("jv1080: user patch number %d out of range 1-128", number)
	}
	area := userPatchArea(number)
	if err := c.writeBlock(area, p.Common); err != nil {
		return err
	}
	for t := 1; t <= 4; t++ {
		if err := c.writeBlock(patchToneArea(area, t), p.Tones[t-1]); err != nil {
			return err
		}
	}
	return nil
}

// StorePerformance stores a performance into the given user performance
// number (1-32).
func (c *Client) StorePerformance(number int, p *Performance) error {
	if number < 1 || number > 32 {
		return fmt.Errorf("jv1080: user performance number %d out of range 1-32", number)
	}
	area := userPerformanceArea(number)
	if err := c.writeBlock(area, p.Common); err != nil {
		return err
	}
	for n := 1; n <= 16; n++ {
		addr, _ := performancePartBlock(area, n)
		if err := c.writeBlock(addr, p.Parts[n-1]); err != nil {
			return err
		}
	}
	return nil
}

// PatchParameterAddress returns the SysEx address of a single patch
// parameter. For BankUser the parameter lives in the user patch number
// (1-128); for all other banks in the patch-mode temporary patch (preset,
// GM and expansion banks are read-only). The parameter is identified by
// its block ("common" or "tone"), the tone number (1-4, 0 for common) and
// the byte offset within the block.
func PatchParameterAddress(bank Bank, number int, block string, tone int, offset int) (message.Address, error) {
	var area message.Address
	if bank == BankUser {
		if number < 1 || number > 128 {
			return message.Address{}, fmt.Errorf("jv1080: user patch number %d out of range 1-128", number)
		}
		area = userPatchArea(number)
	} else {
		area = TemporaryPatchArea()
	}
	switch block {
	case "common":
		return area.Add(offset), nil
	case "tone":
		if tone < 1 || tone > 4 {
			return message.Address{}, fmt.Errorf("jv1080: tone %d out of range 1-4", tone)
		}
		return patchToneArea(area, tone).Add(offset), nil
	default:
		return message.Address{}, fmt.Errorf("jv1080: unknown patch block %q", block)
	}
}

// SetPatchParameter updates a single parameter of a patch on the device.
// For BankUser the parameter is written to the user patch number (1-128);
// for all other banks it is written to the patch-mode temporary patch
// (preset, GM and expansion banks are read-only). The parameter is
// identified by its block ("common" or "tone"), the tone number (1-4, 0
// for common) and the byte offset within the block. value holds the raw
// parameter bytes (one byte, or two nibbles for nibblized parameters such
// as the wave number).
func (c *Client) SetPatchParameter(bank Bank, number int, block string, tone int, offset int, value []byte) error {
	addr, err := PatchParameterAddress(bank, number, block, tone, offset)
	if err != nil {
		return err
	}
	return c.sendDataSet(addr, value)
}

// SetPerformanceParameter updates a single parameter of a user performance
// on the device, identified by block ("common" or "part"), part number
// (1-16, 0 for common) and byte offset within the block.
func (c *Client) SetPerformanceParameter(number int, block string, part int, offset int, value []byte) error {
	area := userPerformanceArea(number)
	var addr message.Address
	switch block {
	case "common":
		addr = area.Add(offset)
	case "part":
		if part < 1 || part > 16 {
			return fmt.Errorf("jv1080: part %d out of range 1-16", part)
		}
		paddr, _ := performancePartBlock(area, part)
		addr = paddr.Add(offset)
	default:
		return fmt.Errorf("jv1080: unknown performance block %q", block)
	}
	return c.sendDataSet(addr, value)
}

// SetParameter writes a single parameter addressed by its path-like key
// (e.g. "patch/temp/common/level") to the device. The value is given as
// entered in the UI (int for raw/bipolar/nibblized parameters, "C"/"L13"/
// "R13" or signed int for pan, string for the name); the conversion to
// wire bytes happens in this package.
func (c *Client) SetParameter(key string, value any) error {
	p, err := ResolveParam(key)
	if err != nil {
		return err
	}
	data, err := p.EncodeValue(value)
	if err != nil {
		return err
	}
	return c.sendDataSet(p.area, data)
}

// GetParameter reads a single parameter addressed by its path-like key and
// returns its value as entered in the UI (int, or string for the name).
func (c *Client) GetParameter(key string) (any, error) {
	p, err := ResolveParam(key)
	if err != nil {
		return nil, err
	}
	size := p.Size()
	ds, err := c.request(p.area, size)
	if err != nil {
		return nil, err
	}
	return p.DecodeValue(ds.Data)
}

// ListParams returns the definitions of all parameters known to the key
// system (for now only the temporary patch), ordered as defined in the
// parameter table.
func ListParams() []Param {
	params := make([]Param, 0, len(tempPatchParams))
	for _, spec := range tempPatchParams {
		p, err := resolveParam(paramKeyOf(spec))
		if err != nil {
			continue
		}
		params = append(params, p)
	}
	return params
}

// ResolveParam maps a path-like parameter key (e.g.
// "patch/temp/tone/2/tvf/cutoff") to its parameter definition including
// the SysEx address of its first byte. All addressing lives in this
// package; callers use keys only.
func ResolveParam(key string) (Param, error) {
	return resolveParam(key)
}

// Size returns the number of wire bytes the parameter occupies (1, 2 for
// nibblized values, 12 for the name).
func (p Param) Size() int {
	switch p.Kind {
	case KindName:
		return 12
	case KindNibblized:
		return 2
	default:
		return 1
	}
}

// paramKeyOf renders the path-like key of a paramSpec.
func paramKeyOf(spec paramSpec) string {
	return "patch/temp/" + spec.block + "/" + spec.name
}

// OnParameterChange registers a callback that is invoked with the
// path-like key and the UI value whenever the device sends an unsolicited
// DT1 for a known parameter of the temporary patch (e.g. changed on the
// front panel). It returns a function that unregisters the callback.
func (c *Client) OnParameterChange(cb func(key string, value any)) (unregister func()) {
	c.mu.Lock()
	c.paramCbs = append(c.paramCbs, cb)
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		for i, u := range c.paramCbs {
			if fmt.Sprintf("%p", u) == fmt.Sprintf("%p", cb) {
				c.paramCbs = append(c.paramCbs[:i], c.paramCbs[i+1:]...)
				break
			}
		}
		c.mu.Unlock()
	}
}

// handleDeviceMessage decodes unsolicited DT1 messages for known
// temporary-patch parameters and dispatches them to OnParameterChange
// callbacks. It is registered on the MIDI device by NewClient.
func (c *Client) handleDeviceMessage(raw []byte) {
	ds, err := message.ParseDataSet(raw)
	if err != nil || len(ds.Data) == 0 {
		return
	}
	// Ignore messages for a different device ID.
	if ds.DeviceID != c.deviceID {
		return
	}
	base := TemporaryPatchArea()
	off := ds.Address.Addr() - base.Addr()
	if off < 0 {
		return
	}
	key, ok := tempPatchKeyAt(off)
	if !ok {
		return
	}
	p, _ := resolveParam(key)
	val, err := p.DecodeValue(ds.Data)
	if err != nil {
		return
	}
	c.mu.Lock()
	cbs := append([]func(string, any){}, c.paramCbs...)
	c.mu.Unlock()
	for _, cb := range cbs {
		cb(key, val)
	}
}

// tempPatchKeyAt maps an offset relative to the temporary patch area to a
// parameter key, if a known parameter starts exactly at that offset.
func tempPatchKeyAt(off int) (string, bool) {
	for _, spec := range tempPatchParams {
		start := spec.offset
		if spec.tone != 0 {
			start = toneBaseOffsets[spec.tone-1]*0x80 + spec.offset
		}
		if off == start {
			return paramKeyOf(spec), true
		}
	}
	return "", false
}

// NoteOn sends a note on message.
func (c *Client) NoteOn(channel uint8, note, velocity uint8) error {
	return c.dev.SendMessage(message.NoteOn{Channel: channel, Note: note, Velocity: velocity})
}

// NoteOff sends a note off message (as note on with velocity 0).
func (c *Client) NoteOff(channel uint8, note uint8) error {
	return c.dev.SendMessage(message.NoteOn{Channel: channel, Note: note, Velocity: 0})
}

// SendChannel sends a raw channel voice message (note on/off, control
// change, program change, pitch bend, ...) to the device, e.g. for the
// integrated MIDI file player.
func (c *Client) SendChannel(raw []byte) error {
	return c.dev.SendMessages(raw)
}

// Panel mode constants of the JV-1080.
const (
	PanelModePatch       = 1
	PanelModePerformance = 2
	PanelModeGM          = 3
)

// SetPanelMode switches the panel mode of the device: PanelModePatch (1),
// PanelModePerformance (2) or PanelModeGM (3).
func (c *Client) SetPanelMode(mode uint8) error {
	return c.dev.SendMessage(controlchange.NewControlChange(0, controlchange.Controller(120), mode))
}

// ReadRaw reads size bytes starting at addr and returns the raw data.
func (c *Client) ReadRaw(addr message.Address, size int) ([]byte, error) {
	ds, err := c.request(addr, size)
	if err != nil {
		return nil, err
	}
	return ds.Data, nil
}

// WriteRaw writes raw bytes at addr.
func (c *Client) WriteRaw(addr message.Address, data []byte) error {
	return c.sendDataSet(addr, data)
}

// SetTVFEnvelope writes the TVF envelope of tone t (1-4) of the temporary
// patch: times t1-t4 followed by levels l1-l4 (8 raw bytes).
func (c *Client) SetTVFEnvelope(bank Bank, number, tone int, values []byte) error {
	if len(values) != 8 {
		return fmt.Errorf("jv1080: TVF envelope needs 8 values (t1-t4 l1-l4), got %d", len(values))
	}
	if tone < 1 || tone > 4 {
		return fmt.Errorf("jv1080: tone %d out of range 1-4", tone)
	}
	var area message.Address
	if bank == BankUser {
		if number < 1 || number > 128 {
			return fmt.Errorf("jv1080: user patch number %d out of range 1-128", number)
		}
		area = userPatchArea(number)
	} else {
		area = TemporaryPatchArea()
	}
	return c.sendDataSet(patchToneArea(area, tone).Add(0x5B), values)
}
