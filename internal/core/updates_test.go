package core

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNextPatchVersion(t *testing.T) {
	cases := map[string]string{"1.7.0": "1.7.1", "0.9": "0.10", "?": "1"}
	for in, want := range cases {
		if got := NextPatch(in); got != want {
			t.Errorf("NextPatch(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		remote, local string
		want          bool
	}{
		{"0.1.3", "0.1.2", true},
		{"0.1.10", "0.1.9", true}, // numeric, not alphabetical
		{"1.0.0", "0.9.9", true},
		{"0.1.2", "0.1.2", false},
		{"0.1.1", "0.1.2", false},
		{"2.7.0-beta.2", "2.7.0-beta.1", true},
		{"2.7.0-beta.10", "2.7.0-beta.9", true},
		{"2.7.0", "2.7.0-beta.2", true}, // a release beats its betas
		{"2.7.0-beta.1", "2.7.0", false},
		{"2.7.0-beta.1", "2.6.9", true},
		{"2.6.9", "2.7.0-beta.1", false},
		{"4.0.0-beta.1", "3.1.3", true},
		{"4.0.0", "4.0.0-beta.1", true},
		{"3.1.3", "4.0.0-beta.1", false},
	}
	for _, c := range cases {
		if got := IsNewer(c.remote, c.local); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.remote, c.local, got, c.want)
		}
	}
}

func TestNewestReleaseCountsBetasButNotDrafts(t *testing.T) {
	list := `[
		{"tag_name": "v2.8.0", "draft": true},
		{"tag_name": "v2.7.0-beta.2", "draft": false, "prerelease": true},
		{"tag_name": "v2.7.0-beta.1", "draft": false, "prerelease": true},
		{"tag_name": "v2.5.2", "draft": false}
	]`
	if got, err := NewestRelease([]byte(list)); err != nil || got != "2.7.0-beta.2" {
		t.Errorf("NewestRelease() = %q, %v, want 2.7.0-beta.2", got, err)
	}
	if _, err := NewestRelease([]byte(`[]`)); err == nil {
		t.Error("want error: no releases")
	}
	if _, err := NewestRelease([]byte(`{"message": "rate limited"}`)); err == nil {
		t.Error("want error: not a list")
	}
}

func TestRestartArgsWaitOnlyForThisCopy(t *testing.T) {
	got := RestartArgs([]string{"COM6", "--wait-pid", "100", "--log", "x.log", "--wait-pid", "200"}, 300)
	want := []string{"COM6", "--log", "x.log", "--wait-pid", "300"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("RestartArgs = %q, want %q", got, want)
	}
	if got := RestartArgs(nil, 7); strings.Join(got, " ") != "--wait-pid 7" {
		t.Errorf("RestartArgs(nil) = %q, want only the wait", got)
	}
}

func TestUpdateCheckSchedule(t *testing.T) {
	now := time.Now()
	hour := time.Hour
	day := 24 * hour
	if !IsDue(int(day.Seconds()), time.Time{}, now) {
		t.Error("never checked before: should be due")
	}
	if IsDue(0, time.Time{}, now) {
		t.Error("every == 0 means never")
	}
	if IsDue(int(day.Seconds()), now.Add(-23*hour), now) {
		t.Error("23h < a day: should not be due yet")
	}
	if !IsDue(int(day.Seconds()), now.Add(-25*hour), now) {
		t.Error("25h > a day: should be due")
	}
	if IsDue(int(7*day.Seconds()), now.Add(-6*day), now) {
		t.Error("6 days < a week: should not be due yet")
	}
	if !IsDue(int(7*day.Seconds()), now.Add(-7*day), now) {
		t.Error("7 days >= a week: should be due")
	}
}

func TestReleaseTagsGiveVersions(t *testing.T) {
	if got := ReleaseVersion("v1.2.3"); got != "1.2.3" {
		t.Errorf("ReleaseVersion(v1.2.3) = %q, want 1.2.3", got)
	}
	if got := ReleaseVersion("1.2.3"); got != "1.2.3" {
		t.Errorf("ReleaseVersion(1.2.3) = %q, want 1.2.3", got)
	}
}

func TestParseFeed(t *testing.T) {
	feed, err := ParseFeed([]byte(`{"version":"1.2.3","sha256":{"WeeJ-1.2.3.exe":"abc"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if feed.Version != "1.2.3" || feed.SHA256["WeeJ-1.2.3.exe"] != "abc" {
		t.Errorf("feed = %+v", feed)
	}

	if _, err := ParseFeed([]byte(`{"sha256":{}}`)); err == nil {
		t.Error("want error: missing version")
	}
	if _, err := ParseFeed([]byte(`["not", "an", "object"]`)); err == nil {
		t.Error("want error: non-object feed")
	}
	if _, err := ParseFeed([]byte(`not json`)); err == nil {
		t.Error("want error: invalid JSON")
	}
}

func TestReleaseNotesOfTheVersionsAfterThisOne(t *testing.T) {
	feed, err := ParseFeed([]byte(`{"version": "2.9.0", "notes": [
		{"version": "2.9.0", "date": "2027-01-10", "en": ["Nine"], "fr": ["Neuf"]},
		{"version": "2.8.1", "en": ["Eight one"]},
		{"version": "2.8.0", "date": "2026-12-21", "en": ["Eight"], "fr": ["Huit"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := ReleaseNotes(feed.Notes, "2.8.0", "2.9.0", "fr")
	want := []ReleaseNote{
		{Version: "2.9.0", Date: "2027-01-10", Lines: []string{"Neuf"}},
		{Version: "2.8.1", Lines: []string{"Eight one"}}, // English when the language is missing
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReleaseNotes(fr) = %+v, want %+v", got, want)
	}
	if got := ReleaseNotes(feed.Notes, "2.8.0-beta.2", "2.8.1", "en"); len(got) != 2 || got[0].Version != "2.8.1" || got[1].Version != "2.8.0" {
		t.Errorf("ReleaseNotes(2.8.0-beta.2 up to 2.8.1) = %+v, want 2.8.1 then 2.8.0", got)
	}
	// A release from before the notes.
	old, _ := ParseFeed([]byte(`{"version": "2.9.0"}`))
	if got := ReleaseNotes(old.Notes, "2.8.0", "2.9.0", "en"); len(got) != 0 {
		t.Errorf("ReleaseNotes(no notes) = %+v, want none", got)
	}
}

func TestCheckSHA256(t *testing.T) {
	// sha256("hello") = 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
	const sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if err := CheckSHA256(strings.NewReader("hello"), sum); err != nil {
		t.Errorf("CheckSHA256() = %v, want nil", err)
	}
	if err := CheckSHA256(strings.NewReader("hello"), "0000"); err == nil {
		t.Error("want error: checksum mismatch")
	}
}

// After WeeJ has updated itself, it shows what's new since the version it was.
func TestUpdateNotes(t *testing.T) {
	var notes []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(`[
		{"version":"2.7.0","en":["seven"]},
		{"version":"2.8.0","en":["eight"]},
		{"version":"3.0.0-beta.1","en":["beta"]},
		{"version":"3.0.0","en":["three"],"it":["tre"]},
		{"version":"3.1.0","en":["later"]}
	]`), &notes); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		from, to, want string
	}{
		{"2.7.0", "3.0.0", "3.0.0 2.8.0"},
		{"", "3.0.0", "3.0.0"}, // 2.8.0 and before never wrote down which version they were
		{"2.8.0", "3.0.0-beta.1", "3.0.0-beta.1"},
		{"3.0.0", "3.0.0", ""},
	} {
		var got []string
		for _, n := range UpdateNotes(notes, c.from, c.to, "it") {
			got = append(got, n.Version)
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("from %q to %q = %q, want %q", c.from, c.to, s, c.want)
		}
	}
	if got := UpdateNotes(notes, "2.8.0", "3.0.0", "it"); len(got) != 1 || got[0].Lines[0] != "tre" {
		t.Errorf("in Italian = %v", got)
	}
}

func TestHourlyIsForBetasUntilItIsPicked(t *testing.T) {
	s := DefaultSettings()
	if !s.OffersHourly("4.1.0-beta.1") || s.OffersHourly("4.1.0") {
		t.Error("Hourly is offered in a beta only")
	}
	s.PickUpdateEvery(hourly)
	s.PickUpdateEvery(weekly)
	s = saveAndOpen(t, s, "4.1.0")
	if !s.OffersHourly("4.1.0") || s.UpdateEvery != weekly {
		t.Error("Hourly stays once picked, and so does the last pick")
	}
}

func TestUpdatesAreCheckedDailyInABetaUntilPicked(t *testing.T) {
	if defaultUpdateEvery("4.1.0-beta.1") != daily || defaultUpdateEvery("4.1.0") != weekly {
		t.Error("daily in a beta, weekly in a final version")
	}
	byVersion := DefaultSettings().UpdateEvery
	for file, want := range map[string]int{
		`{"version": 2, "updateEvery": 604800}`:                      byVersion, // the old default
		`{"version": 2, "updateEvery": 0}`:                           0,
		`{"version": 2, "updateEvery": 86400, "pickedEvery": false}`: byVersion,
		`{"version": 2, "updateEvery": 604800, "pickedEvery": true}`: weekly,
	} {
		if got := DecodeSettings([]byte(file), "Default").UpdateEvery; got != want {
			t.Errorf("%s: %d, want %d", file, got, want)
		}
	}
}
