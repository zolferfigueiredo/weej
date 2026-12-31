package core

import (
	"reflect"
	"strings"
	"testing"
)

func testTr(key string, _ map[string]string) string { return key }

func TestProfileFileRoundTrip(t *testing.T) {
	d := NewDevice("d1", "Desk", DeviceDIY, 2, 0, 1, "Default")
	p := d.NewProfile("Games")
	p.Jobs[0] = []Job{{Kind: JobMaster}}
	p.Jobs[1] = []Job{{Kind: JobApp, Exe: "discord.exe"}}
	p.Buttons = ButtonMap{2: {ActionPlayPause}}
	p.Shortcut = &Shortcut{VK: 0x70, Mods: 2, Key: "F1"}
	data, err := EncodeProfileFile(d, p)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), `"platform": "windows"`) {
		t.Errorf("export = %s, want it to say it was made on Windows", data)
	}

	got, skipped, dropped, ok := DecodeProfileFile(data, d, testTr)
	if skipped != nil || dropped != nil {
		t.Errorf("skipped %v and dropped %v from WeeJ's own file", skipped, dropped)
	}
	if !ok || got.Name != "Games" || got.Shortcut != nil || !reflect.DeepEqual(got.Jobs, p.Jobs) || !reflect.DeepEqual(got.Buttons, p.Buttons) {
		t.Fatalf("same board = %+v, want the profile back without its shortcut", got)
	}

	// Another type keys its buttons its own way, so they stay behind; jobs go by control.
	smc := NewDevice("d2", "SMC", DeviceSMC, 0, 0, 0, "Default")
	got, _, _, ok = DecodeProfileFile(data, smc, testTr)
	if !ok || len(got.Jobs) != len(smc.Controls) || got.Jobs[0][0].Kind != JobMaster || !reflect.DeepEqual(got.Buttons, DefaultMixerButtons()) {
		t.Errorf("an SMC-Mixer = %+v", got)
	}

	if _, _, _, ok := DecodeProfileFile([]byte("slider_mapping:\n  0: master\n"), d, testTr); ok {
		t.Error("a deej config read as a WeeJ profile")
	}
}

// TheeJ's export: its apps and keys are a Mac's, and its own jobs go under "theej".
const macProfileFile = `{
  "kind": "weej.profile", "version": 1, "type": "diy", "platform": "macos",
  "profile": {
    "name": "Mac",
    "jobs": [[{"kind": "master"}], [], []],
    "buttons": {"2": ["open:com.spotify.client", "media.next", "keys:1048576:0:a"]}
  },
  "theej": {"jobs": [[{"master": {}}, {"app": {"_0": "com.spotify.client"}}], [{"builtinKeyboard": {}}], []]}
}`

func TestProfileFileFromAMacLeavesItsAppsAndKeys(t *testing.T) {
	d := NewDevice("d1", "Desk", DeviceDIY, 2, 0, 1, "Default")
	p, skipped, dropped, ok := DecodeProfileFile([]byte(macProfileFile), d, testTr)
	if !ok || p.Name != "Mac" || !reflect.DeepEqual(p.Jobs, [][]Job{{{Kind: JobMaster}}, {}, {}}) {
		t.Fatalf("profile = %+v, want the shared jobs", p)
	}
	if !reflect.DeepEqual(p.Buttons, ButtonMap{2: {ActionNextTrack}}) {
		t.Errorf("buttons = %v, want only the media key", p.Buttons)
	}
	if !reflect.DeepEqual(skipped, []string{"com.spotify.client", "job.builtin_keyboard"}) {
		t.Errorf("skipped = %v, want the Mac's app and its own job", skipped)
	}
	if !reflect.DeepEqual(dropped, ButtonMap{2: {"open:com.spotify.client", "keys:1048576:0:a"}}) {
		t.Errorf("dropped = %v, want the app and the keys", dropped)
	}

	smc := NewDevice("d2", "SMC", DeviceSMC, 0, 0, 0, "Default")
	if _, _, dropped, _ := DecodeProfileFile([]byte(macProfileFile), smc, testTr); dropped != nil {
		t.Errorf("dropped = %v from another type, whose buttons stay behind anyway", dropped)
	}
}

func TestDeejProfileFollowsEachSlidersInput(t *testing.T) {
	d := NewDevice("d1", "Desk", DeviceDIY, 3, 0, 0, "Default")
	d.Controls[0].Input, d.Controls[1].Input, d.Controls[2].Input = 2, 0, 4
	imp := Import{Name: "deej", Columns: []int{0, 2, 7}, Jobs: [][]Job{{{Kind: JobMaster}}, {{Kind: JobMicrophone}}, {{Kind: JobSystemSounds}}}, Skipped: []string{"foo"}}
	p, skipped := DeejProfile(imp, d)
	if p.Name != "deej" || p.Jobs[1][0].Kind != JobMaster || p.Jobs[0][0].Kind != JobMicrophone || len(p.Jobs[2]) != 0 {
		t.Errorf("jobs = %+v, want slider 0 on input 0's knob and slider 2 on input 2's", p.Jobs)
	}
	if !reflect.DeepEqual(skipped, []string{"foo", "slider 7"}) {
		t.Errorf("skipped = %v", skipped)
	}

	imp = Import{Name: "deej", Columns: []int{7, 7}, Jobs: [][]Job{{}, {}}, Skipped: []string{"Foo.app", "foo.app"}}
	if _, skipped := DeejProfile(imp, d); !reflect.DeepEqual(skipped, []string{"Foo.app", "slider 7"}) {
		t.Errorf("skipped = %v, want each one once, in its first spelling", skipped)
	}
}

func TestProfileFileJobsNeverLandOnAButton(t *testing.T) {
	from := NewDevice("d1", "Desk", DeviceDIY, 2, 0, 0, "Default")
	p := from.NewProfile("Games")
	p.Jobs[1] = []Job{{Kind: JobMicrophone}}
	data, err := EncodeProfileFile(from, p)
	if err != nil {
		t.Fatal(err)
	}
	to := NewDevice("d2", "Pad", DeviceDIY, 1, 0, 1, "Default")
	got, skipped, _, ok := DecodeProfileFile(data, to, testTr)
	if !ok || len(got.Jobs[1]) != 0 {
		t.Errorf("jobs = %+v, want none on the button", got.Jobs)
	}
	if !reflect.DeepEqual(skipped, []string{"job.microphone"}) {
		t.Errorf("skipped = %v, want the microphone named", skipped)
	}
}

func TestProfileFileBringsItsBoardsSettings(t *testing.T) {
	keys := func(vk uint16) *Shortcut { return &Shortcut{VK: vk, Mods: ModControl, Key: "x"} }
	from := NewDevice("d1", "Studio", DeviceSMC, 0, 0, 0, "Default")
	from.Speed, from.FaderCurve, from.KnobCurve, from.Lights = SpeedFast, CurveLinear, CurveLinear, "clock"
	from.Next, from.Previous, from.Port = keys(1), keys(2), "Studio port"
	data, err := EncodeProfileFile(from, from.Profiles[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "Studio") {
		t.Errorf("export = %s, want neither the board's name nor its port", data)
	}
	to := NewDevice("d2", "Desk", DeviceSMC, 0, 0, 0, "Default")
	want := BoardSettings{Speed: SpeedFast, FaderCurve: CurveLinear, KnobCurve: CurveLinear, Lights: &from.Lights, NextProfile: keys(1), PreviousProfile: keys(2)}
	if got, clash := DecodeBoardSettings(data, to); clash || !reflect.DeepEqual(got, want) {
		t.Errorf("settings = %+v, clash %v", got, clash)
	}

	// A shortcut one of its profiles has leaves the board's own two, and all the rest comes.
	to.Profiles[0].Shortcut = keys(2)
	got, clash := DecodeBoardSettings(data, to)
	if !clash || got.NextProfile != nil || got.PreviousProfile != nil || got.Speed != SpeedFast {
		t.Errorf("with a shortcut in use = %+v, clash %v", got, clash)
	}
	to.Profiles[0].Shortcut = nil

	// From a Mac, all but the shortcuts, and a value this version doesn't know leaves the others.
	mac := strings.NewReplacer(`"windows"`, `"macos"`, `"fast"`, `"warp"`).Replace(string(data))
	if got, clash := DecodeBoardSettings([]byte(mac), to); clash || !reflect.DeepEqual(got, BoardSettings{FaderCurve: CurveLinear, KnobCurve: CurveLinear, Lights: &from.Lights}) {
		t.Errorf("from a Mac = %+v, clash %v", got, clash)
	}

	// Another type of board, a file from before the settings came along, and deej's have none.
	desk := NewDevice("d3", "DIY", DeviceDIY, 2, 0, 0, "Default")
	before := `{"kind": "weej.profile", "version": 1, "type": "diy", "profile": {"name": "Old", "jobs": []}}`
	for _, file := range []string{string(data), before, macProfileFile, "slider_mapping:\n  0: master\n"} {
		if got, clash := DecodeBoardSettings([]byte(file), desk); clash || got != (BoardSettings{}) {
			t.Errorf("settings = %+v from %.60s", got, file)
		}
	}
}
