//go:build windows

package winui

import (
	"image"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func alphaOf(hwnd windows.HWND) byte {
	var alpha byte
	user32.NewProc("GetLayeredWindowAttributes").Call(uintptr(hwnd), 0, uintptr(unsafe.Pointer(&alpha)), 0)
	return alpha
}

func rectOf(hwnd windows.HWND) image.Rectangle {
	var r struct{ l, t, r, b int32 }
	user32.NewProc("GetWindowRect").Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	return image.Rect(int(r.l), int(r.t), int(r.r), int(r.b))
}

// Far off any screen, so the test shows nothing.
var nowhere = image.Rect(-20000, -20000, -19990, -19990)

func TestShades(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	timers := 0
	s := &Shades{
		hud:  &HUD{wins: map[string]*hudWindow{}},
		wins: map[string]*shade{},
		every: func(time.Duration, func()) func() {
			timers++
			return func() { timers-- }
		},
	}

	s.Set("a", 0)
	if !s.None() || timers != 0 {
		t.Fatal("a screen at full brightness got a shade")
	}

	s.Set("a", 108)
	s.Place(map[string]image.Rectangle{"a": nowhere, "b": nowhere})
	hwnd := s.wins["a"].hwnd
	if !windows.IsWindowVisible(hwnd) || rectOf(hwnd) != nowhere || alphaOf(hwnd) != 108 {
		t.Errorf("shade visible %v at %v, alpha %d, want it at %v with 108", windows.IsWindowVisible(hwnd), rectOf(hwnd), alphaOf(hwnd), nowhere)
	}
	s.Set("a", 217)
	if s.wins["a"].hwnd != hwnd || alphaOf(hwnd) != 217 || timers != 1 {
		t.Errorf("darker: alpha %d, %d timers, want 217 and 1 on the same window", alphaOf(hwnd), timers)
	}

	// Windows moves an unplugged screen's windows to another one, so its shade hides until it is back.
	s.Place(map[string]image.Rectangle{"b": nowhere})
	if windows.IsWindowVisible(hwnd) {
		t.Error("the shade of an unplugged screen still shows")
	}
	s.raise()
	if windows.IsWindowVisible(hwnd) {
		t.Error("raising showed the shade of an unplugged screen")
	}
	s.Place(map[string]image.Rectangle{"a": nowhere})
	if !windows.IsWindowVisible(hwnd) {
		t.Error("the shade isn't back with its screen")
	}

	s.Set("a", 0)
	if !s.None() || timers != 0 || windows.IsWindowVisible(hwnd) {
		t.Errorf("at full brightness: none %v, %d timers, visible %v", s.None(), timers, windows.IsWindowVisible(hwnd))
	}
}
