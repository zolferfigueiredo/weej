//go:build windows

package app

import (
	"testing"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

func TestClaudeKeysFollowTheKeyboard(t *testing.T) {
	type layout struct {
		typing map[uint16]uint16
		at     map[uint16]uint16
	}
	us := layout{
		typing: map[uint16]uint16{';': 0xBA, '[': 0xDB, ']': 0xDD},
		at:     map[uint16]uint16{winui.ScanLeftOfOne: 0xC0, winui.ScanRightOfL: 0xBA},
	}
	// Brackets take Alt Gr and a semicolon takes Shift.
	italian := layout{at: map[uint16]uint16{winui.ScanLeftOfOne: 0xDC, winui.ScanRightOfL: 0xC0}}
	const ctrl, ctrlShift = core.ModControl, core.ModControl | core.ModShift
	for _, c := range []struct {
		name   string
		layout layout
		action core.ButtonAction
		mods   uint16
		vk     uint16
	}{
		{"US", us, core.ActionClaudeTerminal, ctrl, 0xC0},
		{"US", us, core.ActionClaudeSideChat, ctrl, 0xBA},
		{"US", us, core.ActionClaudePrevious, ctrlShift, 0xDB},
		{"US", us, core.ActionClaudeNext, ctrlShift, 0xDD},
		{"US", us, core.ActionClaudeNew, ctrl, 'N'},
		{"Italian", italian, core.ActionClaudeTerminal, ctrl, 0xDC},
		{"Italian", italian, core.ActionClaudeSideChat, ctrl, 0xC0},
		{"Italian", italian, core.ActionClaudePrevious, ctrlShift, 0x09},
		{"Italian", italian, core.ActionClaudeNext, ctrl, 0x09},
		{"unknown", layout{}, core.ActionClaudeTerminal, ctrl, 0xC0},
	} {
		keys, _ := c.action.ClaudeKeys()
		got := claudeKeysHere(c.action, keys,
			func(char uint16) uint16 { return c.layout.typing[char] },
			func(scan uint16) uint16 { return c.layout.at[scan] })
		if got.Mods != c.mods || got.VK != c.vk {
			t.Errorf("%s, %s: %d+%#x, want %d+%#x", c.name, c.action, got.Mods, got.VK, c.mods, c.vk)
		}
	}
}
