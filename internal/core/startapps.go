package core

import (
	"cmp"
	"encoding/xml"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// StartApp is one entry of the Start menu's list of apps, as Windows has it. Target is the file or
// address its shortcut opens, with Args; a Store app has the folder it is installed in, Package,
// instead.
type StartApp struct {
	ID, Name, Target, Args, Package string
}

// AppEntry is an app Settings can pick by name. Open is what a button opens it by. Exe is the file
// name its volume and its windows go by, "" when that can't be told, and Path where that exe is.
type AppEntry struct {
	ID, Name, Open, Path, Exe string
}

// startAppPrefix opens an entry of the Start menu's list by its ID, as the Start menu does.
const startAppPrefix = `shell:AppsFolder\`

// IsStartTarget tells what an entry of the Start menu opens by from the path of an exe.
func IsStartTarget(target string) bool {
	return strings.HasPrefix(target, startAppPrefix) || strings.Contains(target, "://")
}

// AppEntries is the Start menu's apps by name, without its links, documents and uninstallers. path
// finds the exe of one whose shortcut doesn't name it: a Store app's or a game's.
func AppEntries(apps []StartApp, path func(StartApp) string) []AppEntry {
	var out []AppEntry
	// sharers is the entries of each exe, as places in out, and args whether each has arguments.
	sharers, args := map[string][]int{}, map[int]bool{}
	for _, a := range apps {
		if a.Name == "" || !a.isApp() {
			continue
		}
		e := AppEntry{ID: a.ID, Name: a.Name, Open: startAppPrefix + a.ID}
		if strings.Contains(a.Target, "://") {
			e.Open = a.Target
		}
		switch exe := squirrelExe(a); {
		case exe != "":
			e.Exe = exe
		case strings.HasSuffix(ExeName(a.Target), ".exe"):
			e.Path = a.Target
		case path != nil:
			e.Path = path(a)
		}
		if e.Path != "" {
			e.Exe = ExeName(e.Path)
		}
		if e.Exe != "" {
			sharers[e.Exe] = append(sharers[e.Exe], len(out))
			args[len(out)] = a.Args != "" && e.Path != ""
		}
		out = append(out, e)
	}
	for exe, places := range sharers {
		owner := -1
		if len(places) == 1 {
			if !args[places[0]] || !hostExes[exe] {
				owner = places[0]
			}
		} else {
			for _, i := range places {
				if !args[i] && (owner < 0 || len(out[i].Name) < len(out[owner].Name)) {
					owner = i
				}
			}
		}
		for _, i := range places {
			if i != owner {
				out[i].Exe, out[i].Path = "", ""
			}
		}
	}
	slices.SortStableFunc(out, func(a, b AppEntry) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

// hostExes run other programs, so a shortcut that hands one something isn't an app of its own.
var hostExes = map[string]bool{
	"cmd.exe": true, "conhost.exe": true, "control.exe": true, "explorer.exe": true, "java.exe": true,
	"javaw.exe": true, "mmc.exe": true, "powershell.exe": true, "pwsh.exe": true, "py.exe": true,
	"python.exe": true, "pythonw.exe": true, "rundll32.exe": true, "wscript.exe": true, "wsl.exe": true,
	"wslg.exe": true,
}

var uninstaller = regexp.MustCompile(`(?i)^(unins|uninst|msiexec\.exe$)`)

func (a StartApp) isApp() bool {
	target := strings.ToLower(a.Target)
	if scheme, _, ok := strings.Cut(target, "://"); ok {
		return scheme != "http" && scheme != "https"
	}
	exe := ExeName(target)
	if uninstaller.MatchString(exe) || strings.HasPrefix(strings.ToLower(a.Name), "uninstall") {
		return false
	}
	if target == "" || strings.HasPrefix(target, "::{") {
		return true
	}
	dot := strings.LastIndex(exe, ".")
	return dot >= 0 && slices.Contains([]string{".exe", ".msc", ".bat", ".cmd", ".com", ".appref-ms"}, exe[dot:])
}

// squirrelExe is the exe an updater starts, for apps such as Discord whose shortcut starts
// Update.exe --processStart Discord.exe.
func squirrelExe(a StartApp) string {
	if ExeName(a.Target) != "update.exe" {
		return ""
	}
	fields := strings.Fields(a.Args)
	if i := slices.Index(fields, "--processStart"); i >= 0 && i+1 < len(fields) {
		return ExeName(strings.Trim(fields[i+1], `"`))
	}
	return ""
}

// ManifestExe is the exe a Store app's AppxManifest.xml names for the app with that ID, under the
// package's folder.
func ManifestExe(manifest []byte, id string) string {
	var m struct {
		Applications []struct {
			ID         string `xml:"Id,attr"`
			Executable string `xml:"Executable,attr"`
		} `xml:"Applications>Application"`
	}
	if err := xml.Unmarshal(manifest, &m); err != nil {
		return ""
	}
	for _, a := range m.Applications {
		if a.ID == id {
			return strings.ReplaceAll(a.Executable, "/", `\`)
		}
	}
	return ""
}

// SteamGameID is the number of the game a Steam shortcut starts.
func SteamGameID(target string) (string, bool) {
	id, ok := strings.CutPrefix(strings.ToLower(target), "steam://rungameid/")
	if !ok || id == "" || strings.Trim(id, "0123456789") != "" {
		return "", false
	}
	return id, true
}

// SteamInstallDir is the folder under steamapps\common a game's appmanifest_<id>.acf names.
func SteamInstallDir(acf string) string {
	for _, line := range strings.Split(acf, "\n") {
		parts := strings.Split(strings.TrimSpace(line), `"`)
		if len(parts) == 5 && strings.EqualFold(parts[1], "installdir") {
			if dir := parts[3]; dir != "." && dir != ".." && !strings.ContainsAny(dir, `\/`) {
				return dir
			}
		}
	}
	return ""
}

// gameHelper matches the exes a game brings along that aren't the game.
var gameHelper = regexp.MustCompile(`(?i)crash|redist|unins|setup|install|launcher|report|helper|prereq|directx|dxweb|dotnet|easyanticheat|battleye|beservice|touchup|cleanup`)

// GameExe is which of the exes in a game's folder is the game, "" when it can't be told: the one
// there is besides its helpers, Unreal's own, or the one named as the game or by its initials.
func GameExe(name string, exes []string) string {
	var left, shipping, named []string
	for _, path := range exes {
		exe := strings.TrimSuffix(ExeName(path), ".exe")
		if gameHelper.MatchString(exe) {
			continue
		}
		left = append(left, path)
		if strings.HasSuffix(exe, "-win64-shipping") {
			shipping = append(shipping, path)
		}
		if squashed := squash(exe); squashed != "" && (squashed == squash(name) || squashed == initials(name)) {
			named = append(named, path)
		}
	}
	for _, found := range [][]string{shipping, left, named} {
		if len(found) == 1 {
			return found[0]
		}
	}
	return ""
}

func notWord(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

func squash(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), notWord), "")
}

// initials is each word's first letter, and its numbers whole: "Counter-Strike 2" is "cs2".
func initials(s string) string {
	var b strings.Builder
	for _, word := range strings.FieldsFunc(strings.ToLower(s), notWord) {
		runes := []rune(word)
		if unicode.IsDigit(runes[0]) {
			b.WriteString(word)
		} else {
			b.WriteRune(runes[0])
		}
	}
	return b.String()
}
