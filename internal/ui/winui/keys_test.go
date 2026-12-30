//go:build windows

package winui

import (
	"testing"
	"unsafe"
)

func TestKeyboardInputMatchesINPUT(t *testing.T) {
	want := uintptr(40)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 28
	}
	if got := unsafe.Sizeof(keyboardInput{}); got != want {
		t.Errorf("sizeof(keyboardInput) = %d, want %d like INPUT", got, want)
	}
}

// Some apps go by where a key is, not by what it types.
func TestKeyInputSaysWhereTheKeyIs(t *testing.T) {
	for vk, scan := range map[uint16]uint16{0x0D: 0x1C, 0x1B: 0x01, 0x09: 0x0F, 0x11: 0x1D, 0x10: 0x2A, 0x25: 0x4B} {
		if got := keyInput(vk, false).ki.scan; got != scan {
			t.Errorf("key %#x is at %#x, want %#x", vk, got, scan)
		}
	}
	if vk := VKAt(ScanLeftOfOne); keyInput(vk, false).ki.scan != ScanLeftOfOne {
		t.Errorf("the key left of 1 is %#x, which is somewhere else", vk)
	}
}

func TestVKTypingFindsTheKeyThatTypesIt(t *testing.T) {
	const mapVKToChar = 2
	for _, char := range ";[]" {
		vk := VKTyping(uint16(char))
		if vk == 0 {
			continue
		}
		if got, _, _ := procMapVirtualKey.Call(uintptr(vk), mapVKToChar); got&0x7FFF != uintptr(char) {
			t.Errorf("key %#x types %q, want %q", vk, rune(got&0x7FFF), char)
		}
	}
}
