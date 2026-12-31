package core

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// profileFileKind marks a file Export wrote, so Import can tell it from a deej config.
const profileFileKind = "weej.profile"

// profileFilePlatform is the system a file was exported on; TheeJ's say "macos". A file from
// before either said so is WeeJ's.
const profileFilePlatform = "windows"

type profileFileJSON struct {
	Kind     string      `json:"kind"`
	Version  int         `json:"version"`
	Type     string      `json:"type"`
	Platform string      `json:"platform"`
	Profile  profileJSON `json:"profile"`
	// Board is spelled as TheeJ spells it too.
	Board BoardSettings `json:"board"`
}

// BoardSettings are the settings of its board a profile's file holds, in the names Settings has
// for them. The board's name, device, baud rate and calibration stay behind: they are about the
// one it was set on. What is empty isn't in the file.
type BoardSettings struct {
	Speed           Speed     `json:"speed,omitempty"`
	FaderCurve      Curve     `json:"faderCurve,omitempty"`
	KnobCurve       Curve     `json:"knobCurve,omitempty"`
	Lights          *string   `json:"lights,omitempty"`
	NextProfile     *Shortcut `json:"nextProfile,omitempty"`
	PreviousProfile *Shortcut `json:"previousProfile,omitempty"`
}

// DecodeBoardSettings are the settings for board d in a file Export wrote on a board of the same
// type. A value this version doesn't know is left out, as are shortcuts from another system. So are
// both shortcuts when one is in use on the board already, which clash says.
func DecodeBoardSettings(data []byte, d Device) (b BoardSettings, clash bool) {
	var f struct {
		Kind     string                     `json:"kind"`
		Type     string                     `json:"type"`
		Platform string                     `json:"platform"`
		Board    map[string]json.RawMessage `json:"board"`
	}
	if json.Unmarshal(data, &f) != nil || f.Kind != profileFileKind || f.Type != string(d.Type) {
		return b, false
	}
	if v, _ := take[string](f.Board, "speed"); ParseSpeed(v) == Speed(v) {
		b.Speed = Speed(v)
	}
	if v, _ := take[string](f.Board, "faderCurve"); ParseCurve(v, d.Type) == Curve(v) {
		b.FaderCurve = Curve(v)
	}
	if v, _ := take[string](f.Board, "knobCurve"); ParseCurve(v, d.Type) == Curve(v) {
		b.KnobCurve = Curve(v)
	}
	if v, ok := take[string](f.Board, "lights"); ok && d.Type == DeviceSMC {
		v = ParseLightPattern(v)
		b.Lights = &v
	}
	if f.Platform != "" && f.Platform != profileFilePlatform {
		return b, false
	}
	next, previous := d.Next, d.Previous
	if v, ok := take[Shortcut](f.Board, "nextProfile"); ok && Valid(v) {
		b.NextProfile, next = &v, &v
	}
	if v, ok := take[Shortcut](f.Board, "previousProfile"); ok && Valid(v) {
		b.PreviousProfile, previous = &v, &v
	}
	used := Clash(next, previous) || slices.ContainsFunc(d.Profiles, func(p DeviceProfile) bool {
		return Clash(next, p.Shortcut) || Clash(previous, p.Shortcut)
	})
	if clash = used && (b.NextProfile != nil || b.PreviousProfile != nil); clash {
		b.NextProfile, b.PreviousProfile = nil, nil
	}
	return b, clash
}

// EncodeProfileFile is a profile of board d as Export saves it, with the board's settings. Its shortcut stays
// behind: it belongs to the board it was set on.
func EncodeProfileFile(d Device, p DeviceProfile) ([]byte, error) {
	buttons := p.Buttons
	if buttons == nil {
		buttons = ButtonMap{}
	}
	return json.MarshalIndent(profileFileJSON{
		Kind: profileFileKind, Version: 1, Type: string(d.Type), Platform: profileFilePlatform,
		Profile: profileJSON{Name: p.Name, Jobs: normalizeJobs(p.Jobs), Buttons: buttons},
		Board: BoardSettings{
			Speed: d.Speed, FaderCurve: d.FaderCurve, KnobCurve: d.KnobCurve, Lights: &d.Lights, NextProfile: d.Next, PreviousProfile: d.Previous,
		},
	}, "", "  ")
}

// DecodeProfileFile reads a file Export wrote as a profile of board d. Jobs go by control, never
// onto a button, where they are named in skipped; the buttons only come along from a board of the
// same type, since each type keys them its own way. A file made on another system leaves out what
// only works there: the jobs TheeJ keeps under "theej" for itself, named in skipped, and the
// actions that open or close an app or press keys, which name that system's apps and keys, by
// button in dropped.
func DecodeProfileFile(data []byte, d Device, tr Translate) (p DeviceProfile, skipped []string, dropped ButtonMap, ok bool) {
	var f profileFileJSON
	if err := json.Unmarshal(data, &f); err != nil || f.Kind != profileFileKind {
		return DeviceProfile{}, nil, nil, false
	}
	sameType := f.Type == string(d.Type)
	p, onButtons := profileFor(f.Profile, d, sameType)
	for _, job := range onButtons {
		if name := job.Title(tr, nil); !slices.Contains(skipped, name) {
			skipped = append(skipped, name)
		}
	}
	if f.Platform == "" || f.Platform == profileFilePlatform {
		return p, skipped, nil, true
	}
	// Read apart from the profile: a Mac's keys don't fit a Windows shortcut, so ButtonMap drops
	// them before they could be named.
	var other struct {
		Profile struct {
			Buttons map[string][]ButtonAction `json:"buttons"`
		} `json:"profile"`
		TheeJ struct {
			Jobs [][]map[string]json.RawMessage `json:"jobs"`
		} `json:"theej"`
	}
	_ = json.Unmarshal(data, &other)
	for _, row := range other.TheeJ.Jobs {
		for _, job := range row {
			var app struct {
				ID string `json:"_0"`
			}
			name := ""
			switch {
			case job["app"] != nil && json.Unmarshal(job["app"], &app) == nil:
				name = app.ID
			case job["builtinContrast"] != nil:
				name = tr("job.builtin_contrast", nil)
			case job["builtinKeyboard"] != nil:
				name = tr("job.builtin_keyboard", nil)
			}
			if name != "" && !slices.Contains(skipped, name) {
				skipped = append(skipped, name)
			}
		}
	}
	if !sameType {
		return p, skipped, nil, true
	}
	dropped = ButtonMap{}
	for key, actions := range other.Profile.Buttons {
		id, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		for _, a := range actions {
			if a.systemBound() {
				dropped[id] = append(dropped[id], a)
			}
		}
		if kept := slices.DeleteFunc(p.Buttons[id], ButtonAction.systemBound); len(kept) > 0 {
			p.Buttons[id] = kept
		} else {
			delete(p.Buttons, id)
		}
	}
	return p, skipped, dropped, true
}

// systemBound is an action that names an app or keys the way one system does, so on another it
// would open the wrong app or press the wrong keys.
func (a ButtonAction) systemBound() bool {
	for _, prefix := range []string{openActionPrefix, closeActionPrefix, keysActionPrefix} {
		if strings.HasPrefix(string(a), prefix) {
			return true
		}
	}
	return false
}

// EncodeProfile is one profile in the shape Settings edits it.
func EncodeProfile(p DeviceProfile) ([]byte, error) {
	buttons := p.Buttons
	if buttons == nil {
		buttons = ButtonMap{}
	}
	return json.Marshal(profileJSON{Name: p.Name, Shortcut: p.Shortcut, Jobs: normalizeJobs(p.Jobs), Buttons: buttons})
}

// DecodeProfile reads one profile in the shape Settings edits it, as a profile of board d.
func DecodeProfile(data []byte, d Device) (DeviceProfile, bool) {
	var pj profileJSON
	if err := json.Unmarshal(data, &pj); err != nil {
		return DeviceProfile{}, false
	}
	p, _ := profileFor(pj, d, true)
	return p, true
}

// profileFor is pj as a profile of board d, and the jobs it had on what is a button of d.
func profileFor(pj profileJSON, d Device, buttons bool) (DeviceProfile, []Job) {
	p := d.NewProfile(pj.Name)
	var onButtons []Job
	for i := range p.Jobs {
		if i >= len(pj.Jobs) || pj.Jobs[i] == nil {
			continue
		}
		if d.Controls[i].Kind == KindButton {
			onButtons = append(onButtons, pj.Jobs[i]...)
			continue
		}
		p.Jobs[i] = pj.Jobs[i]
	}
	if buttons && pj.Buttons != nil {
		p.Buttons = pj.Buttons
	}
	return p, onButtons
}

// DeejProfile is a deej config as a profile of board d. Each slider's jobs go to the knob or
// fader on that input of a DIY board, or to the one at that place on any other; the sliders with
// no such control are added to what was skipped.
func DeejProfile(imp Import, d Device) (DeviceProfile, []string) {
	p := d.NewProfile(imp.Name)
	skipped := append([]string(nil), imp.Skipped...)
	for i, col := range imp.Columns {
		k := -1
		for c, ctl := range d.Controls {
			if ctl.Kind == KindButton {
				continue
			}
			if d.Type == DeviceDIY && ctl.Input == col || d.Type != DeviceDIY && c == col {
				k = c
				break
			}
		}
		if k < 0 {
			skipped = append(skipped, fmt.Sprintf("slider %d", col))
			continue
		}
		p.Jobs[k] = append(p.Jobs[k], imp.Jobs[i]...)
	}
	seen := map[string]bool{}
	skipped = slices.DeleteFunc(skipped, func(s string) bool {
		lower := strings.ToLower(s)
		if seen[lower] {
			return true
		}
		seen[lower] = true
		return false
	})
	return p, skipped
}
