package core

import (
	"slices"
	"strings"
	"sync/atomic"
)

// The M-VAVE SMC-Mixer has fixed control ids, which device.js draws by and profiles save under:
//   - fader i is knob i, read from column 40+i; its rotary knob is knob 8+i, read from column 30+i.
//   - a button's id is 128 plus the note it sends in DAW mode: R 128+i, S 136+i, M 144+i,
//     Square 152+i, and the bottom row 222, 221, 223, 219, 220, 174, 175, 224, 225, 226, 227.
//
// In CC mode M, S and the bottom row send CCs (SMCButtonID); R and Square send nothing.

var smcColumns = []int{40, 41, 42, 43, 44, 45, 46, 47, 30, 31, 32, 33, 34, 35, 36, 37}

// smcBottomNotes is the bottom row left to right: play, stop, record, rewind, fast-forward,
// bank left, bank right, up, down, left, right. In CC mode they send CC 52 to 62 in that order.
var smcBottomNotes = []int{94, 93, 95, 91, 92, 46, 47, 96, 97, 98, 99}

// S i sends these CCs in CC mode. A real unit's S7 sent 51, the same as its S8.
var smcSCCs = []int{28, 29, 38, 39, 48, 49, 50, 51}

// IsSMCName matches the mixer by USB, Bluetooth and MIDI 2.0 name alike.
func IsSMCName(device string) bool {
	return strings.Contains(strings.ToLower(device), "smc-mixer")
}

// midiDevice is the device a MIDI input belongs to: Windows names a device's second input
// "MIDIIN2 (name)".
func midiDevice(input string) string {
	if _, name, ok := strings.Cut(input, " ("); ok && strings.HasPrefix(input, "MIDIIN") && strings.HasSuffix(name, ")") {
		return strings.TrimSuffix(name, ")")
	}
	return input
}

// isBridgeInput matches the virtual port a Bluetooth bridge makes for the mixer, as Bt Midi
// Connector's "SMC-Mixer-bt". Windows lists it whether or not a mixer is behind it.
func isBridgeInput(input string) bool {
	return strings.HasSuffix(strings.ToLower(input), "-bt")
}

// PickMIDIInput is the input a board opens among those there are: the one it is set to, or on an
// SMC-Mixer, when that one isn't there, whichever SMC-Mixer is, Master before Private as TheeJ
// finds it, a device's first input before its second, and a bridge's port last. That passes over
// a device another board is set to or has open, taken: each of a device's inputs sends every
// press, so two boards on one would both act on it.
func PickMIDIInput(inputs []string, set string, smc bool, taken []string) (string, bool) {
	if set != "" && slices.Contains(inputs, set) {
		return set, true
	}
	if !smc {
		return "", false
	}
	var mixers []string
	for _, in := range inputs {
		if IsSMCName(in) && !slices.ContainsFunc(taken, func(t string) bool { return midiDevice(t) == midiDevice(in) }) {
			mixers = append(mixers, in)
		}
	}
	for _, better := range []func(string) bool{
		func(in string) bool { return strings.HasSuffix(strings.ToLower(in), "master") },
		func(in string) bool {
			return !strings.Contains(strings.ToLower(in), "private") && midiDevice(in) == in && !isBridgeInput(in)
		},
		func(in string) bool { return !isBridgeInput(in) },
		func(string) bool { return true },
	} {
		if i := slices.IndexFunc(mixers, better); i >= 0 {
			return mixers[i], true
		}
	}
	return "", false
}

// LeavesMIDIInput reports whether a board lets go of the input it has open: once it is gone, or
// when it is a bridge's port, which never goes, and the board would now pick the mixer itself.
func LeavesMIDIInput(inputs []string, input, set string, smc bool, taken []string) bool {
	if !slices.Contains(inputs, input) {
		return true
	}
	if !isBridgeInput(input) {
		return false
	}
	pick, ok := PickMIDIInput(inputs, set, smc, taken)
	return ok && !isBridgeInput(pick)
}

// SMCButtonID is the id of the button that sends cc in CC mode.
func SMCButtonID(cc int) (int, bool) {
	switch {
	case cc >= 20 && cc <= 27:
		return MixerNoteButton(16 + cc - 20), true
	case cc >= 52 && cc <= 62:
		return MixerNoteButton(smcBottomNotes[cc-52]), true
	}
	if i := slices.Index(smcSCCs, cc); i >= 0 {
		return MixerNoteButton(8 + i), true
	}
	return 0, false
}

// SMCButtonCC is the CC a button sends in CC mode, if it sends one.
func SMCButtonCC(id int) (int, bool) {
	note, ok := MixerButtonNote(id)
	if !ok {
		return 0, false
	}
	switch {
	case note >= 16 && note < 24:
		return 20 + note - 16, true
	case note >= 8 && note < 16:
		return smcSCCs[note-8], true
	}
	if i := slices.Index(smcBottomNotes, note); i >= 0 {
		return 52 + i, true
	}
	return 0, false
}

// SMCButtonReleased is the button a message lets go of: a note off, or a note or CC-mode button CC
// at 0.
func SMCButtonReleased(msg uint32) (int, bool) {
	status := msg & 0xF0
	data1 := int(msg>>8) & 0x7F
	data2 := int(msg>>16) & 0x7F
	switch {
	case status == 0x80, status == 0x90 && data2 == 0:
		return MixerNoteButton(data1), true
	case status == 0xB0 && data2 == 0:
		return SMCButtonID(data1)
	}
	return 0, false
}

// SMCButtonOrder lists every button by id: M, S, R and Square for each strip, then the bottom row.
func SMCButtonOrder() []int {
	var ids []int
	for strip := 0; strip < 8; strip++ {
		for _, first := range []int{16, 8, 0, 24} {
			ids = append(ids, MixerNoteButton(first+strip))
		}
	}
	for _, note := range smcBottomNotes {
		ids = append(ids, MixerNoteButton(note))
	}
	return ids
}

// The LED above a strip's fader blinks while the fader position the computer last sent differs
// from where the fader is, and stops once they match or the fader moves (DAW mode only; no other
// message lights it). So a pitch bend far from the fader starts it blinking, and the fader's own
// position stops it.
func SMCStripBlink(strip, faderMSB int) uint32 {
	far := 127
	if faderMSB >= 64 {
		far = 0
	}
	return uint32(0xE0|strip) | uint32(far)<<16
}

func SMCStripRestore(strip, lsb, msb int) uint32 {
	return uint32(0xE0|strip) | uint32(lsb)<<8 | uint32(msb)<<16
}

// SMCButtonLED lights or clears a button's LED: by its note in DAW mode, or by its CC in CC mode,
// which R and Square don't have.
func SMCButtonLED(id int, on, daw bool) (uint32, bool) {
	value := uint32(0)
	if on {
		value = 127
	}
	if !daw {
		cc, ok := SMCButtonCC(id)
		if !ok {
			return 0, false
		}
		return 0xB0 | uint32(cc)<<8 | value<<16, true
	}
	note, ok := MixerButtonNote(id)
	if !ok {
		return 0, false
	}
	return 0x90 | uint32(note)<<8 | value<<16, true
}

// SMCMode tells which mode the mixer is in from what it sends: notes, pitch bend and knob steps
// only come in DAW mode, other CCs only in CC mode.
type SMCMode struct{ daw atomic.Bool }

func (m *SMCMode) DAW() bool { return m.daw.Load() }

// Assume sets the mode before the mixer has sent anything to tell it by.
func (m *SMCMode) Assume(daw bool) { m.daw.Store(daw) }

func (m *SMCMode) Seen(msg uint32) {
	status := msg & 0xF0
	cc := int(msg>>8) & 0x7F
	value := int(msg>>16) & 0x7F
	switch {
	case status == 0x80, status == 0x90, status == 0xE0, status == 0xB0 && isVPotStep(cc, value):
		m.daw.Store(true)
	case status == 0xB0:
		m.daw.Store(false)
	}
}
