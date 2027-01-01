//go:build windows

package web

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"

	"github.com/zolferfigueiredo/weej/internal/platform/sys"
)

var (
	logMu sync.Mutex
	logFn = func(string) {}
)

// SetLogger routes this package's messages into the app log; the GUI build has no stderr.
func SetLogger(f func(string)) {
	logMu.Lock()
	logFn = f
	logMu.Unlock()
}

func logf(format string, args ...any) {
	logMu.Lock()
	f := logFn
	logMu.Unlock()
	f(fmt.Sprintf(format, args...))
}

func Available() (version string, ok bool) {
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil || v == "" {
		return "", false
	}
	return v, true
}

type Options struct {
	Title  string
	Width  int // DIP
	Height int // DIP

	NoClose bool
	// Resizable lets the user size and maximize it. Any other window follows its page's height.
	Resizable bool
	// Quiet opens it above the other windows without taking the keyboard, for one the user didn't ask for.
	Quiet bool

	OnClose func()
}

type Window struct {
	hwnd      uintptr
	chromium  *edge.Chromium
	invoke    func(func())
	opts      Options
	onMessage func(msg []byte)

	scale          float64
	frameW, frameH int32
	widthPx        int32
	brush          uintptr
	dark           bool

	// UI thread only.
	ready   bool
	pending []string
	shown   bool
	closing bool

	closed int32
}

// Closed windows' Chromium objects hold the COM callbacks WebView2 may still call into,
// so they stay reachable for the life of the process instead of being collected.
var (
	retiredMu sync.Mutex
	retired   []*edge.Chromium
)

const (
	showFallbackTimer = 1
	flushTimer        = 2
)

// The smallest a Resizable window can be dragged to, in DIP.
const minResizeW, minResizeH = 720, 480

func dipToPx(dip int, scale float64) int32 {
	return int32(math.Round(float64(dip) * scale))
}

// Matches app.css --side, so nothing flashes before the page paints and Windows 11's title bar is one
// with the header.
func themeRGB(dark bool) (r, g, b uint8) {
	if dark {
		return 0x23, 0x23, 0x26
	}
	return 0xEC, 0xEA, 0xE5
}

// Open must run on the UI thread. The window stays hidden until the page reports its height (or a
// short fallback timer fires), so it appears at its final size with content.
func Open(invoke func(func()), page string, opts Options, onMessage func(msg []byte)) (*Window, error) {
	hwnd := createWindowHidden(opts.Title, opts.Resizable)
	if hwnd == 0 {
		return nil, fmt.Errorf("web: CreateWindowExW failed for %q", page)
	}

	w := &Window{hwnd: hwnd, invoke: invoke, opts: opts, onMessage: onMessage}
	registerLive(hwnd, w)
	w.measure()
	w.applyTheme(!sys.AppsLight())
	w.resizeTo(dipToPx(opts.Height, w.scale), true)
	if opts.NoClose {
		disableCloseBox(hwnd)
	}

	w.embed(page)
	setTimer(hwnd, showFallbackTimer, 1500)
	return w, nil
}

// measure takes the scale of the monitor the window is on, and what follows from it.
func (w *Window) measure() {
	w.scale = dpiForWindow(w.hwnd)
	w.widthPx = dipToPx(w.opts.Width, w.scale)
	if isMinimized(w.hwnd) {
		return // with no page area, the frame can't be told from it
	}
	outer, inner := windowRect(w.hwnd), clientRect(w.hwnd)
	w.frameW = (outer.Right - outer.Left) - (inner.Right - inner.Left)
	w.frameH = (outer.Bottom - outer.Top) - (inner.Bottom - inner.Top)
}

func (w *Window) embed(page string) {
	chromium := edge.NewChromium()
	chromium.DataPath = filepath.Join(os.Getenv("LOCALAPPDATA"), "WeeJ", "WebView2")
	chromium.SetErrorCallback(func(err error) {
		logf("web: webview2 error: %v", err)
	})
	chromium.MessageCallback = w.onWebMessage
	chromium.WebResourceRequestedCallback = onWebResourceRequested(chromium)
	chromium.AcceleratorKeyCallback = func(vk uint) bool { return false }

	// Embed pumps its own nested message loop until the controller exists.
	chromium.Embed(w.hwnd)
	w.chromium = chromium

	devTools := os.Getenv("WEEJ_DEVTOOLS") == "1"
	if settings, err := chromium.GetSettings(); err != nil {
		logf("web: GetSettings: %v", err)
	} else {
		_ = settings.PutAreDevToolsEnabled(devTools)
		_ = settings.PutAreDefaultContextMenusEnabled(devTools)
		_ = settings.PutIsZoomControlEnabled(false)
		_ = settings.PutAreBrowserAcceleratorKeysEnabled(devTools)
		_ = settings.PutIsStatusBarEnabled(false)
	}

	w.setWebViewBackground()
	chromium.AddWebResourceRequestedFilter(origin+"/*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	chromium.Navigate(origin + "/" + page + ".html")
	w.resizeWebView()
}

func (w *Window) isClosed() bool { return atomic.LoadInt32(&w.closed) != 0 }

// Goes through the controller directly: Chromium's own wrappers turn any error into os.Exit.
func (w *Window) setWebViewBackground() {
	if w.chromium == nil {
		return
	}
	c := w.chromium.GetController()
	if c == nil {
		return
	}
	c2 := c.GetICoreWebView2Controller2()
	if c2 == nil {
		return
	}
	r, g, b := themeRGB(w.dark)
	if err := c2.PutDefaultBackgroundColor(edge.COREWEBVIEW2_COLOR{A: 255, R: r, G: g, B: b}); err != nil {
		logf("web: background: %v", err)
	}
}

func (w *Window) resizeWebView() {
	if w.chromium == nil || w.isClosed() {
		return
	}
	w.chromium.Resize()
}

func (w *Window) focusWebView() {
	if w.chromium == nil || w.isClosed() {
		return
	}
	if c := w.chromium.GetController(); c != nil {
		_ = c.MoveFocus(edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC)
	}
}

func (w *Window) applyTheme(dark bool) {
	w.dark = dark
	r, g, b := themeRGB(dark)
	setTitleBar(w.hwnd, dark, r, g, b)
	old := w.brush
	w.brush = createSolidBrush(r, g, b)
	if old != 0 {
		deleteObject(old)
	}
	w.setWebViewBackground()
	invalidate(w.hwnd)
}

// SetTheme recolors the title bar and the background behind the page. Safe from any goroutine.
func (w *Window) SetTheme(dark bool) {
	w.invoke(func() {
		if w.isClosed() {
			return
		}
		w.applyTheme(dark)
	})
}

func (w *Window) showOnce() {
	if w.shown || w.closing || w.isClosed() {
		return
	}
	w.shown = true
	killTimer(w.hwnd, showFallbackTimer)
	if w.opts.Quiet {
		raise(w.hwnd)
	} else {
		showWindow(w.hwnd, swShow)
	}
	// A WebView created inside a hidden window stays blank until told it is visible again.
	if w.chromium != nil {
		if c := w.chromium.GetController(); c != nil {
			_ = c.PutIsVisible(true)
		}
	}
	w.resizeWebView()
	if w.opts.Quiet {
		return
	}
	setForegroundWindow(w.hwnd)
	w.focusWebView()
}

func (w *Window) onWebMessage(message string, sender *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
	if w.isClosed() {
		return
	}
	var probe struct {
		Type    string  `json:"type"`
		Value   float64 `json:"value"`
		Message string  `json:"message"`
		Source  string  `json:"source"`
		Line    int     `json:"line"`
	}
	if err := json.Unmarshal([]byte(message), &probe); err != nil {
		logf("web: bad JSON from page: %v", err)
		return
	}
	switch probe.Type {
	case "height":
		if !w.opts.Resizable {
			w.resizeTo(int32(math.Ceil(probe.Value)), false)
		}
		w.showOnce()
		return
	case "flushed":
		// Not from in here: this runs inside a WebView2 callback.
		w.invoke(w.destroy)
		return
	case "pageError":
		logf("web: page error: %s (%s:%d)", probe.Message, probe.Source, probe.Line)
		return
	case "ready":
		w.ready = true
		for _, script := range w.pending {
			w.chromium.Eval(script)
		}
		w.pending = nil
	}
	if w.onMessage != nil {
		w.onMessage([]byte(message))
	}
}

// resizeTo sets the client height in physical pixels, clamped to the work area. Only the first call
// centres the window; later ones keep it where the user put it.
func (w *Window) resizeTo(heightPx int32, center bool) {
	work := workArea()
	if !center {
		work = monitorWorkArea(w.hwnd)
	}
	totalW := min(w.widthPx+w.frameW, work.Right-work.Left)
	totalH := min(heightPx+w.frameH, work.Bottom-work.Top)
	x, y := work.Left+(work.Right-work.Left-totalW)/2, work.Top+(work.Bottom-work.Top-totalH)/2
	if !center {
		cur := windowRect(w.hwnd)
		x, y = cur.Left, max(min(cur.Top, work.Bottom-totalH), work.Top)
	}
	setWindowPos(w.hwnd, x, y, totalW, totalH, swpNoZorder|swpNoActivate)
	w.resizeWebView()
}

func (w *Window) handleDestroyed() {
	atomic.StoreInt32(&w.closed, 1)
	if w.chromium != nil {
		w.chromium.ShuttingDown()
		closeController(w.chromium.GetController())
		retiredMu.Lock()
		retired = append(retired, w.chromium)
		retiredMu.Unlock()
	}
	if w.brush != 0 {
		deleteObject(w.brush)
		w.brush = 0
	}
	w.pending = nil // what a page that never got ready was sent
	if w.opts.OnClose != nil {
		w.opts.OnClose()
	}
}

// closeController calls ICoreWebView2Controller::Close, which go-webview2 does not wrap: slot 24 of
// its vtable (IUnknown's three, then the controller's methods in IDL order). go-webview2 holds a
// reference it never releases, so without this the msedgewebview2 processes outlive the window.
func closeController(c *edge.ICoreWebView2Controller) {
	if c == nil {
		return
	}
	vtbl := *(**[25]uintptr)(unsafe.Pointer(c))
	if hr, _, _ := syscall.SyscallN(vtbl[24], uintptr(unsafe.Pointer(c))); hr != 0 {
		logf("web: closing the WebView2 controller failed: %#x", hr)
	}
}

// Send hands v to the page's weej.receive(). Until the page has said it is ready,
// weej.receive does not exist yet, so messages wait in order. Safe from any goroutine.
func (w *Window) Send(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		logf("web: Send: %v", err)
		return
	}
	script := "weej.receive(" + string(data) + ")"
	w.invoke(func() {
		if w.isClosed() || w.chromium == nil {
			return
		}
		if !w.ready {
			w.pending = append(w.pending, script)
			return
		}
		w.chromium.Eval(script)
	})
}

// Close puts the window away, has its page send what was just changed in it, and destroys it once
// that has arrived. Safe from any goroutine.
func (w *Window) Close() { w.invoke(w.close) }

func (w *Window) close() {
	if w.isClosed() || w.closing {
		return
	}
	w.closing = true
	if !w.ready {
		w.destroy()
		return
	}
	showWindow(w.hwnd, swHide)
	w.Send(map[string]any{"type": "flush"})
	setTimer(w.hwnd, flushTimer, 1000)
}

func (w *Window) destroy() {
	if !w.isClosed() {
		destroyWindow(w.hwnd)
	}
}

// Closing tells whether the window is on its way out. UI thread only.
func (w *Window) Closing() bool { return w.closing }

func (w *Window) Focus() {
	w.invoke(func() {
		if w.isClosed() || w.closing {
			return
		}
		if isMinimized(w.hwnd) {
			showWindow(w.hwnd, swRestore)
		}
		setForegroundWindow(w.hwnd)
		w.focusWebView()
	})
}
