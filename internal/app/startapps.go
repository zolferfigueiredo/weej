//go:build windows

package app

import (
	"cmp"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/platform/sys"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

const (
	// startAppsMaxAge is how old the Start menu's apps can get before Settings reads them again.
	startAppsMaxAge = 10 * time.Second
	// iconBatch is how many icons go to Settings at once, so the first ones show soon.
	iconBatch = 24
	// iconReaders is how many threads read icons, each of which takes the shell a while.
	iconReaders = 4
)

// refreshStartApps reads the Start menu's apps again in the background, then calls then.
func (app *App) refreshStartApps(then func()) {
	app.appCacheMu.Lock()
	if app.startBusy {
		app.startThen = append(app.startThen, then)
		app.appCacheMu.Unlock()
		return
	}
	app.startBusy = true
	app.appCacheMu.Unlock()

	go func() {
		var found []core.StartApp
		var err error
		winui.OnShellThread(func() { found, err = winui.StartApps() })
		if err != nil {
			app.log("Could not read the Start menu's apps: " + err.Error())
		}
		libraries := steamLibraries()
		entries := core.AppEntries(found, func(a core.StartApp) string { return startAppPath(a, libraries) })
		self := core.ExeName(app.self)
		entries = slices.DeleteFunc(entries, func(e core.AppEntry) bool { return e.Exe == self })

		app.appCacheMu.Lock()
		if err == nil {
			app.startApps = entries
			// What was found without the list may have a poorer name or icon, or none.
			for _, e := range entries {
				if e.Exe == "" {
					continue
				}
				delete(app.appName, e.Exe)
				delete(app.appMissAt, e.Exe)
				if isStoreApp(e) {
					delete(app.appIcon, e.Exe)
				}
			}
			clear(app.exeIcons)
		}
		app.startAt, app.startBusy = time.Now(), false
		waiting := app.startThen
		app.startThen = nil
		app.appCacheMu.Unlock()
		for _, fn := range append([]func(){then}, waiting...) {
			if fn != nil {
				fn()
			}
		}
	}()
}

// startAppPath is the exe of an app whose shortcut doesn't name it.
func startAppPath(a core.StartApp, libraries []string) string {
	if id, ok := core.SteamGameID(a.Target); ok {
		return steamGamePath(a.Name, id, libraries)
	}
	if a.Package == "" {
		return ""
	}
	id := a.ID[strings.LastIndex(a.ID, "!")+1:]
	manifest, err := os.ReadFile(filepath.Join(a.Package, "AppxManifest.xml"))
	if err != nil {
		return ""
	}
	exe := core.ManifestExe(manifest, id)
	if exe == "" {
		return ""
	}
	path := filepath.Join(a.Package, exe)
	// A manifest can name a helper (Spotify's names SpotifyMigrator.exe) with the app beside it.
	if own := existingExe(filepath.Join(filepath.Dir(path), id+".exe")); own != "" {
		return own
	}
	return existingExe(path)
}

func steamGamePath(name, id string, libraries []string) string {
	for _, lib := range libraries {
		acf, err := os.ReadFile(filepath.Join(lib, "steamapps", "appmanifest_"+id+".acf"))
		if err != nil {
			continue
		}
		dir := core.SteamInstallDir(string(acf))
		if dir == "" {
			return ""
		}
		var exes []string
		walkExes(filepath.Join(lib, "steamapps", "common", dir), 4, "", func(path string) { exes = append(exes, path) })
		return core.GameExe(name, exes)
	}
	return ""
}

// steamLibraries is the folders Steam keeps games in, its own first; none without Steam.
func steamLibraries() []string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	steam, _, err := k.GetStringValue("SteamPath")
	k.Close()
	if err != nil || steam == "" {
		return nil
	}
	out := []string{filepath.Clean(steam)}
	if vdf, err := os.ReadFile(filepath.Join(out[0], "steamapps", "libraryfolders.vdf")); err == nil {
		for _, lib := range core.SteamLibraries(string(vdf)) {
			lib = filepath.Clean(lib)
			if !slices.ContainsFunc(out, func(l string) bool { return strings.EqualFold(l, lib) }) {
				out = append(out, lib)
			}
		}
	}
	return out
}

// startApp is the Start menu's app that match picks, as the list was last read.
func (app *App) startApp(match func(core.AppEntry) bool) (core.AppEntry, bool) {
	app.appCacheMu.Lock()
	defer app.appCacheMu.Unlock()
	if i := slices.IndexFunc(app.startApps, match); i >= 0 {
		return app.startApps[i], true
	}
	return core.AppEntry{}, false
}

func (app *App) startAppByExe(exe string) (core.AppEntry, bool) {
	return app.startApp(func(e core.AppEntry) bool { return e.Exe == exe })
}

// openApp brings the app a button names to the front, or starts it when it has no window.
func (app *App) openApp(target string) {
	e := core.AppEntry{Exe: core.ExeName(target)}
	if core.IsStartTarget(target) {
		e, _ = app.startApp(func(e core.AppEntry) bool { return e.Open == target })
	}
	if (e.Exe == "" && e.ID == "") || !winui.FocusApp(e.Exe, e.ID) {
		launch(target)
	}
}

func (app *App) closeApp(exe string) {
	e, _ := app.startAppByExe(exe)
	winui.CloseApp(exe, e.ID)
}

// needsStartApps tells whether a board's knobs or buttons use an app the Start menu's list says
// more about: its windows, its name or its icon.
func needsStartApps(devices []core.Device) bool {
	for _, d := range devices {
		if len(d.Apps()) > 0 {
			return true
		}
	}
	for _, p := range allProfiles(devices) {
		for _, actions := range p.Buttons {
			for _, a := range actions {
				if target, ok := a.OpenApp(); ok && core.IsStartTarget(target) {
					return true
				}
				if _, ok := a.CloseApp(); ok {
					return true
				}
			}
		}
	}
	return false
}

// readIcon is the icon of the exe at path. A Store app's exe often has none in it, so its icon is
// the one the Start menu shows.
func (app *App) readIcon(path string, px int) *image.NRGBA {
	var icon *image.NRGBA
	if e, ok := app.startAppByExe(core.ExeName(path)); ok && isStoreApp(e) {
		winui.OnShellThread(func() { icon = winui.StartAppIcon(e.ID, px) })
	}
	if icon == nil {
		icon = winui.ExeIcon(path, px)
	}
	return icon
}

// isStoreApp tells by the ID, which for a Store app is its package's name, "!" and the app's own.
func isStoreApp(e core.AppEntry) bool { return strings.Contains(e.ID, "!") }

// buttonApps is the names and icons of the apps the buttons open and close, by what follows "open:"
// or "close:".
func (app *App) buttonApps(devices []core.Device) (names, icons map[string]string) {
	names, icons = map[string]string{}, map[string]string{}
	for _, p := range allProfiles(devices) {
		for _, actions := range p.Buttons {
			for _, a := range actions {
				if exe, ok := a.CloseApp(); ok {
					names[exe], icons[exe] = app.resolveApp(exe), app.appIconDataURLFor(exe)
				}
				target, ok := a.OpenApp()
				if !ok {
					continue
				}
				if core.IsStartTarget(target) {
					if e, ok := app.startApp(func(e core.AppEntry) bool { return e.Open == target }); ok {
						names[target], icons[target] = e.Name, app.startIcon(e.ID)
					}
				} else if name := fileDescription(target); name != "" {
					names[target], icons[target] = name, app.appIconDataURLFor(core.ExeName(target))
				}
			}
		}
	}
	return names, icons
}

// startIcon is the icon the Start menu shows for one of its apps, read once.
func (app *App) startIcon(id string) string {
	app.startIconMu.Lock()
	defer app.startIconMu.Unlock()
	icon, ok := app.startIcons[id]
	if !ok {
		winui.OnShellThread(func() { icon = pngDataURL(winui.StartAppIcon(id, startIconPx)) })
		app.startIcons[id] = icon
	}
	return icon
}

// sendButtonApps sends them again once the Start menu's apps are read.
func (app *App) sendButtonApps() {
	if win := app.settingsWin; win != nil {
		names, icons := app.buttonApps(app.snapshotSettings().Devices)
		win.Send(map[string]any{"type": "appNames", "names": names, "icons": icons})
	}
}

// startIconPx is the largest the pages show an app's icon, at 200% scaling.
const startIconPx = 48

type appChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Open string `json:"open"`
	Exe  string `json:"exe"`
	Icon string `json:"icon,omitempty"`
}

// notApps have windows but are Windows' own or show another app's.
var notApps = []string{"applicationframehost.exe", "explorer.exe", "msedgewebview2.exe", "searchhost.exe", "shellexperiencehost.exe", "startmenuexperiencehost.exe", "textinputhost.exe"}

// appChoices is what Settings offers to pick: the Start menu's apps, then those with a window or a
// sound that it doesn't list, and the exes of those open and of those playing.
func (app *App) appChoices() (choices []appChoice, open, playing []string) {
	paths, ids := winui.OpenApps()
	if app.audio != nil {
		playing = app.audio.Playing()
	}
	app.appCacheMu.Lock()
	entries := app.startApps
	app.appCacheMu.Unlock()

	skip := map[string]bool{core.ExeName(app.self): true, "": true}
	for _, e := range entries {
		choices = append(choices, appChoice{ID: e.ID, Name: e.Name, Open: e.Open, Exe: e.Exe})
		skip[e.Exe] = true
	}
	extra := func(exe, path string) {
		if skip[exe] {
			return
		}
		skip[exe] = true
		if path == "" {
			path = app.resolveAppPath(exe)
		} else {
			app.rememberAppPath(exe, path)
		}
		choices = append(choices, appChoice{ID: "exe:" + exe, Name: app.resolveApp(exe), Open: path, Exe: exe, Icon: app.appIconDataURLFor(exe)})
	}
	for _, id := range ids {
		if e, ok := app.startApp(func(e core.AppEntry) bool { return strings.EqualFold(e.ID, id) }); ok && e.Exe != "" {
			open = append(open, e.Exe)
		}
	}
	for exe, path := range paths {
		if !slices.Contains(notApps, exe) {
			open = append(open, exe)
			extra(exe, path)
		}
	}
	for _, exe := range playing {
		extra(exe, "")
	}
	return choices, open, playing
}

func (app *App) rememberAppPath(exe, path string) {
	app.appCacheMu.Lock()
	app.appPath[exe] = path
	delete(app.appMissAt, exe)
	app.appCacheMu.Unlock()
}

// openAppPicker hands Settings the apps to pick from: at once as last read, and again once read anew.
func (app *App) openAppPicker() {
	app.appCacheMu.Lock()
	have, stale := len(app.startApps) > 0, time.Since(app.startAt) > startAppsMaxAge
	app.appCacheMu.Unlock()
	if have {
		go app.sendApps()
	}
	if stale || !have {
		app.refreshStartApps(app.sendApps)
	}
}

func (app *App) sendApps() {
	win := app.settingsWin
	if win == nil {
		return
	}
	choices, open, playing := app.appChoices()
	win.Send(map[string]any{"type": "apps", "apps": choices, "open": open, "playing": playing})
	app.sendAppIcons(choices, append(open, playing...))
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// sendAppIcons sends the Start menu's icons in batches: the ones read before, then those of the
// apps in use, which Settings lists first.
func (app *App) sendAppIcons(choices []appChoice, inUse []string) {
	app.startIconMu.Lock()
	defer app.startIconMu.Unlock()
	known := map[string]string{}
	var missing []string
	choices = slices.Clone(choices)
	slices.SortStableFunc(choices, func(a, b appChoice) int {
		return cmp.Compare(btoi(!slices.Contains(inUse, a.Exe)), btoi(!slices.Contains(inUse, b.Exe)))
	})
	for _, c := range choices {
		if c.Icon != "" {
			continue
		}
		if icon, ok := app.startIcons[c.ID]; ok {
			known[c.ID] = icon
		} else {
			missing = append(missing, c.ID)
		}
	}
	send := func(icons map[string]string) {
		if win := app.settingsWin; win != nil && len(icons) > 0 {
			win.Send(map[string]any{"type": "appIcons", "icons": icons})
		}
	}
	send(known)
	if len(missing) == 0 {
		return
	}
	batches := make(chan []string)
	var readers sync.WaitGroup
	var mu sync.Mutex
	for range iconReaders {
		readers.Go(func() {
			winui.OnShellThread(func() {
				for ids := range batches {
					icons := map[string]string{}
					for _, id := range ids {
						if icon := pngDataURL(winui.StartAppIcon(id, startIconPx)); icon != "" {
							icons[id] = icon
						}
					}
					mu.Lock()
					for _, id := range ids {
						app.startIcons[id] = icons[id]
					}
					mu.Unlock()
					send(icons)
				}
			})
		})
	}
	for ids := range slices.Chunk(missing, iconBatch) {
		if app.settingsWin == nil {
			break
		}
		batches <- ids
	}
	close(batches)
	readers.Wait()
}

// handleAppChosen puts an app picked by name on a knob. Where the list has it wins over an exe of
// the same name elsewhere.
func (app *App) handleAppChosen(data []byte) {
	var msg struct {
		Knob int    `json:"knob"`
		Exe  string `json:"exe"`
	}
	if err := json.Unmarshal(data, &msg); err != nil || msg.Exe == "" {
		return
	}
	if e, ok := app.startAppByExe(msg.Exe); ok && e.Path != "" {
		app.forgetApp(e.Exe)
		app.rememberAppPath(e.Exe, e.Path)
	}
	app.sendAppPicked(msg.Knob, msg.Exe)
}

// sendAppPicked has Settings put an app on a knob, with its name and icon for the list of jobs.
func (app *App) sendAppPicked(knob int, exe string) {
	name := app.resolveApp(exe)
	job := core.Job{Kind: core.JobApp, Exe: exe}
	entry := catalogEntry{
		Section: sectionName(job.Section()),
		Job:     job,
		Title:   name,
		Short:   name,
		Icon:    app.appIconDataURLFor(exe),
	}
	if win := app.settingsWin; win != nil {
		win.Send(map[string]any{"type": "appPicked", "knob": knob, "entry": entry})
	}
}

// launchDir is the folder an app starts in: its own, or the user's for what isn't a file.
func launchDir(target string) string {
	if core.IsStartTarget(target) {
		return sys.ExpandEnv("%USERPROFILE%")
	}
	return filepath.Dir(target)
}
