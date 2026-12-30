//go:build windows

// Package claude clicks the Claude app's buttons that take no key: the main one among the next
// steps it suggests, such as Commit changes, and the answers on a request to work in a folder or
// to connect. They are found through UI Automation.
package claude

import (
	"image/color"
	"math"
	"slices"
	"strings"
)

// suggestionsLabels are what the Claude app calls the group of suggested buttons, in each of its
// languages.
var suggestionsLabels = []string{
	"Suggested next actions",
	"Vorgeschlagene nächste Schritte",
	"Próximas acciones sugeridas",
	"Siguientes acciones sugeridas",
	"Prochaines actions suggérées",
	"Azioni successive suggerite",
	"Próximas ações sugeridas",
	"次のアクションの候補",
	"제안된 다음 작업",
	"सुझाई गई अगली कार्रवाइयां",
	"Saran tindakan berikutnya",
}

func isSuggestions(name string) bool { return slices.Contains(suggestionsLabels, name) }

// allowOnceLabels, alwaysLabels and denyLabels are the answers on the app's requests, in each of its languages.
var (
	allowOnceLabels = []string{
		"Allow once",
		"Einmal erlauben",
		"Permitir una vez",
		"Autoriser une fois",
		"Consenti una volta",
		"Permitir uma vez",
		"今回のみ許可",
		"한 번 허용",
		"एक बार अनुमति दें",
		"Izinkan sekali",
	}
	alwaysLabels = []string{
		"Always allow",
		"Immer erlauben",
		"Permitir siempre",
		"Toujours autoriser",
		"Consenti sempre",
		"Sempre permitir",
		"常に許可",
		"항상 허용",
		"हमेशा अनुमति दें",
		"Selalu izinkan",
	}
	denyLabels = []string{
		"Deny",
		"Ablehnen",
		"Denegar",
		"Refuser",
		"Nega",
		"Negar",
		"拒否",
		"거부",
		"अस्वीकार करें",
		"Tolak",
	}
)

func isAnswer(name string) bool {
	return slices.Contains(allowOnceLabels, name) || slices.Contains(alwaysLabels, name) || slices.Contains(denyLabels, name)
}

// button is a button's name and the keys it says it takes.
type button struct{ name, keys string }

// card is where a request's answers are among the buttons, -1 for one it lacks.
type card struct{ deny, allow, always int }

var noCard = card{-1, -1, -1}

// cardWithoutKeys finds the one request that takes no keys, noCard when none or several do. A
// request whose Deny alone takes a key is one the app keeps for the mouse on purpose.
func cardWithoutKeys(buttons []button) card {
	takesKeys := func(i int) bool { return i >= 0 && buttons[i].keys != "" }
	var found []card
	current := noCard
	finish := func() {
		c := current
		if c.deny >= 0 && c.allow >= 0 && !takesKeys(c.deny) && !takesKeys(c.allow) && !takesKeys(c.always) {
			found = append(found, c)
		}
	}
	for i, b := range buttons {
		switch {
		case slices.Contains(denyLabels, b.name):
			finish()
			current = card{deny: i, allow: -1, always: -1}
		case slices.Contains(allowOnceLabels, b.name) && current.allow < 0:
			current.allow = i
		case slices.Contains(alwaysLabels, b.name) && current.always < 0:
			current.always = i
		}
	}
	finish()
	if len(found) != 1 {
		return noCard
	}
	return found[0]
}

func IsClaude(exe string) bool { return strings.EqualFold(exe, "claude.exe") }

// paint is a button's own colour and the one it sits on.
type paint struct{ fill, around color.RGBA }

// mainButton is the one button that stands out from what it sits on, -1 when none or several do.
// UI Automation doesn't say which is the main one, and the first may be a plain Archive.
func mainButton(buttons []paint) int {
	found := -1
	for i, b := range buttons {
		if contrast(b.fill, b.around) < 3 {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = i
	}
	return found
}

// contrast is WCAG's ratio, 1 for equal colours to 21 for black on white.
func contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(c color.RGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}
