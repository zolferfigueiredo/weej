//go:build windows

package app

import (
	"slices"
	"time"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/platform/sys"
)

// snapshotSettings has its own list of boards, so changing one in it leaves alone what the boards'
// goroutines read.
func (app *App) snapshotSettings() core.Settings {
	app.mu.Lock()
	defer app.mu.Unlock()
	s := app.settings
	s.Devices = slices.Clone(s.Devices)
	return s
}

func (app *App) replaceSettings(s core.Settings) {
	app.mu.Lock()
	app.settings = s
	app.mu.Unlock()
}

// persistSettings makes s the settings and writes them. While they can't be written they stay in
// memory and are tried again, so no change is lost as long as WeeJ runs. UI thread only.
func (app *App) persistSettings(s core.Settings) {
	app.replaceSettings(s)
	app.keepAppVolumes(s)
	app.writeSettings()
}

func (app *App) writeSettings() {
	data, err := core.EncodeSettings(app.snapshotSettings())
	if err == nil {
		err = sys.WriteFileAtomic(sys.SettingsPath(), data)
	}
	if failed := err != nil; failed != app.unsaved {
		app.unsaved = failed
		if failed {
			app.log("Could not save settings: " + err.Error())
			app.loop.After(2*time.Second, app.saveAgain)
		}
		if win := app.settingsWin; win != nil {
			win.Send(map[string]any{"type": "saveState", "failed": failed})
		}
	}
}

func (app *App) saveAgain() {
	if !app.unsaved {
		return
	}
	app.writeSettings()
	if app.unsaved {
		app.loop.After(2*time.Second, app.saveAgain)
	}
}
