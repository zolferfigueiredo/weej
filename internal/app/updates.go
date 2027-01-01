//go:build windows

package app

import (
	"context"
	"encoding/json"
	"maps"
	"time"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/ui/web"
	"github.com/zolferfigueiredo/weej/internal/updater"
	releasenotes "github.com/zolferfigueiredo/weej/release-notes"
)

func (app *App) setupAutoUpdateChecks() {
	look := func() {
		app.reportUsage()
		app.autoCheckUpdate()
	}
	// Often enough for Hourly, which a look every hour would miss by a moment.
	app.loop.Every(10*time.Minute, look)
	look()
}

func (app *App) fetchRelease(ctx context.Context) (updater.Release, error) {
	return updater.Check(ctx, app.updateSite(), app.snapshotSettings().ChecksBetas())
}

// setCheckBetas takes effect at once. A beta found while it was on isn't offered once it is off.
func (app *App) setCheckBetas(on bool) {
	s := app.snapshotSettings()
	s.CheckBetas, s.AvailableVersion = &on, ""
	app.persistSettings(s)
	app.pushUpdateBusy()
	app.refreshTray()
	if win := app.settingsWin; win != nil {
		win.Send(map[string]any{"type": "checkBetas", "on": on})
	}
}

// checkUpdateComplete says so in a notification, since an update installed on its own restarts
// WeeJ without anyone watching. A click on it opens what's new, which nobody was asked about.
func (app *App) checkUpdateComplete() {
	s := app.snapshotSettings()
	if s.UpdatedTo == "" || s.UpdatedTo != core.AppVersion {
		return
	}
	// Queued behind refreshTray's Invoke, which adds the icon a notification needs.
	app.loop.Invoke(func() {
		if s.HideIcon {
			app.openWhatsNew(s.UpdatedFrom)
			return
		}
		app.tray.Balloon(app.tr("update_complete"), app.trVars("updated_click", v1("version", core.AppVersion)))
		app.balloonClick = func() { app.openWhatsNew(s.UpdatedFrom) }
	})
	s2 := app.snapshotSettings()
	s2.UpdatedTo, s2.UpdatedFrom = "", ""
	app.persistSettings(s2)
}

// openWhatsNew says the update is complete, above what's new in each version since from.
func (app *App) openWhatsNew(from string) {
	err := app.openAskWindow(func() map[string]any {
		notes := core.UpdateNotes(releasenotes.All(), from, core.AppVersion, app.currentLanguage())
		return map[string]any{"updated": map[string]any{"version": core.AppVersion, "notes": notes}}
	}, nil, false)
	if err != nil {
		app.loop.Alert(app.tr("update_complete"), app.trVars("now_using", v1("version", core.AppVersion)))
	}
}

func (app *App) postTestNotification() {
	app.notifyUpdateAvailable(core.NextPatch(core.AppVersion))
}

// installsAutomatically is Install automatically where it can work: only the installed copy
// updates itself.
func (app *App) installsAutomatically() bool {
	return app.snapshotSettings().InstallUpdates && updater.WhichCopy(app.self) == updater.Installed
}

func (app *App) autoCheckUpdate() {
	cur := app.snapshotSettings()
	if !core.IsDue(cur.UpdateEvery, cur.LastUpdateCheck, time.Now()) {
		return
	}
	go func() {
		rel, err := app.fetchRelease(context.Background())
		app.loop.Invoke(func() {
			s := app.snapshotSettings()
			s.LastUpdateCheck = time.Now()
			if err == nil {
				s.AvailableVersion = rel.Version
				app.mu.Lock()
				app.lastRelease = rel
				app.mu.Unlock()
			}
			app.persistSettings(s)
			app.pushUpdateBusy()
			if err != nil {
				return
			}
			if core.IsNewer(rel.Version, core.AppVersion) {
				if app.installsAutomatically() {
					app.install(rel, false)
				} else if app.firstTold(rel.Version) {
					app.askToUpdate(rel, true)
				}
			}
			app.refreshTray()
		})
	}()
}

// firstTold is whether nothing told about this version yet, and remembers that something now does.
func (app *App) firstTold(version string) bool {
	s := app.snapshotSettings()
	if s.NotifiedVersion == version {
		return false
	}
	s.NotifiedVersion = version
	app.persistSettings(s)
	return true
}

func (app *App) notifyUpdateAvailable(version string) {
	if app.snapshotSettings().HideIcon {
		app.askToUpdate(app.knownRelease(version), true)
		return
	}
	app.tray.Balloon(
		app.trVars("available", v1("version", version)),
		app.trVars("click_to_update", v1("version", core.AppVersion)),
	)
	// It checks again, so it never installs a version that is no longer the newest.
	app.balloonClick = app.manualCheckUpdate
}

func (app *App) onBalloonClick() {
	if app.balloonClick != nil {
		app.balloonClick()
	}
}

// updateBusy is while an update is checked for, installs or waits to restart, when Check for
// updates has nothing to do.
func (app *App) updateBusy() bool {
	app.mu.Lock()
	defer app.mu.Unlock()
	return app.checking || app.installing || app.restartPending
}

// updateFound is the newer version last found, or "".
func (app *App) updateFound() string {
	if v := app.snapshotSettings().AvailableVersion; v != "" && core.IsNewer(v, core.AppVersion) {
		return v
	}
	return ""
}

func (app *App) pushUpdateBusy() {
	if win := app.settingsWin; win != nil {
		win.Send(map[string]any{"type": "updateBusy", "busy": app.updateBusy(), "available": app.updateFound()})
	}
}

// manualCheckUpdate asks before it installs, even with Install automatically on, since the question is
// where what's new shows.
func (app *App) manualCheckUpdate() {
	app.mu.Lock()
	if app.checking {
		app.mu.Unlock()
		return
	}
	app.checking = true
	app.mu.Unlock()
	app.pushUpdateBusy()

	go func() {
		rel, err := app.fetchRelease(context.Background())
		app.loop.Invoke(func() {
			app.mu.Lock()
			app.checking = false
			app.mu.Unlock()

			s := app.snapshotSettings()
			s.LastUpdateCheck = time.Now()
			if err == nil {
				s.AvailableVersion = rel.Version
				app.mu.Lock()
				app.lastRelease = rel
				app.mu.Unlock()
			}
			app.persistSettings(s)
			app.pushUpdateBusy()
			app.refreshTray()

			if err != nil {
				app.loop.Alert(app.tr("check_failed"), app.tr("check_connection"))
				return
			}
			if !core.IsNewer(rel.Version, core.AppVersion) {
				app.loop.Alert(app.tr("up_to_date"), app.trVars("newest", v1("version", core.AppVersion)))
				return
			}
			app.askToUpdate(rel, false)
		})
	}()
}

// knownRelease is the release last found, when it is this version: after a restart WeeJ
// remembers the version but not the rest.
func (app *App) knownRelease(version string) updater.Release {
	app.mu.Lock()
	rel := app.lastRelease
	app.mu.Unlock()
	if rel.Version != version {
		rel = updater.Release{Version: version}
	}
	return rel
}

// askToUpdate asks in a window of its own, above what's new in each version since this one, as
// iTerm2 does before it updates. Without WebView2 it asks in a plain dialog, with no notes. quiet is for
// a question nobody asked for.
func (app *App) askToUpdate(rel updater.Release, quiet bool) {
	err := app.openAskWindow(func() map[string]any {
		return map[string]any{"ask": map[string]any{"version": rel.Version, "installed": core.AppVersion, "notes": app.notesTo(rel)}}
	}, app.startUpdateNow, quiet)
	if err != nil {
		choice := app.loop.Ask(
			app.trVars("available", v1("version", rel.Version)),
			app.trVars("update_question", v1("version", core.AppVersion)),
			[]string{app.tr("update_now"), app.tr("later")},
		)
		if choice == 0 {
			app.startUpdateNow()
		}
	}
}

// notesTo is what's new in each version since this one, up to rel.
func (app *App) notesTo(rel updater.Release) []core.ReleaseNote {
	return core.ReleaseNotes(rel.Notes, core.AppVersion, rel.Version, app.currentLanguage())
}

// openAskWindow opens the update screen in place of the one already open. content is what it says, in
// the language of the moment, and onUpdate its Update Now.
func (app *App) openAskWindow(content func() map[string]any, onUpdate func(), quiet bool) error {
	if app.askWin != nil {
		app.askWin.Close()
	}
	var win *web.Window
	win, err := web.Open(app.loop.Invoke, "update", web.Options{
		Title: core.AppName, Width: updateWidth, Height: 200, Quiet: quiet,
		OnClose: func() {
			if app.askWin == win {
				app.askWin = nil
			}
		},
	}, func(data []byte) { app.onAskMessage(win, content, onUpdate, data) })
	if err != nil {
		app.log("Could not open the update screen: " + err.Error())
		return err
	}
	app.askWin, app.askContent = win, content
	return nil
}

func (app *App) onAskMessage(win *web.Window, content func() map[string]any, onUpdate func(), data []byte) {
	var msg struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		return
	}
	switch msg.Type {
	case "ready":
		payload := app.baseInitFields()
		payload["icon"] = appIconDataURL(112)
		maps.Copy(payload, content())
		win.Send(payload)
	case "update":
		win.Close()
		if onUpdate != nil {
			onUpdate()
		}
	case "later":
		win.Close()
	}
}

func (app *App) startUpdateNow() {
	switch updater.WhichCopy(app.self) {
	case updater.Other:
		choice := app.loop.Ask(app.tr("update_failed"), app.tr("installed_only"), []string{app.tr("download"), app.tr("cancel")})
		if choice == 0 {
			app.openUpdatePageURL()
		}
	default:
		app.install(app.knownRelease(app.snapshotSettings().AvailableVersion), true)
	}
}

func (app *App) openUpdatePageURL() {
	v := app.snapshotSettings().AvailableVersion
	if v == "" {
		return
	}
	openURL(updater.PageURL(v))
}

// install puts the update in place and restarts WeeJ into it. With a window it shows how far it
// got and asks what to do if it fails; without one, as Install automatically runs it, a failure
// only notifies, which leaves the update a click away.
func (app *App) install(rel updater.Release, withWindow bool) {
	app.mu.Lock()
	if app.installing {
		app.mu.Unlock()
		return
	}
	pending := app.restartPending
	if !pending {
		app.installing = true
		app.installStep, app.lastRelease = updater.Downloading, rel
	}
	app.mu.Unlock()
	if pending {
		if withWindow {
			app.restartIntoUpdate()
		}
		return
	}
	app.pushUpdateBusy()

	if withWindow {
		app.openUpdateWindow()
		app.pushUpdateProgress()
	}

	go func() {
		ctx := context.Background()
		var err error
		// After a restart WeeJ remembers the version it found but not its checksum.
		if rel.SHA256 == "" {
			var fetched updater.Release
			if fetched, err = app.fetchRelease(ctx); err == nil {
				rel = fetched
			}
		}
		if err == nil {
			err = updater.Install(ctx, app.updateSite(), rel, app.self, func(step updater.Step) {
				app.loop.Invoke(func() {
					app.mu.Lock()
					app.installStep, app.lastRelease = step, rel
					app.mu.Unlock()
					app.pushUpdateProgress()
				})
			})
		}
		app.loop.Invoke(func() { app.installDone(rel.Version, err, withWindow) })
	}()
}

func (app *App) installDone(version string, err error, withWindow bool) {
	app.mu.Lock()
	app.installing = false
	app.mu.Unlock()
	app.pushUpdateBusy()

	if err != nil {
		app.log("Could not install the update: " + err.Error())
		if !withWindow {
			if app.firstTold(version) {
				app.notifyUpdateAvailable(version)
			}
			app.refreshTray()
			return
		}
		app.closeUpdateWindow()
		choice := app.loop.Ask(app.tr("update_failed"), translateUpdaterError(app, err), []string{app.tr("download"), app.tr("cancel")})
		if choice == 0 {
			app.openUpdatePageURL()
		}
		return
	}

	s := app.snapshotSettings()
	s.UpdatedTo, s.UpdatedFrom = version, core.AppVersion
	app.persistSettings(s)
	// An update nobody asked for doesn't close a window someone is using.
	if !withWindow && app.settingsWin != nil {
		app.mu.Lock()
		app.restartPending = true
		app.mu.Unlock()
		app.pushUpdateBusy()
		app.refreshTray()
		return
	}
	app.restartIntoUpdate()
}

// restartIntoUpdate closes Settings first, so the new version reads what was just changed there.
func (app *App) restartIntoUpdate() {
	app.closeSettingsThen(func() {
		if err := updater.Reopen(app.self, app.launchArgs); err != nil {
			app.closeUpdateWindow()
			app.loop.Alert(core.AppName, app.trVars("reopen_failed", v1("error", err.Error())))
			return
		}
		app.quitNow()
	})
}

func translateUpdaterError(app *App, err error) string {
	if uerr, ok := err.(*updater.Error); ok {
		return app.tr(uerr.Key)
	}
	return app.tr("download_failed")
}

// updateWidth is the update screen's, in DIP, asking or installing, so it stays put between the two.
const updateWidth = 480

func (app *App) openUpdateWindow() {
	win, err := web.Open(app.loop.Invoke, "update", web.Options{
		Title: core.AppName, Width: updateWidth, Height: 160, NoClose: true,
		OnClose: func() {
			app.mu.Lock()
			app.updateWin = nil
			app.mu.Unlock()
		},
	}, app.onUpdateMessage)
	if err != nil {
		app.log("Could not open the update window: " + err.Error())
		return
	}
	app.mu.Lock()
	app.updateWin = win
	app.mu.Unlock()
}

func (app *App) closeUpdateWindow() {
	if win := app.updateWin; win != nil {
		win.Close()
	}
}

// pushUpdateProgress shows how far the update being installed got.
func (app *App) pushUpdateProgress() {
	win := app.updateWin
	if win == nil {
		return
	}
	app.mu.Lock()
	rel, step := app.lastRelease, app.installStep
	app.mu.Unlock()
	win.Send(map[string]any{
		"type":    "update",
		"heading": app.trVars("updating_to", v1("version", rel.Version)),
		"status":  app.updateStepText(step, rel.Version),
		"notes":   app.notesTo(rel),
		"done":    step == updater.Done,
	})
}

func (app *App) onUpdateMessage(data []byte) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return
	}
	if probe.Type == "ready" {
		if win := app.updateWin; win != nil {
			payload := app.baseInitFields()
			payload["icon"] = appIconDataURL(112)
			win.Send(payload)
		}
	}
}
