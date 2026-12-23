//go:build windows

package winui

import (
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/platform/sys"
)

var procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")

// OnShellThread runs fn on a thread of its own where the shell's COM objects work, and returns
// once it is done.
func OnShellThread(fn func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Never unlocked, so the thread ends with the goroutine instead of going back to Go's pool.
		runtime.LockOSThread()
		if initCOM() {
			defer windows.CoUninitialize()
		}
		fn()
	}()
	<-done
}

// StartApps lists the apps in the Start menu, desktop and Store ones alike. It has to run on a
// shell thread.
func StartApps() ([]core.StartApp, error) {
	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return nil, err
	}
	defer unknown.Release()
	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, err
	}
	defer shell.Release()
	folder, err := object(oleutil.CallMethod(shell, "NameSpace", "shell:AppsFolder"))
	if err != nil {
		return nil, err
	}
	defer folder.Release()
	items, err := object(oleutil.CallMethod(folder, "Items"))
	if err != nil {
		return nil, err
	}
	defer items.Release()
	count, err := oleutil.GetProperty(items, "Count")
	if err != nil {
		return nil, err
	}

	var out []core.StartApp
	for i := range int(count.Val) {
		item, err := object(oleutil.CallMethod(items, "Item", i))
		if err != nil {
			continue
		}
		extended := func(name string) string { return text(oleutil.CallMethod(item, "ExtendedProperty", name)) }
		out = append(out, core.StartApp{
			ID:      text(oleutil.GetProperty(item, "Path")),
			Name:    text(oleutil.GetProperty(item, "Name")),
			Target:  extended("System.Link.TargetParsingPath"),
			Args:    extended("System.Link.Arguments"),
			Package: extended("System.AppUserModel.PackageInstallPath"),
		})
		item.Release()
	}
	return out, nil
}

func object(v *ole.VARIANT, err error) (*ole.IDispatch, error) {
	if err != nil {
		return nil, err
	}
	if d := v.ToIDispatch(); d != nil {
		return d, nil
	}
	return nil, syscall.ENOENT
}

func text(v *ole.VARIANT, err error) string {
	if err != nil {
		return ""
	}
	defer func() { _ = v.Clear() }()
	if v.VT != ole.VT_BSTR {
		return ""
	}
	return v.ToString()
}

// iidShellItemImageFactory is IID_IShellItemImageFactory.
var iidShellItemImageFactory = windows.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}

// shellItemImageFactory is a COM object of that interface: its IUnknown methods, then GetImage.
type shellItemImageFactory struct {
	vtbl *struct{ queryInterface, addRef, release, getImage uintptr }
}

const (
	siigbfResizeToFit = 0x0
	siigbfIconOnly    = 0x4
)

// StartAppIcon is the icon the Start menu shows for the entry of its list with that ID, nil when
// there is none. It has to run on a shell thread.
func StartAppIcon(id string, px int) *image.NRGBA {
	path, err := windows.UTF16PtrFromString(`shell:AppsFolder\` + id)
	if err != nil {
		return nil
	}
	var item *shellItemImageFactory
	r, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(path)), 0,
		uintptr(unsafe.Pointer(&iidShellItemImageFactory)), uintptr(unsafe.Pointer(&item)))
	if r != 0 || item == nil {
		return nil
	}
	defer func() { _, _, _ = syscall.SyscallN(item.vtbl.release, uintptr(unsafe.Pointer(item))) }()

	var bitmap windows.Handle
	// Each call names &bitmap itself, which keeps it where it is until the call returns. The two are
	// how 64-bit and 32-bit Windows take a SIZE, and only a 64-bit app may ask for the icon alone:
	// a 32-bit one then gets a blank page for every Store app, so it takes the picture for its tile.
	tile := false
	if size := sys.PointArgs(int32(px), int32(px)); len(size) == 1 {
		r, _, _ = syscall.SyscallN(item.vtbl.getImage, uintptr(unsafe.Pointer(item)), size[0], siigbfIconOnly, uintptr(unsafe.Pointer(&bitmap)))
	} else {
		r, _, _ = syscall.SyscallN(item.vtbl.getImage, uintptr(unsafe.Pointer(item)), size[0], size[1], siigbfResizeToFit, uintptr(unsafe.Pointer(&bitmap)))
		tile = strings.Contains(id, "!")
	}
	if r != 0 || bitmap == 0 {
		return nil
	}
	defer deleteObject(bitmap)
	w, h := bitmapSize(bitmap)
	if w <= 0 || h <= 0 {
		return nil
	}
	buf := getDIB32(bitmap, w, h)
	straightAlpha(buf)
	img := nrgbaFromDIB32(buf, w, h)
	if tile {
		return onTile(img, px)
	}
	if w != px || h != px {
		img = resizeNRGBA(img, px, px)
	}
	return img
}

// tileColor is Windows' own blue.
var tileColor = color.NRGBA{R: 0x00, G: 0x78, B: 0xd4, A: 0xff}

// onTile puts a Store app's picture in the middle of a coloured tile, as Windows does, since many
// are white and wouldn't show on their own.
func onTile(img *image.NRGBA, px int) *image.NRGBA {
	tile := image.NewNRGBA(image.Rect(0, 0, px, px))
	draw.Draw(tile, tile.Rect, image.NewUniform(tileColor), image.Point{}, draw.Src)
	size := img.Rect.Size()
	draw.Draw(tile, img.Rect.Add(image.Pt((px-size.X)/2, (px-size.Y)/2)), img, image.Point{}, draw.Over)
	return tile
}

// straightAlpha undoes the alpha the shell multiplies into an image's colours, and shows one with
// no alpha at all as it is.
func straightAlpha(buf []byte) {
	if !hasAlpha(buf) {
		for i := 3; i < len(buf); i += 4 {
			buf[i] = 255
		}
		return
	}
	for i := 0; i+3 < len(buf); i += 4 {
		a := int(buf[i+3])
		if a == 0 || a == 255 {
			continue
		}
		for c := range 3 {
			buf[i+c] = uint8(min(255, (int(buf[i+c])*255+a/2)/a))
		}
	}
}

// OpenApps is the apps with a window open: where the exe of each is, by its lowercase file name, and
// the Start menu IDs of those in a frame.
func OpenApps() (paths map[string]string, ids []string) {
	paths = map[string]string{}
	for _, w := range mainWindows() {
		if w.id != "" {
			ids = append(ids, w.id)
		} else {
			paths[strings.ToLower(filepath.Base(w.path))] = w.path
		}
	}
	return paths, ids
}

var (
	procSHGetPropertyStoreForWindow = shell32.NewProc("SHGetPropertyStoreForWindow")
	procPropVariantClear            = windows.NewLazySystemDLL("ole32.dll").NewProc("PropVariantClear")
	procDwmGetWindowAttribute       = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")

	iidPropertyStore = windows.GUID{Data1: 0x886d8eeb, Data2: 0x8cf2, Data3: 0x4446, Data4: [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}
	// pkeyAppUserModelID is PKEY_AppUserModel_ID.
	pkeyAppUserModelID = struct {
		fmtid windows.GUID
		pid   uint32
	}{windows.GUID{Data1: 0x9f4c2855, Data2: 0x9f79, Data3: 0x4b39, Data4: [8]byte{0xa8, 0xd0, 0xe1, 0xd4, 0x2d, 0xe1, 0xd5, 0xf3}}, 5}
)

const (
	vtLPWSTR    = 31
	dwmaCloaked = 14
)

// propertyStore is a COM object of IPropertyStore, down to its GetValue.
type propertyStore struct {
	vtbl *struct{ queryInterface, addRef, release, getCount, getAt, getValue uintptr }
}

// windowAppID is the Start menu ID a window goes by, "" when it has none.
func windowAppID(hwnd windows.HWND) string {
	var store *propertyStore
	r, _, _ := procSHGetPropertyStoreForWindow.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store)))
	if r != 0 || store == nil {
		return ""
	}
	defer func() { _, _, _ = syscall.SyscallN(store.vtbl.release, uintptr(unsafe.Pointer(store))) }()
	// A PROPVARIANT: its type, then its value, which can take two pointers.
	var value struct {
		vt    uint16
		_     [3]uint16
		text  *uint16
		_     uintptr
		extra uint32
	}
	r, _, _ = syscall.SyscallN(store.vtbl.getValue, uintptr(unsafe.Pointer(store)), uintptr(unsafe.Pointer(&pkeyAppUserModelID)), uintptr(unsafe.Pointer(&value)))
	if r != 0 {
		return ""
	}
	defer func() { _, _, _ = procPropVariantClear.Call(uintptr(unsafe.Pointer(&value))) }()
	if value.vt != vtLPWSTR || value.text == nil {
		return ""
	}
	return windows.UTF16PtrToString(value.text)
}

// cloaked tells whether Windows keeps a window out of sight though it counts as visible.
func cloaked(hwnd windows.HWND) bool {
	var how uint32
	r, _, _ := procDwmGetWindowAttribute.Call(uintptr(hwnd), dwmaCloaked, uintptr(unsafe.Pointer(&how)), unsafe.Sizeof(how))
	return r == 0 && how != 0
}
