//go:build windows

package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/lang"
	"github.com/zolferfigueiredo/weej/internal/platform/audio"
	"github.com/zolferfigueiredo/weej/internal/platform/display"
	"github.com/zolferfigueiredo/weej/internal/platform/nightlight"
	"github.com/zolferfigueiredo/weej/internal/platform/sys"
	"github.com/zolferfigueiredo/weej/internal/platform/via"
	"github.com/zolferfigueiredo/weej/internal/platform/zoom"
	"github.com/zolferfigueiredo/weej/internal/ui/web"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

func (app *App) setup(l *winui.Loop) {
	app.loop = l
	web.SetLogger(func(msg string) { app.log(msg) })

	webVersion, webOK := web.Available()
	if !webOK {
		app.log("WebView2 is not available; no window can open")
	} else {
		app.log("WebView2 available: " + webVersion)
	}

	data, _ := os.ReadFile(sys.SettingsPath())
	code, known := settingsFileLanguage(data)
	if !known {
		code = lang.Detect(sys.PreferredUILanguages())
	}
	settings := core.DecodeSettings(data, lang.T(code, "default_profile", nil))
	if !lang.Valid(settings.Language) {
		settings.Language = code
	}
	if app.changes.carryOldSwitch() {
		settings.ChangeLog = true
	}
	app.changes.Set(settings.ChangeLog)
	settings = settings.ForVersion(core.AppVersion)
	app.persistSettings(settings)

	app.printStartupSummary()
	app.note("WeeJ %s started", core.AppVersion)
	app.refreshInstalled()

	audioW, err := audio.Start(app.log, app.changes)
	if err != nil {
		app.log("Could not start the audio worker: " + err.Error())
	}
	app.audio = audioW
	app.ddc = display.NewDDC(app.log, app.shadeScreen)
	app.via = via.NewVIA(app.log)
	app.zoom = zoom.New(app.log)
	app.nightlight = nightlight.New(app.log)

	app.setupTray(l)
	app.checkUpdateComplete()

	l.OnMessage("OpenSettings", func() { app.openSettings("") })
	l.OnMessage("Quit", app.quit)
	// Windows may end the process as soon as this returns, so it can't wait for a window to close.
	l.OnEndSession(app.quitNow)
	l.Hotkeys().OnHotkey(app.onHotkey)
	app.registerHotkeys(settings)
	app.syncRunners(settings.Devices)
	if needsStartApps(settings.Devices) {
		app.refreshStartApps(nil)
	}
	app.keepAppVolumes(settings)
	app.applyLights(settings.Devices)
	// The first start asks for the language, then how many boards there are, which is also what
	// Settings opens on as long as there are none.
	if !known {
		l.Invoke(func() { app.openSettings("language") })
	} else if len(settings.Devices) == 0 && webOK {
		l.Invoke(func() { app.openSettings("") })
	}

	app.setupAutoUpdateChecks()

	if app.testNotifications {
		app.postTestNotification()
	}
}

func settingsFileLanguage(data []byte) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	var probe struct {
		Language string `json:"language"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return "", false
	}
	if !lang.Valid(probe.Language) {
		return "", false
	}
	return probe.Language, true
}

func (app *App) printStartupSummary() { app.printSetup(app.log) }

// printSetup writes each board, its profile in use and what each of its controls does.
func (app *App) printSetup(out func(string)) {
	tr := app.trFunc()
	for _, d := range app.snapshotSettings().Devices {
		state := "on"
		if !d.Enabled {
			state = "off"
		}
		port := d.Port
		if port == "" {
			port = "automatic"
		}
		p := d.ActiveProfile()
		out(fmt.Sprintf("board %s, %s (%s, %s, %s), profile %s", d.ID, d.Name, d.Type, port, state, p.Name))
		for i, c := range d.Controls {
			if c.Kind == core.KindButton {
				continue
			}
			var titles []string
			if i < len(p.Jobs) {
				for _, job := range p.Jobs[i] {
					titles = append(titles, job.Title(tr, app.appDisplayName))
				}
			}
			if len(titles) == 0 {
				titles = []string{app.tr("job.empty")}
			}
			out(fmt.Sprintf("  control %d, %s %s, input %d: %s", i, c.Kind, core.Letter(i), c.Input, strings.Join(titles, ", ")))
		}
	}
}

func (app *App) shutdown() {
	app.shutdownOnce.Do(func() {
		if app.unsaved {
			app.writeSettings()
		}
		if app.zoom != nil {
			app.zoom.Off()
		}
		app.endWizard(false)
		app.mu.Lock()
		loopback := app.loopback
		app.loopback = nil
		app.mu.Unlock()
		if loopback != nil {
			loopback.Stop()
		}
		app.stopRunners()
		if app.audio != nil {
			app.audio.Close()
		}
		if app.ddc != nil {
			app.ddc.Close()
		}
		if app.via != nil {
			app.via.Close()
		}
	})
}
