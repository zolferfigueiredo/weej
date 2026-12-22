package core

import "testing"

func startEntry(entries []AppEntry, name string) (AppEntry, bool) {
	for _, e := range entries {
		if e.Name == name {
			return e, true
		}
	}
	return AppEntry{}, false
}

func TestAppEntriesLeaveOutWhatIsNoApp(t *testing.T) {
	apps := []StartApp{
		{Name: "Node.js website", ID: "https://nodejs.org/", Target: "https://nodejs.org/"},
		{Name: "7-Zip Help", ID: `{6D80}\7-Zip\7-zip.chm`, Target: `C:\Program Files\7-Zip\7-zip.chm`},
		{Name: "Documentation", ID: "a", Target: `C:\Program Files (x86)\VideoLAN\VLC\Documentation.url`},
		{Name: "Uninstall Node.js", ID: "b", Target: `C:\Windows\SysWOW64\msiexec.exe`, Args: "/x{1}"},
		{Name: "Uninstall Amp Locker", ID: "c", Target: `C:\Program Files\Amp Locker\unins000.exe`},
		{Name: "Disinstalla", ID: "d", Target: `C:\Program Files (x86)\ASIO4ALL v2\uninstall.exe`},
		{Name: "", ID: "e", Target: `C:\nameless.exe`},
		{Name: "Event Viewer", ID: "f", Target: `C:\Windows\system32\eventvwr.msc`, Args: "/s"},
		{Name: "Steam", ID: `{7C5A}\Steam\Steam.exe`, Target: `C:\Program Files (x86)\Steam\steam.exe`},
	}
	got := AppEntries(apps, nil)
	if len(got) != 2 || got[0].Name != "Event Viewer" || got[1].Name != "Steam" {
		t.Fatalf("kept %+v, want Event Viewer and Steam", got)
	}
	if got[0].Exe != "" {
		t.Errorf("Event Viewer has the exe %q, want none", got[0].Exe)
	}
	want := AppEntry{ID: `{7C5A}\Steam\Steam.exe`, Name: "Steam", Open: `shell:AppsFolder\{7C5A}\Steam\Steam.exe`,
		Path: `C:\Program Files (x86)\Steam\steam.exe`, Exe: "steam.exe"}
	if got[1] != want {
		t.Errorf("Steam = %+v, want %+v", got[1], want)
	}
}

func TestAppEntriesSortByName(t *testing.T) {
	got := AppEntries([]StartApp{
		{Name: "vlc", ID: "v", Target: `C:\vlc.exe`},
		{Name: "Brave", ID: "b", Target: `C:\brave.exe`},
		{Name: "audacity", ID: "a", Target: `C:\audacity.exe`},
	}, nil)
	if got[0].Name != "audacity" || got[1].Name != "Brave" || got[2].Name != "vlc" {
		t.Errorf("order = %+v", got)
	}
}

// A game's address opens it itself, and its program and a Store app's come from path.
func TestAppEntriesTakeProgramsFromPath(t *testing.T) {
	got := AppEntries([]StartApp{
		{Name: "Counter-Strike 2", ID: "steam://rungameid/730", Target: "steam://rungameid/730"},
		{Name: "Portal 2", ID: "steam://rungameid/620", Target: "steam://rungameid/620"},
		{Name: "Spotify", ID: "SpotifyAB.SpotifyMusic_z!Spotify", Package: `C:\Apps\Spotify`},
	}, func(a StartApp) string {
		return map[string]string{"Counter-Strike 2": `D:\cs2\CS2.exe`, "Spotify": `C:\Apps\Spotify\Spotify.exe`}[a.Name]
	})
	for _, want := range []AppEntry{
		{ID: "steam://rungameid/730", Name: "Counter-Strike 2", Open: "steam://rungameid/730", Path: `D:\cs2\CS2.exe`, Exe: "cs2.exe"},
		{ID: "steam://rungameid/620", Name: "Portal 2", Open: "steam://rungameid/620"},
		{ID: "SpotifyAB.SpotifyMusic_z!Spotify", Name: "Spotify", Open: `shell:AppsFolder\SpotifyAB.SpotifyMusic_z!Spotify`, Path: `C:\Apps\Spotify\Spotify.exe`, Exe: "spotify.exe"},
	} {
		if e, _ := startEntry(got, want.Name); e != want {
			t.Errorf("%s = %+v, want %+v", want.Name, e, want)
		}
	}
}

func TestOneAppHasASharedProgram(t *testing.T) {
	const vlc, office, wslg = `C:\VLC\vlc.exe`, `C:\Office16\ONENOTE.EXE`, `C:\Program Files\WSL\wslg.exe`
	got := AppEntries([]StartApp{
		{Name: "VLC media player skinned", ID: "1", Target: vlc, Args: "-Iskins"},
		{Name: "VLC media player", ID: "2", Target: vlc},
		{Name: "Sticky Notes (new)", ID: "3", Target: office, Args: "/memoryWindow start"},
		{Name: "OneNote", ID: "4", Target: office},
		{Name: "gedit (Ubuntu)", ID: "5", Target: wslg, Args: "-d Ubuntu gedit"},
		{Name: "Videos (Ubuntu)", ID: "6", Target: wslg, Args: "-d Ubuntu totem"},
		{Name: "Roblox Player", ID: "7", Target: `C:\Roblox\RobloxPlayerBeta.exe`},
		{Name: "Roblox", ID: "8", Target: `C:\Roblox\RobloxPlayerBeta.exe`},
		{Name: "Google Chrome", ID: "9", Target: `C:\Chrome\chrome.exe`, Args: "--source-shortcut-location=start-menu"},
		{Name: "Windows Kits", ID: "10", Target: `C:\Windows\explorer.exe`, Args: `"C:\Windows Kits\10\"`},
	}, nil)
	for name, want := range map[string]string{
		"VLC media player": "vlc.exe", "VLC media player skinned": "",
		"OneNote": "onenote.exe", "Sticky Notes (new)": "",
		"gedit (Ubuntu)": "", "Videos (Ubuntu)": "",
		"Roblox": "robloxplayerbeta.exe", "Roblox Player": "",
		// Alone on its program, arguments or not, but never on one that only runs others.
		"Google Chrome": "chrome.exe", "Windows Kits": "",
	} {
		if e, ok := startEntry(got, name); !ok || e.Exe != want {
			t.Errorf("%s has the exe %q (listed %v), want %q", name, e.Exe, ok, want)
		}
	}
}

// Discord's shortcut starts its updater, which starts Discord.
func TestAppEntriesSeeThroughAnUpdater(t *testing.T) {
	got := AppEntries([]StartApp{{Name: "Discord", ID: "com.squirrel.Discord.Discord",
		Target: `C:\Users\me\AppData\Local\Discord\Update.exe`, Args: "--processStart Discord.exe"}}, nil)
	if len(got) != 1 || got[0].Exe != "discord.exe" || got[0].Path != "" {
		t.Errorf("Discord = %+v, want discord.exe with no path", got)
	}
}

func TestIsStartTarget(t *testing.T) {
	for target, want := range map[string]bool{
		`shell:AppsFolder\Spotify!Spotify`: true,
		"steam://rungameid/730":            true,
		`C:\Program Files\VLC\vlc.exe`:     false,
		"":                                 false,
	} {
		if got := IsStartTarget(target); got != want {
			t.Errorf("IsStartTarget(%q) = %v, want %v", target, got, want)
		}
	}
}

func TestManifestExe(t *testing.T) {
	manifest := []byte(`<?xml version="1.0" encoding="utf-8"?>
<Package xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10" xmlns:uap="http://schemas.microsoft.com/appx/manifest/uap/windows10">
  <Applications>
    <Application Id="Other" Executable="other.exe" EntryPoint="x"/>
    <Application Id="App" Executable="Notepad\Notepad.exe" EntryPoint="Windows.FullTrustApplication"><uap:VisualElements/></Application>
    <Application Id="Slashed" Executable="app/ChatGPT.exe"/>
  </Applications>
</Package>`)
	for id, want := range map[string]string{"App": `Notepad\Notepad.exe`, "Slashed": `app\ChatGPT.exe`, "Gone": ""} {
		if got := ManifestExe(manifest, id); got != want {
			t.Errorf("ManifestExe(%q) = %q, want %q", id, got, want)
		}
	}
	if got := ManifestExe([]byte("not xml"), "App"); got != "" {
		t.Errorf("a broken manifest gave %q", got)
	}
}

func TestSteamGames(t *testing.T) {
	if id, ok := SteamGameID("steam://rungameid/730"); !ok || id != "730" {
		t.Errorf("SteamGameID = %q, %v", id, ok)
	}
	for _, target := range []string{"steam://open/friends", `steam://rungameid/..\x`, `C:\steam.exe`} {
		if id, ok := SteamGameID(target); ok {
			t.Errorf("SteamGameID(%q) = %q, want none", target, id)
		}
	}
	acf := "\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"installdir\"\t\t\"Counter-Strike Global Offensive\"\n}\n"
	if got := SteamInstallDir(acf); got != "Counter-Strike Global Offensive" {
		t.Errorf("SteamInstallDir = %q", got)
	}
	for _, bad := range []string{"", "\"installdir\"\t\t\"..\\\\..\\\\Windows\"", "\"installdir\"\t\t\"..\""} {
		if got := SteamInstallDir(bad); got != "" {
			t.Errorf("SteamInstallDir(%q) = %q, want none", bad, got)
		}
	}
}

func TestGameExe(t *testing.T) {
	for _, c := range []struct {
		why, name string
		exes      []string
		want      string
	}{
		{"the only one left after helpers", "Biped", []string{`D:\Biped\TheGame.exe`, `D:\Biped\UnityCrashHandler64.exe`, `D:\Biped\_Redist\vc_redist.x64.exe`}, `D:\Biped\TheGame.exe`},
		{"named by its initials", "Counter-Strike 2", []string{`D:\cs\game\bin\win64\cs2.exe`, `D:\cs\game\bin\win64\vconsole2.exe`}, `D:\cs\game\bin\win64\cs2.exe`},
		{"named as the game", "Cyberpunk 2077", []string{`D:\c\REDprelauncher.exe`, `D:\c\bin\x64\Cyberpunk2077.exe`, `D:\c\bin\x64\other.exe`}, `D:\c\bin\x64\Cyberpunk2077.exe`},
		{"the one that runs, not its starter", "Repo Game", []string{`D:\r\RepoGame.exe`, `D:\r\RepoGame\Binaries\Win64\RepoGame-Win64-Shipping.exe`}, `D:\r\RepoGame\Binaries\Win64\RepoGame-Win64-Shipping.exe`},
		{"no telling", "Some Game", []string{`D:\s\alpha.exe`, `D:\s\beta.exe`}, ""},
		{"nothing there", "Some Game", nil, ""},
	} {
		if got := GameExe(c.name, c.exes); got != c.want {
			t.Errorf("%s: GameExe(%q) = %q, want %q", c.why, c.name, got, c.want)
		}
	}
}
