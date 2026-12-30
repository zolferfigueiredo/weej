//go:build windows

package app

import (
	"golang.org/x/sys/windows"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/platform/audio"
	"github.com/zolferfigueiredo/weej/internal/platform/claude"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

// pressClaude does a Claude action in the window in front. The answers to a request first look for a
// button to click, since some of the app's own ones, such as Commit changes, take no key.
func (app *App) pressClaude(action core.ButtonAction, keys core.Shortcut) {
	exe, _ := audio.ForegroundApp()
	inClaude := claude.IsClaude(exe)
	var answer claude.Answer
	switch action {
	case core.ActionClaudeAllow:
		answer = claude.Allow
	case core.ActionClaudeAlways:
		answer = claude.Always
	case core.ActionClaudeDeny:
		answer = claude.Deny
	case core.ActionClaudeStop:
		winui.SendShortcut(keys.Mods, keys.VK)
		return
	default:
		// These keys mean something else in other apps, such as Ctrl+N, a new window.
		if inClaude {
			here := claudeKeysHere(action, keys, winui.VKTyping, winui.VKAt)
			winui.SendShortcut(here.Mods, here.VK)
		}
		return
	}
	if !inClaude {
		if action != core.ActionClaudeAlways {
			winui.SendShortcut(keys.Mods, keys.VK)
		}
		return
	}
	// The search takes a moment, so a second press during it would answer whatever comes next.
	if !app.claudeBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer app.claudeBusy.Store(false)
		front := windows.GetForegroundWindow()
		if claude.Click(front, answer) {
			app.log("Clicked Claude's button for " + string(action) + ".")
			return
		}
		if windows.GetForegroundWindow() == front {
			winui.SendShortcut(keys.Mods, keys.VK)
		}
	}()
}

// claudeKeysHere is an action's keys where this keyboard has them. The Claude app finds the terminal's
// by its place, and the others by what they type or else by their place. It doesn't look for the
// brackets where a layout has them behind Alt Gr, and there Ctrl+Tab goes through the sessions.
func claudeKeysHere(action core.ButtonAction, us core.Shortcut, typing, at func(uint16) uint16) core.Shortcut {
	keys := us
	switch action {
	case core.ActionClaudeTerminal:
		keys.VK = at(winui.ScanLeftOfOne)
	case core.ActionClaudeSideChat:
		if keys.VK = typing(';'); keys.VK == 0 {
			keys.VK = at(winui.ScanRightOfL)
		}
	case core.ActionClaudePrevious:
		if keys.VK = typing('['); keys.VK == 0 {
			return core.Shortcut{VK: 0x09, Mods: core.ModControl | core.ModShift, Key: "Tab"}
		}
	case core.ActionClaudeNext:
		if keys.VK = typing(']'); keys.VK == 0 {
			return core.Shortcut{VK: 0x09, Mods: core.ModControl, Key: "Tab"}
		}
	}
	if keys.VK == 0 {
		return us
	}
	return keys
}
