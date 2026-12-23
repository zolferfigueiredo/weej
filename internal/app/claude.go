//go:build windows

package app

import (
	"golang.org/x/sys/windows"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/platform/audio"
	"github.com/zolferfigueiredo/weej/internal/platform/claude"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

// pressClaude does a Claude action in the window in front. Allow first looks for a main suggested
// button to click, since the app's own ones, such as Commit changes, take no key.
func (app *App) pressClaude(action core.ButtonAction, keys core.Shortcut) {
	exe, _ := audio.ForegroundApp()
	if action != core.ActionClaudeAllow || !claude.IsClaude(exe) {
		winui.SendShortcut(keys.Mods, keys.VK)
		return
	}
	// The search takes a moment, so a second press during it would answer whatever comes next.
	if !app.claudeBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer app.claudeBusy.Store(false)
		front := windows.GetForegroundWindow()
		if claude.ClickMain(front) {
			app.log("Allow clicked Claude's main suggested button.")
			return
		}
		if windows.GetForegroundWindow() == front {
			winui.SendShortcut(keys.Mods, keys.VK)
		}
	}()
}
