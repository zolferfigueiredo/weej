//go:build windows

package winui

import (
	"image"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procSetPropW                   = user32.NewProc("SetPropW")
	procGetStockObject             = gdi32.NewProc("GetStockObject")

	shadeClassOnce sync.Once
)

const (
	shadeClassName = "WeeJ.Shade"

	lwaAlpha   = 0x00000002
	blackBrush = 4

	// shadeRaiseEvery puts the shades back over the taskbar and other windows that raise themselves.
	shadeRaiseEvery = 500 * time.Millisecond
)

type shade struct {
	hwnd windows.HWND
	rect image.Rectangle
}

// Shades dim the screens whose own brightness can't be set, each with a black window over it that
// lets clicks through. A gamma ramp instead would never reach an app that streams a virtual screen.
// Used on the UI thread only.
type Shades struct {
	hud   *HUD
	every func(time.Duration, func()) (stop func())
	stop  func()
	wins  map[string]*shade // by screen ID, so a screen plugged back in gets its own
}

func (l *Loop) NewShades(hud *HUD) *Shades {
	return &Shades{hud: hud, every: l.Every, wins: map[string]*shade{}}
}

func (s *Shades) None() bool { return len(s.wins) == 0 }

// Set is how opaque the black over the screen id is. A new shade shows once Place says where its
// screen is, and at 0 it goes.
func (s *Shades) Set(id string, alpha uint8) {
	sh := s.wins[id]
	if alpha == 0 {
		if sh == nil {
			return
		}
		procDestroyWindow.Call(uintptr(sh.hwnd))
		delete(s.wins, id)
		if s.None() {
			s.stop()
		}
		return
	}
	if sh == nil {
		hwnd := newShadeWindow()
		if hwnd == 0 {
			return
		}
		if s.None() {
			s.stop = s.every(shadeRaiseEvery, s.raise)
		}
		sh = &shade{hwnd: hwnd}
		s.wins[id] = sh
	}
	procSetLayeredWindowAttributes.Call(uintptr(sh.hwnd), 0, uintptr(alpha), lwaAlpha)
}

// Place puts each shade over its screen, and hides the one of a screen that isn't there: Windows
// moves an unplugged screen's windows to another.
func (s *Shades) Place(screens map[string]image.Rectangle) {
	for id, sh := range s.wins {
		r, ok := screens[id]
		if !ok {
			showWindow(sh.hwnd, swHide)
			continue
		}
		sh.rect = r
		s.put(sh, swpShowWindow)
	}
}

func (s *Shades) raise() {
	for _, sh := range s.wins {
		if windows.IsWindowVisible(sh.hwnd) {
			s.put(sh, swpNoMove|swpNoSize)
		}
	}
}

// put places a shade over every window but the indicator showing on its screen, which stays bright.
func (s *Shades) put(sh *shade, flags uint32) {
	after := hwndTopmost
	if hud := s.hud.over(sh.rect); hud != 0 {
		after = uintptr(hud)
	}
	r := sh.rect
	procSetWindowPos.Call(uintptr(sh.hwnd), after, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()),
		uintptr(flags|swpNoActivate))
}

// over is the indicator showing on the screen at rect, or 0.
func (h *HUD) over(rect image.Rectangle) windows.HWND {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, hw := range h.wins {
		if image.Pt(hw.x, hw.y).In(rect) && windows.IsWindowVisible(hw.hwnd) {
			return hw.hwnd
		}
	}
	return 0
}

func newShadeWindow() windows.HWND {
	shadeClassOnce.Do(func() {
		brush, _, _ := procGetStockObject.Call(blackBrush)
		wc := wndClassExW{
			size:       uint32(unsafe.Sizeof(wndClassExW{})),
			wndProc:    windows.NewCallback(hudWndProc),
			instance:   getModuleHandle(),
			cursor:     loadCursorArrow(),
			background: windows.Handle(brush),
			className:  mustUTF16PtrFromString(shadeClassName),
		}
		_, _ = registerClassExW(&wc)
	})
	className := mustUTF16PtrFromString(shadeClassName)
	exStyle := uint32(wsExLayered | wsExTransparent | wsExToolWindow | wsExNoActivate | wsExTopMost)
	hwnd, _ := createWindowExW(exStyle, className, className, wsPopup, 0, 0, 0, 0, 0, 0, getModuleHandle())
	if hwnd != 0 {
		// Without it a window as large as its screen counts as a full screen app, which hides
		// notifications and sends the taskbar to the back.
		procSetPropW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(mustUTF16PtrFromString("NonRudeHWND"))), 1)
	}
	return hwnd
}
