//go:build windows

package app

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/draw"
	"github.com/zolferfigueiredo/weej/internal/platform/sys"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
	"github.com/zolferfigueiredo/weej/internal/updater"
)

func (app *App) setupTray(l *winui.Loop) {
	app.tray = l.NewTray(func() { app.openSettings("") }, app.showTrayMenu, app.onBalloonClick)
	app.hud = l.NewHUD(app.dropFaces)
	app.shades = l.NewShades(app.hud)
	l.OnDisplayChange(app.placeShades)
	l.OnThemeChange(func() {
		app.refreshTray()
		app.applyThemeToWebWindows()
	})
	app.refreshTray()
}

func (app *App) showTrayMenu() {
	items := app.buildMenu()
	app.loop.PopupMenu(items, !sys.TaskbarLight())
}

func (app *App) refreshTray() {
	app.loop.Invoke(app.refreshTrayNow)
}

func (app *App) refreshTrayNow() {
	if app.tray == nil {
		return
	}
	s := app.snapshotSettings()
	var names []string
	for _, d := range s.Devices {
		if r := app.runnerFor(d.ID); r != nil {
			if connected, _, _ := r.status(); connected {
				names = append(names, d.Name+" · "+app.displayProfileName(d.ActiveProfile(), d.Active))
			}
		}
	}

	app.tray.SetIcon(draw.AppIcon(app.tray.IconSize()))

	tip := "WeeJ: " + app.tr("status.disconnected")
	if len(names) > 0 {
		tip = "WeeJ: " + strings.Join(names, ", ")
	}
	app.tray.SetTooltip(tip)

	if s.HideIcon {
		app.tray.Hide()
		return
	}
	app.tray.Show()
	if !s.TrayTipShown {
		app.tray.Balloon(app.tr("tray_tip_title"), app.tr("tray_tip"))
		app.balloonClick = nil
		next := app.snapshotSettings()
		next.TrayTipShown = true
		app.persistSettings(next)
	}
}

// buildMenu opens with Settings, then has a section per board that is on: its name and status,
// and its profiles.
func (app *App) buildMenu() []winui.MenuItem {
	s := app.snapshotSettings()
	labels := app.shortcutLabels(s)
	label := func(sc *core.Shortcut) string {
		if sc == nil {
			return ""
		}
		data, err := json.Marshal(sc)
		if err != nil {
			return ""
		}
		return labels[string(data)]
	}

	items := []winui.MenuItem{
		{Text: app.tr("settings"), OnClick: func() { app.openSettings("") }},
		{Separator: true},
	}
	if !slices.ContainsFunc(s.Devices, func(d core.Device) bool { return d.Enabled }) {
		none := "boards.none"
		if len(s.Devices) > 0 {
			none = "boards.none_connected"
		}
		items = append(items, winui.MenuItem{Text: app.tr(none), Disabled: true}, winui.MenuItem{Separator: true})
	}
	for _, d := range s.Devices {
		if !d.Enabled {
			continue
		}
		id := d.ID
		connected, busy, port := false, false, ""
		if r := app.runnerFor(id); r != nil {
			connected, busy, port = r.status()
		}
		items = append(items, winui.MenuItem{
			Text:     app.trVars("tray.board", map[string]string{"name": core.Clipped(d.Name, 30), "status": app.statusLine(connected, busy, port)}),
			Disabled: true,
		})
		if s.ShowProfiles {
			for i, p := range d.Profiles {
				i := i
				items = append(items, winui.MenuItem{
					Text:     core.Clipped(app.displayProfileName(p, i), 30),
					Checked:  i == d.Active,
					Shortcut: label(p.Shortcut),
					OnClick:  func() { app.setProfiles([]core.HotkeyTarget{{Device: id, Profile: i}}) },
				})
			}
		}
		items = append(items, winui.MenuItem{Separator: true})
	}

	items = append(items, winui.MenuItem{
		Text: app.tr("login"), Checked: sys.LoginEnabled(app.self), Disabled: !sys.IsInstalledCopy(app.self),
		OnClick: app.toggleLogin,
	})

	items = append(items, winui.MenuItem{Separator: true})
	items = append(items, winui.MenuItem{Text: app.tr("about"), OnClick: func() { app.openSettings("about") }})

	items = append(items, winui.MenuItem{Separator: true})
	items = append(items, app.updateMenuItem(s))
	items = append(items, winui.MenuItem{Text: app.tr("auto"), Children: app.autoUpdateMenuItems(s)})

	items = append(items, winui.MenuItem{Separator: true})
	items = append(items, winui.MenuItem{Text: app.tr("quit"), OnClick: app.quit})

	return items
}

func (app *App) displayProfileName(p core.DeviceProfile, i int) string {
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}
	return app.trVars("profile_n", v1("n", strconv.Itoa(i+1)))
}

// statusLine is a board's status in the tray.
func (app *App) statusLine(connected, busy bool, port string) string {
	switch {
	case connected:
		return app.trVars("connected", v1("port", port))
	case busy:
		return app.trVars("port_busy", v1("port", port))
	}
	return app.tr("status.disconnected")
}

func (app *App) toggleLogin() { app.setLogin(!sys.LoginEnabled(app.self)) }

// setLogin turns Launch at startup on or off at once, from the tray or Settings, and shows Settings
// what it now is. Only the installed copy can, since the Run entry names its exe.
func (app *App) setLogin(on bool) {
	if sys.IsInstalledCopy(app.self) {
		if err := sys.SetLogin(on, app.self, nil); err != nil {
			app.log("Could not change Launch at startup: " + err.Error())
		}
	}
	if win := app.settingsWin; win != nil {
		win.Send(map[string]any{"type": "login", "on": sys.LoginEnabled(app.self)})
	}
}

func (app *App) updateMenuItem(s core.Settings) winui.MenuItem {
	app.mu.Lock()
	checking, installing, step, pending := app.checking, app.installing, app.installStep, app.restartPending
	app.mu.Unlock()

	if checking {
		return winui.MenuItem{Text: app.tr("check"), Disabled: true}
	}
	if installing || pending {
		return winui.MenuItem{Text: app.updateStepText(step, s.AvailableVersion), Disabled: true}
	}
	if v := app.updateFound(); v != "" {
		text := app.tr("update_available") + " " + app.trVars("install_now", v1("version", v))
		return winui.MenuItem{Text: text, Bold: true, OnClick: app.startUpdateNow}
	}
	return winui.MenuItem{Text: app.tr("check"), OnClick: func() { app.manualCheckUpdate() }}
}

func (app *App) updateStepText(step updater.Step, availableVersion string) string {
	switch step {
	case updater.Checking:
		return app.tr("checking_download")
	case updater.Installing:
		return app.tr("installing")
	case updater.Done:
		return app.trVars("installed", v1("version", availableVersion))
	default:
		return app.trVars("downloading", v1("version", availableVersion))
	}
}

// updateChoice is how often to check for updates, which the tray and General offer.
type updateChoice struct {
	key     string
	seconds int
}

func updateChoices(s core.Settings) []updateChoice {
	choices := []updateChoice{{"hourly", 3600}, {"daily", 86400}, {"weekly", 604800}, {"never", 0}}
	if !s.OffersHourly(core.AppVersion) {
		return choices[1:]
	}
	return choices
}

func (app *App) autoUpdateMenuItems(s core.Settings) []winui.MenuItem {
	choices := updateChoices(s)
	items := make([]winui.MenuItem, 0, len(choices))
	for _, o := range choices {
		seconds := o.seconds
		items = append(items, winui.MenuItem{
			Text: app.tr(o.key), Checked: s.UpdateEvery == seconds,
			OnClick: func() {
				cur := app.snapshotSettings()
				cur.PickUpdateEvery(seconds)
				app.persistSettings(cur)
				if win := app.settingsWin; win != nil {
					win.Send(map[string]any{"type": "updateEvery", "updateEvery": seconds})
				}
			},
		})
	}
	return items
}

func (app *App) quit() { app.closeSettingsThen(app.quitNow) }

func (app *App) quitNow() {
	app.shutdown()
	app.loop.Quit(0)
}
