//go:build windows

package display

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dxva2 = windows.NewLazySystemDLL("dxva2.dll")

	procGetNumberOfPhysicalMonitorsFromHMONITOR = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysicalMonitorsFromHMONITOR         = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyPhysicalMonitors                 = dxva2.NewProc("DestroyPhysicalMonitors")
	procGetVCPFeatureAndVCPFeatureReply         = dxva2.NewProc("GetVCPFeatureAndVCPFeatureReply")
	procSetVCPFeature                           = dxva2.NewProc("SetVCPFeature")
)

const (
	ddcMinInterval = 50 * time.Millisecond
	// ddcAttempts is how often a write is tried before its screen counts as out of DDC/CI's reach, since
	// a monitor misses one now and then.
	ddcAttempts = 3

	vcpBrightness = 0x10
	vcpContrast   = 0x12
)

type physicalMonitor struct {
	Handle      windows.Handle
	Description [128]uint16
}

type ddcKey struct {
	screen int
	vcp    byte
}

type vcpKey struct {
	id  string
	vcp byte
}

type screenState int

const (
	screenUntried screenState = iota
	screenReached
	screenUnreachable
)

// DDC serializes DDC/CI writes through one goroutine: dxva2 wants them one at a time, and
// several targets settle on the same physical monitor if they're written too close together.
type DDC struct {
	log func(string)
	// shade dims a screen that DDC/CI can't reach, such as a virtual one, to percent. 100 clears it.
	shade func(id string, percent int)

	mu      sync.Mutex
	pending map[ddcKey]int
	wake    chan struct{}
	done    chan struct{}
	wg      sync.WaitGroup

	// Only run's goroutine touches these. monitors and send are Monitors and writeVCP but in tests.
	monitors func() []Monitor
	send     func(m Monitor, vcp byte, percent int) error
	screens  map[string]screenState
	maximums map[vcpKey]uint32
}

func NewDDC(log func(string), shade func(id string, percent int)) *DDC {
	d := &DDC{
		log:      log,
		shade:    shade,
		pending:  make(map[ddcKey]int),
		wake:     make(chan struct{}, 1),
		done:     make(chan struct{}),
		monitors: Monitors,
		screens:  map[string]screenState{},
		maximums: map[vcpKey]uint32{},
	}
	d.send = d.writeVCP
	d.wg.Add(1)
	go d.run()
	return d
}

func (d *DDC) Set(screen int, vcp byte, percent int) {
	d.mu.Lock()
	d.pending[ddcKey{screen, vcp}] = percent
	d.mu.Unlock()
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

func (d *DDC) Close() {
	close(d.done)
	d.wg.Wait()
}

func (d *DDC) run() {
	defer d.wg.Done()

	var lastWrite time.Time

	for {
		select {
		case <-d.done:
			return
		case <-d.wake:
		}

		for {
			d.mu.Lock()
			var key ddcKey
			var percent int
			found := false
			for k, v := range d.pending {
				key, percent, found = k, v, true
				break
			}
			if found {
				delete(d.pending, key)
			}
			d.mu.Unlock()
			if !found {
				break
			}

			if !d.wait(ddcMinInterval - time.Since(lastWrite)) {
				return
			}
			d.write(key.screen, key.vcp, percent)
			lastWrite = time.Now()
		}
	}
}

// wait is false once DDC closes.
func (d *DDC) wait(t time.Duration) bool {
	if t <= 0 {
		return true
	}
	select {
	case <-time.After(t):
		return true
	case <-d.done:
		return false
	}
}

func (d *DDC) write(screen int, vcp byte, percent int) {
	mons := d.monitors()
	i := slices.IndexFunc(mons, func(m Monitor) bool { return m.Screen == screen })
	if i < 0 {
		return // screen beyond the connected count: ignore it
	}
	m := mons[i]

	attempts := ddcAttempts
	if d.screens[m.ID] == screenUnreachable {
		attempts = 1
	}
	err := d.send(m, vcp, percent)
	for n := 1; err != nil && n < attempts; n++ {
		if !d.wait(ddcMinInterval) {
			return
		}
		err = d.send(m, vcp, percent)
	}

	if err == nil {
		d.screens[m.ID] = screenReached
	} else if d.screens[m.ID] == screenUntried {
		d.screens[m.ID] = screenUnreachable
		if d.log != nil {
			d.log(fmt.Sprintf("Screen %d (%s) doesn't answer over DDC/CI, so its brightness dims the picture: %v", screen+1, m.Name, err))
		}
	}
	if vcp != vcpBrightness {
		return
	}
	switch {
	case err == nil:
		d.shade(m.ID, 100)
	case d.screens[m.ID] == screenUnreachable:
		d.shade(m.ID, percent)
	}
}

func (d *DDC) writeVCP(m Monitor, vcp byte, percent int) error {
	var count uint32
	ok, _, err := procGetNumberOfPhysicalMonitorsFromHMONITOR.Call(m.Handle, uintptr(unsafe.Pointer(&count)))
	if ok == 0 {
		return fmt.Errorf("no physical monitor: %w", err)
	}
	if count == 0 {
		return errors.New("no physical monitor")
	}

	monitors := make([]physicalMonitor, count)
	ok, _, err = procGetPhysicalMonitorsFromHMONITOR.Call(m.Handle, uintptr(count), uintptr(unsafe.Pointer(&monitors[0])))
	if ok == 0 {
		return fmt.Errorf("physical monitor: %w", err)
	}
	defer procDestroyPhysicalMonitors.Call(uintptr(count), uintptr(unsafe.Pointer(&monitors[0])))

	h := monitors[0].Handle
	key := vcpKey{m.ID, vcp}
	limit, cached := d.maximums[key]
	if !cached {
		var current, maximum uint32
		ret, _, _ := procGetVCPFeatureAndVCPFeatureReply.Call(uintptr(h), uintptr(vcp), 0, uintptr(unsafe.Pointer(&current)), uintptr(unsafe.Pointer(&maximum)))
		limit = maximum
		if ret == 0 || maximum == 0 {
			limit = 100
		}
		d.maximums[key] = limit
	}

	value := uint32(percent) * limit / 100
	if ret, _, err := procSetVCPFeature.Call(uintptr(h), uintptr(vcp), uintptr(value)); ret == 0 {
		return fmt.Errorf("setting 0x%02X: %w", vcp, err)
	}
	return nil
}
