//go:build windows

package audio

import (
	"sort"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	wca "github.com/moutend/go-wca/pkg/wca"
	"golang.org/x/sys/windows"

	"github.com/zolferfigueiredo/weej/internal/core"
)

// getProcessIdQuirk is AUDCLNT_S_NO_CURRENT_PROCESS (0x0889000D) in decimal. GetProcessId
// returns it for the system-sounds session and for multi-process (e.g. UWP) sessions; the pid
// it wrote may still be usable in the latter case.
const getProcessIdQuirk = "143196173"

type sessionInfo struct {
	key            string
	pid            uint32
	exe            string
	isSystemSounds bool
	state          uint32
}

func (a *Audio) registerDeviceChangeNotification() {
	client := newDeviceNotifier(func() {
		select {
		case a.deviceChanged <- struct{}{}:
		default:
		}
	})

	// go-wca only passes the pointer on, so the notifier stands in for its own type. It is
	// never unregistered: a one-time setup for the life of the process.
	if err := a.enumerator.RegisterEndpointNotificationCallback((*wca.IMMNotificationClient)(unsafe.Pointer(client))); err != nil {
		a.logOnce("register-device-notify", "Could not watch for default device changes: "+err.Error())
		return
	}
	a.notifyClient = client
}

func (a *Audio) defaultEndpoint(flow uint32) (*wca.IMMDevice, error) {
	var dev *wca.IMMDevice
	if err := a.enumerator.GetDefaultAudioEndpoint(flow, wca.EConsole, &dev); err != nil {
		return nil, err
	}
	return dev, nil
}

// rangeActiveRenderEndpoints is false when the outputs could not be listed.
func (a *Audio) rangeActiveRenderEndpoints(fn func(endpoint *wca.IMMDevice)) bool {
	var collection *wca.IMMDeviceCollection
	if err := a.enumerator.EnumAudioEndpoints(wca.ERender, wca.DEVICE_STATE_ACTIVE, &collection); err != nil {
		a.logOnce("enum-endpoints", "Could not list audio output devices: "+err.Error())
		return false
	}
	defer collection.Release()

	var count uint32
	if err := collection.GetCount(&count); err != nil {
		a.logOnce("enum-endpoints-count", "Could not count audio output devices: "+err.Error())
		return false
	}

	for i := uint32(0); i < count; i++ {
		var dev *wca.IMMDevice
		if err := collection.Item(i, &dev); err != nil {
			continue
		}
		fn(dev)
		dev.Release()
	}
	return true
}

// eachRenderSession is false when the endpoint's sessions could not be listed.
func (a *Audio) eachRenderSession(endpoint *wca.IMMDevice, fn func(info sessionInfo, vol *wca.ISimpleAudioVolume)) bool {
	var manager *wca.IAudioSessionManager2
	if err := endpoint.Activate(wca.IID_IAudioSessionManager2, wca.CLSCTX_ALL, nil, &manager); err != nil {
		a.logOnce("activate-session-manager", "Could not activate an audio session manager: "+err.Error())
		return false
	}
	defer manager.Release()

	var enumerator *wca.IAudioSessionEnumerator
	if err := manager.GetSessionEnumerator(&enumerator); err != nil {
		a.logOnce("session-enumerator", "Could not get an audio session enumerator: "+err.Error())
		return false
	}
	defer enumerator.Release()

	var count int
	if err := enumerator.GetCount(&count); err != nil {
		a.logOnce("session-count", "Could not count audio sessions: "+err.Error())
		return false
	}

	for i := 0; i < count; i++ {
		var ctrl *wca.IAudioSessionControl
		if err := enumerator.GetSession(i, &ctrl); err != nil {
			continue
		}

		dispatch, err := ctrl.QueryInterface(wca.IID_IAudioSessionControl2)
		ctrl.Release()
		if err != nil {
			continue
		}
		ctrl2 := (*wca.IAudioSessionControl2)(unsafe.Pointer(dispatch))

		info, ok := a.describeSession(ctrl2)
		if !ok {
			ctrl2.Release()
			continue
		}

		volDispatch, err := ctrl2.QueryInterface(wca.IID_ISimpleAudioVolume)
		if err != nil {
			ctrl2.Release()
			continue
		}
		vol := (*wca.ISimpleAudioVolume)(unsafe.Pointer(volDispatch))

		fn(info, vol)

		ctrl2.Release()
	}
	return true
}

func (a *Audio) describeSession(ctrl2 *wca.IAudioSessionControl2) (sessionInfo, bool) {
	isSystemSounds := ctrl2.IsSystemSoundsSession() == nil

	var pid uint32
	if err := ctrl2.GetProcessId(&pid); err != nil {
		if !isSystemSounds && !strings.Contains(err.Error(), getProcessIdQuirk) {
			return sessionInfo{}, false
		}
	}

	var state uint32
	_ = ctrl2.GetState(&state)

	var key string
	if err := ctrl2.GetSessionIdentifier(&key); err != nil || key == "" {
		key = "pid:" + strconv.FormatUint(uint64(pid), 10)
	}

	var exe string
	if !isSystemSounds {
		exe = a.exeForPID(pid)
	}

	return sessionInfo{key: key, pid: pid, exe: exe, isSystemSounds: isSystemSounds, state: state}, true
}

func (a *Audio) exeForPID(pid uint32) string {
	if pid == 0 {
		return ""
	}
	if exe, ok := a.exeCache[pid]; ok {
		return exe
	}
	exe := lookupExeName(pid)
	if exe != "" {
		a.exeCache[pid] = exe
	}
	return exe
}

func lookupExeName(pid uint32) string {
	if path := processImagePath(pid); path != "" {
		return core.ExeName(path)
	}
	return ""
}

func processImagePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(h) }()

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

// setSessionVolume sets a session's volume, and for the change log, says why.
func (a *Audio) setSessionVolume(info sessionInfo, vol *wca.ISimpleAudioVolume, level float64, why string) {
	if a.noting() {
		var from float32
		if vol.GetMasterVolume(&from) == nil {
			a.wrote(info.key, sessionName(info)+" volume", from, float32(level), why)
		}
	}
	a.seen[info.key] = float32(level)
	if err := vol.SetMasterVolume(float32(level), eventCtx); err != nil {
		a.logOnce("set-session-volume", "Could not set a session volume: "+err.Error())
	}
}

// endpointVolume is the default output's (wca.ERender) or input's (wca.ECapture) volume, nil
// when there is none.
func (a *Audio) endpointVolume(flow uint32) *wca.IAudioEndpointVolume {
	name, endpoint, role := "output", "render", "master"
	if flow == wca.ECapture {
		name, endpoint, role = "input", "capture", "mic"
	}
	dev, err := a.defaultEndpoint(flow)
	if err != nil {
		a.logOnce("default-"+endpoint+"-endpoint", "Could not find the default "+name+" device: "+err.Error())
		return nil
	}
	defer dev.Release()

	var vol *wca.IAudioEndpointVolume
	if err := dev.Activate(wca.IID_IAudioEndpointVolume, wca.CLSCTX_ALL, nil, &vol); err != nil {
		a.logOnce("activate-"+role+"-volume", "Could not activate the "+name+" volume control: "+err.Error())
		return nil
	}
	return vol
}

// applyMaster unmutes the output too, as the volume keys do.
func (a *Audio) applyMaster(level float64) {
	vol := a.endpointVolume(wca.ERender)
	if vol == nil {
		return
	}
	defer vol.Release()

	var muted bool
	if a.noting() {
		var from float32
		if vol.GetMasterVolumeLevelScalar(&from) == nil {
			a.wrote("Speaker volume", "Speaker volume", from, float32(level), "its knob")
		}
	}
	a.seen["Speaker volume"] = float32(level)
	if vol.GetMute(&muted) == nil && muted {
		a.seen["Speaker volume mute"] = 0
		if a.noting() {
			a.changes.Note("Speaker volume: unmuted, by WeeJ: its knob turned")
		}
		if err := vol.SetMute(false, eventCtx); err != nil {
			a.logOnce("set-master-mute", "Could not unmute the output: "+err.Error())
		}
	}
	if err := vol.SetMasterVolumeLevelScalar(float32(level), eventCtx); err != nil {
		a.logOnce("set-master-volume", "Could not set the output volume: "+err.Error())
	}
}

func (a *Audio) applyMic(level float64) {
	vol := a.endpointVolume(wca.ECapture)
	if vol == nil {
		return
	}
	defer vol.Release()

	if a.noting() {
		var from float32
		if vol.GetMasterVolumeLevelScalar(&from) == nil {
			a.wrote("Microphone volume", "Microphone volume", from, float32(level), "its knob")
		}
	}
	a.seen["Microphone volume"] = float32(level)
	if err := vol.SetMasterVolumeLevelScalar(float32(level), eventCtx); err != nil {
		a.logOnce("set-mic-volume", "Could not set the input volume: "+err.Error())
	}
}

// readLevel is where a job's volume is now, or -1: the output's, the input's, or that of an app,
// the one in front or Other apps, from a session of theirs or else where a knob last set it.
func (a *Audio) readLevel(job core.Job) float64 {
	switch job.Kind {
	case core.JobMaster, core.JobMicrophone:
		flow := uint32(wca.ERender)
		if job.Kind == core.JobMicrophone {
			flow = wca.ECapture
		}
		vol := a.endpointVolume(flow)
		if vol == nil {
			return -1
		}
		defer vol.Release()
		var level float32
		if vol.GetMasterVolumeLevelScalar(&level) != nil {
			return -1
		}
		return float64(level)
	case core.JobApp:
		return a.sessionLevel(func(exe string) bool { return exe == job.Exe })
	case core.JobFocusedApp:
		focused := a.exeForPID(focusedPID())
		if focused == "" {
			return -1
		}
		if level := a.sessionLevel(func(exe string) bool { return exe == focused }); level >= 0 {
			return level
		}
		if level, ok := a.volumes.Level(focused, a.selfExe); ok {
			return level
		}
	case core.JobOtherApps:
		if level := a.sessionLevel(func(exe string) bool { return a.volumes.IsOther(exe, a.selfExe) }); level >= 0 {
			return level
		}
		if level, ok := a.volumes.Others(); ok {
			return level
		}
	}
	return -1
}

// sessionLevel is the volume of the first app session whose exe matches, or -1.
func (a *Audio) sessionLevel(match func(exe string) bool) float64 {
	var level float32 = -1
	a.rangeActiveRenderEndpoints(func(endpoint *wca.IMMDevice) {
		a.eachRenderSession(endpoint, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
			defer vol.Release()
			var v float32
			if level < 0 && !info.isSystemSounds && info.exe != "" && match(info.exe) && vol.GetMasterVolume(&v) == nil {
				level = v
			}
		})
	})
	return float64(level)
}

func (a *Audio) toggleMicMute() MicState {
	vol := a.endpointVolume(wca.ECapture)
	if vol == nil {
		return MicState{}
	}
	defer vol.Release()

	var muted bool
	if err := vol.GetMute(&muted); err != nil {
		a.logOnce("get-mic-mute", "Could not read the microphone mute: "+err.Error())
		return MicState{}
	}
	a.seen["Microphone volume mute"] = boolLevel(!muted)
	if a.noting() {
		a.changes.Note("Microphone volume: muted %v, by WeeJ: a button", !muted)
	}
	if err := vol.SetMute(!muted, eventCtx); err != nil {
		a.logOnce("set-mic-mute", "Could not mute the microphone: "+err.Error())
		return MicState{}
	}
	var level float32
	_ = vol.GetMasterVolumeLevelScalar(&level)
	return MicState{Muted: !muted, OK: true, Level: float64(level)}
}

func (a *Audio) applySystemSounds(level float64) {
	dev, err := a.defaultEndpoint(wca.ERender)
	if err != nil {
		a.logOnce("default-render-endpoint", "Could not find the default output device: "+err.Error())
		return
	}
	defer dev.Release()

	a.eachRenderSession(dev, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
		defer vol.Release()
		a.knownSessions[info.key] = struct{}{}
		if info.isSystemSounds {
			a.setSessionVolume(info, vol, level, "its knob")
		}
	})
}

func (a *Audio) applyApps(levels map[string]float64) {
	a.rangeActiveRenderEndpoints(func(endpoint *wca.IMMDevice) {
		a.eachRenderSession(endpoint, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
			defer vol.Release()
			a.knownSessions[info.key] = struct{}{}
			if info.isSystemSounds || info.exe == "" {
				return
			}
			if level, ok := levels[info.exe]; ok {
				a.setSessionVolume(info, vol, level, "its knob")
			}
		})
	})
}

func (a *Audio) applyOtherApps(level float64) {
	a.rangeActiveRenderEndpoints(func(endpoint *wca.IMMDevice) {
		a.eachRenderSession(endpoint, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
			defer vol.Release()
			a.knownSessions[info.key] = struct{}{}
			if !info.isSystemSounds && info.exe != "" && a.volumes.IsOther(info.exe, a.selfExe) {
				a.setSessionVolume(info, vol, level, "the Other apps knob")
			}
		})
	})
}

// pollNewSessions runs every second and on default-device change: any session not seen before
// that matches a stored target gets that level applied right away. Sessions we've already
// handled are left alone so manual adjustments in the Windows volume mixer stick between polls.
// The known sessions and exe names are only those this poll sees, so they don't grow with every
// session and process there has been, and a pid Windows gives a new process is looked up again.
func (a *Audio) pollNewSessions() {
	clear(a.exeCache)
	seen := make(map[string]struct{}, len(a.knownSessions))
	complete := true
	listed := a.rangeActiveRenderEndpoints(func(endpoint *wca.IMMDevice) {
		complete = a.eachRenderSession(endpoint, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
			defer vol.Release()
			seen[info.key] = struct{}{}

			if _, known := a.knownSessions[info.key]; known {
				return
			}
			a.knownSessions[info.key] = struct{}{}

			if info.isSystemSounds {
				if a.haveSystemSoundsTarget {
					a.setSessionVolume(info, vol, a.systemSoundsLevel, "it just opened, so it gets the System sounds knob's level")
				}
				return
			}
			if info.exe == "" {
				return
			}
			if level, ok := a.volumes.Level(info.exe, a.selfExe); ok {
				a.setSessionVolume(info, vol, level, "it just opened, so it gets the level its knob or Other apps last set")
			}
		}) && complete
	})
	// A list cut short by an error would forget sessions still there, and set them back to their
	// target next time.
	if listed && complete {
		a.knownSessions = seen
	}
}

func (a *Audio) computePlaying() []string {
	visible := visiblePIDs()
	seen := map[string]struct{}{}

	a.rangeActiveRenderEndpoints(func(endpoint *wca.IMMDevice) {
		a.eachRenderSession(endpoint, func(info sessionInfo, vol *wca.ISimpleAudioVolume) {
			vol.Release()
			if info.isSystemSounds || info.exe == "" {
				return
			}
			if info.state != wca.AudioSessionStateActive {
				return
			}
			if _, ok := visible[info.pid]; !ok {
				return
			}
			seen[info.exe] = struct{}{}
		})
	})

	out := make([]string, 0, len(seen))
	for exe := range seen {
		out = append(out, exe)
	}
	sort.Strings(out)
	return out
}

// One callback serves every search, as findChildProcess's does.
var (
	visibleMu     sync.Mutex
	visibleFound  map[uint32]struct{}
	visibleSearch = windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		if !windows.IsWindowVisible(hwnd) {
			return 1
		}
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err == nil && pid != 0 {
			visibleFound[pid] = struct{}{}
		}
		return 1
	})
)

func visiblePIDs() map[uint32]struct{} {
	visibleMu.Lock()
	defer visibleMu.Unlock()
	visibleFound = map[uint32]struct{}{}
	_ = windows.EnumWindows(visibleSearch, nil)
	result := visibleFound
	visibleFound = nil
	return result
}
