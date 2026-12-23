//go:build windows

package claude

import (
	"image/color"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

// UI Automation's IDs, from UIAutomationClient.h.
const (
	propertyControlType    = 30003
	propertyName           = 30005
	propertyAcceleratorKey = 30006
	controlButton          = 50000
	controlGroup           = 50026
	patternInvoke          = 10000
	scopeDescendants       = 4
)

var (
	clsidAutomation = ole.NewGUID("{FF48DBA4-60EF-4201-AA87-54103EEF594E}")
	iidAutomation   = ole.NewGUID("{30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}")
)

// Places in each interface's method table, counted from QueryInterface at 0.
const (
	release = 2

	automationElementFromHandle       = 6
	automationCreateCacheRequest      = 20
	automationCreatePropertyCondition = 23

	cacheAddProperty = 3

	arrayLength     = 3
	arrayGetElement = 4

	elementFindAll           = 6
	elementFindAllBuildCache = 8
	elementGetPattern        = 16
	elementIsEnabled         = 28
	elementIsOffscreen       = 38
	elementBoundingRectangle = 43
	elementCachedName        = 55
	elementCachedKeys        = 56

	invokeInvoke = 3
)

// object is a COM object, reached through its method table.
type object struct{ vtbl *[64]uintptr }

func (o *object) call(method int, args ...uintptr) bool {
	hr, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return int32(hr) >= 0
}

func (o *object) release() {
	if o != nil {
		_, _, _ = syscall.SyscallN(o.vtbl[release], uintptr(unsafe.Pointer(o)))
	}
}

// get calls a method whose last argument receives an object, nil when it gives none.
func (o *object) get(method int, args ...uintptr) *object {
	var out *object
	if !o.call(method, append(args, uintptr(unsafe.Pointer(&out)))...) {
		return nil
	}
	return out
}

// each hands over an element array's elements until f returns false, and releases it all.
func (o *object) each(f func(*object) bool) {
	if o == nil {
		return
	}
	defer o.release()
	var n int32
	o.call(arrayLength, uintptr(unsafe.Pointer(&n)))
	for i := range n {
		element := o.get(arrayGetElement, uintptr(i))
		if element == nil {
			continue
		}
		more := f(element)
		element.release()
		if !more {
			return
		}
	}
}

func (o *object) flag(method int) bool {
	var v int32
	return o.call(method, uintptr(unsafe.Pointer(&v))) && v != 0
}

func (o *object) text(method int) string {
	var text *uint16
	if !o.call(method, uintptr(unsafe.Pointer(&text))) || text == nil {
		return ""
	}
	defer func() { _ = ole.SysFreeString((*int16)(unsafe.Pointer(text))) }()
	return windows.UTF16PtrToString(text)
}

// ofType is the condition that an element is of a control type. The VARIANT goes by value, which
// is four argument slots on 32-bit Windows and a pointer on 64-bit.
func (o *object) ofType(controlType int64) *object {
	v := ole.NewVariant(ole.VT_I4, controlType)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		slots := (*[4]uintptr)(unsafe.Pointer(&v))
		return o.get(automationCreatePropertyCondition, propertyControlType, slots[0], slots[1], slots[2], slots[3])
	}
	return o.get(automationCreatePropertyCondition, propertyControlType, uintptr(unsafe.Pointer(&v)))
}

// Answer is what a press says to a request.
type Answer int

const (
	Allow Answer = iota
	Always
	Deny
)

// Click gives the answer on a request that takes no keys, in a window of the Claude app, and returns
// whether there was one. Allow clicks the main suggested button when there is none. The first call in
// a while can take a second: the app only describes its page to UI Automation once something asks.
func Click(hwnd windows.HWND, answer Answer) bool {
	clicked := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		// UI Automation wants calls to other apps made off a thread that has windows.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && err != syscall.Errno(windows.S_FALSE) {
			return
		}
		defer windows.CoUninitialize()
		clicked = clickIn(hwnd, answer)
	}()
	<-done
	return clicked
}

func clickIn(hwnd windows.HWND, answer Answer) bool {
	unknown, err := ole.CreateInstance(clsidAutomation, iidAutomation)
	if err != nil {
		return false
	}
	automation := (*object)(unsafe.Pointer(unknown))
	defer automation.release()
	window := automation.get(automationElementFromHandle, uintptr(hwnd))
	defer window.release()
	groups, buttons := automation.ofType(controlGroup), automation.ofType(controlButton)
	defer groups.release()
	defer buttons.release()
	texts := automation.get(automationCreateCacheRequest)
	defer texts.release()
	if window == nil || groups == nil || buttons == nil || texts == nil {
		return false
	}
	texts.call(cacheAddProperty, propertyName)
	texts.call(cacheAddProperty, propertyAcceleratorKey)

	var suggestions *object
	defer func() { suggestions.release() }()
	described := false
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		found := window.get(elementFindAllBuildCache, scopeDescendants, uintptr(unsafe.Pointer(groups)), uintptr(unsafe.Pointer(texts)))
		found.each(func(group *object) bool {
			described = true
			if !isSuggestions(group.text(elementCachedName)) {
				return true
			}
			group.addRef()
			suggestions = group
			return false
		})
		if described {
			break
		}
		if time.Now().After(deadline) {
			return false
		}
	}
	if clickOnCard(window, buttons, texts, answer) {
		return true
	}
	return answer == Allow && suggestions != nil && clickMainOf(hwnd, suggestions, buttons)
}

func clickOnCard(window, buttons, texts *object, answer Answer) bool {
	var elements []*object
	defer func() {
		for _, e := range elements {
			e.release()
		}
	}()
	var shown []button
	window.get(elementFindAllBuildCache, scopeDescendants, uintptr(unsafe.Pointer(buttons)), uintptr(unsafe.Pointer(texts))).each(func(b *object) bool {
		name := b.text(elementCachedName)
		if !isAnswer(name) || b.flag(elementIsOffscreen) || !b.flag(elementIsEnabled) {
			return true
		}
		b.addRef()
		elements, shown = append(elements, b), append(shown, button{name: name, keys: b.text(elementCachedKeys)})
		return true
	})
	c := cardWithoutKeys(shown)
	i := map[Answer]int{Allow: c.allow, Always: c.always, Deny: c.deny}[answer]
	return i >= 0 && elements[i].invoke()
}

func clickMainOf(hwnd windows.HWND, group, buttons *object) bool {
	var rects []windows.Rect
	var elements []*object
	defer func() {
		for _, e := range elements {
			e.release()
		}
	}()
	group.get(elementFindAll, scopeDescendants, uintptr(unsafe.Pointer(buttons))).each(func(b *object) bool {
		var r windows.Rect
		if b.flag(elementIsOffscreen) || !b.flag(elementIsEnabled) || !b.call(elementBoundingRectangle, uintptr(unsafe.Pointer(&r))) {
			return true
		}
		b.addRef()
		elements, rects = append(elements, b), append(rects, r)
		return true
	})
	i := mainButton(paints(hwnd, rects))
	if i < 0 {
		return false
	}
	return elements[i].invoke()
}

func (o *object) invoke() bool {
	pattern := o.get(elementGetPattern, patternInvoke)
	defer pattern.release()
	return pattern != nil && pattern.call(invokeInvoke)
}

func (o *object) addRef() { _, _, _ = syscall.SyscallN(o.vtbl[1], uintptr(unsafe.Pointer(o))) }

var (
	user32                     = windows.NewLazySystemDLL("user32.dll")
	gdi32                      = windows.NewLazySystemDLL("gdi32.dll")
	procGetWindowRect          = user32.NewProc("GetWindowRect")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procPrintWindow            = user32.NewProc("PrintWindow")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procGetPixel               = gdi32.NewProc("GetPixel")
)

// Has PrintWindow draw what a page renders on the GPU too, which Windows 8.1 added.
const pwRenderFullContent = 2

// paints reads each button's fill, just inside its left edge where no label reaches, and what is
// just above the button. It reads the window's own drawing, not the screen, which WeeJ may be dimming.
func paints(hwnd windows.HWND, buttons []windows.Rect) []paint {
	var w windows.Rect
	if ok, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&w))); ok == 0 || len(buttons) == 0 {
		return nil
	}
	screen, _, _ := procGetDC.Call(0)
	defer func() { _, _, _ = procReleaseDC.Call(0, screen) }()
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	defer func() { _, _, _ = procDeleteDC.Call(dc) }()
	bitmap, _, _ := procCreateCompatibleBitmap.Call(screen, uintptr(w.Right-w.Left), uintptr(w.Bottom-w.Top))
	defer func() { _, _, _ = procDeleteObject.Call(bitmap) }()
	old, _, _ := procSelectObject.Call(dc, bitmap)
	defer func() { _, _, _ = procSelectObject.Call(dc, old) }()
	if ok, _, _ := procPrintWindow.Call(uintptr(hwnd), dc, pwRenderFullContent); ok == 0 {
		return nil
	}
	at := func(x, y int32) color.RGBA {
		c, _, _ := procGetPixel.Call(dc, uintptr(x-w.Left), uintptr(y-w.Top))
		return color.RGBA{R: uint8(c), G: uint8(c >> 8), B: uint8(c >> 16), A: 255}
	}
	out := make([]paint, len(buttons))
	for i, b := range buttons {
		inset := (b.Bottom - b.Top) / 6
		out[i] = paint{
			fill:   at(b.Left+inset, (b.Top+b.Bottom)/2),
			around: at((b.Left+b.Right)/2, b.Top-inset),
		}
	}
	return out
}
