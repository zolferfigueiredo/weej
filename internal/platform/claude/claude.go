//go:build windows

// Package claude clicks the main button among the next steps the Claude app suggests, such as
// Commit changes. The app gives those buttons no key, so it is found through UI Automation.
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
