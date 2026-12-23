//go:build windows

package claude

import (
	"image/color"
	"testing"
)

func gray(v uint8) color.RGBA { return color.RGBA{R: v, G: v, B: v, A: 255} }

func TestMainButtonIsTheFilledOne(t *testing.T) {
	light, dark := gray(0xff), color.RGBA{R: 0x26, G: 0x26, B: 0x24, A: 255}
	main := paint{fill: gray(0x19), around: light}
	plain := paint{fill: gray(0xf2), around: light}
	mainDark := paint{fill: gray(0xf5), around: dark}
	plainDark := paint{fill: color.RGBA{R: 0x46, G: 0x46, B: 0x45, A: 255}, around: dark}
	for _, c := range []struct {
		name    string
		buttons []paint
		want    int
	}{
		{"first, light", []paint{main, plain, plain}, 0},
		{"first, dark", []paint{mainDark, plainDark}, 0},
		{"not first", []paint{plain, main}, 1},
		{"alone", []paint{main}, 0},
		{"only plain ones, light", []paint{plain, plain}, -1},
		{"only plain ones, dark", []paint{plainDark}, -1},
		{"two filled ones", []paint{main, main}, -1},
		{"none", nil, -1},
	} {
		if got := mainButton(c.buttons); got != c.want {
			t.Errorf("%s: button %d, want %d", c.name, got, c.want)
		}
	}
}

func TestSuggestionsLabelInEveryLanguageOfClaude(t *testing.T) {
	for _, name := range []string{"Suggested next actions", "Próximas ações sugeridas", "次のアクションの候補"} {
		if !isSuggestions(name) {
			t.Errorf("%q is the suggestions' label", name)
		}
	}
	for _, name := range []string{"", "Permission request", "Suggested"} {
		if isSuggestions(name) {
			t.Errorf("%q is not the suggestions' label", name)
		}
	}
}

func TestIsClaude(t *testing.T) {
	for exe, want := range map[string]bool{"claude.exe": true, "Claude.exe": true, "chrome.exe": false, "": false} {
		if got := IsClaude(exe); got != want {
			t.Errorf("IsClaude(%q) = %v, want %v", exe, got, want)
		}
	}
}

func TestCardWithoutKeys(t *testing.T) {
	deny, once, always := button{name: "Deny"}, button{name: "Allow once"}, button{name: "Always allow"}
	denyKey, onceKey := button{name: "Deny", keys: "Escape"}, button{name: "Allow once", keys: "Control+Enter"}
	other := button{name: "Search", keys: "Control+k"}
	for _, c := range []struct {
		name    string
		buttons []button
		want    card
	}{
		{"folder, Always allow is the main one", []button{other, deny, once, always}, card{deny: 1, allow: 2, always: 3}},
		{"Allow once is the main one", []button{deny, always, once, other}, card{deny: 0, allow: 2, always: 1}},
		{"no Always allow", []button{deny, once}, card{deny: 0, allow: 1, always: -1}},
		{"German", []button{{name: "Ablehnen"}, {name: "Einmal erlauben"}, {name: "Immer erlauben"}}, card{deny: 0, allow: 1, always: 2}},
		{"one that takes keys", []button{denyKey, onceKey}, noCard},
		{"one kept for the mouse: only Deny has a key", []button{denyKey, once}, noCard},
		{"one with keys, then one without", []button{denyKey, onceKey, deny, once}, card{deny: 2, allow: 3, always: -1}},
		{"one without keys, then one with", []button{deny, once, denyKey, always, onceKey}, card{deny: 0, allow: 1, always: -1}},
		{"two without keys", []button{deny, once, deny, once}, noCard},
		{"no Deny", []button{once}, noCard},
		{"no Allow once", []button{deny, always}, noCard},
		{"none", nil, noCard},
	} {
		if got := cardWithoutKeys(c.buttons); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
