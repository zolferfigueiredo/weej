package core

import (
	"slices"
	"testing"
	"time"
)

// usageCopy is one copy of WeeJ, and what stats.zolfer.com would have got from it.
type usageCopy struct {
	s       Settings
	offline bool
	ids     int
	got     []UsageMessage
}

// check does what the app does every hour, saving the settings and reading them back.
func (c *usageCopy) check(t *testing.T, version string, now time.Time) {
	t.Helper()
	m, due := c.s.UsageDue(version, now)
	if due {
		if m.ID == "" {
			c.ids++
			m.ID = string(rune('a' - 1 + c.ids))
			c.s.UsageID = m.ID
		}
		if !c.offline {
			c.got = append(c.got, m)
			c.s = c.s.UsageSent(m, now)
		}
	}
	data, err := EncodeSettings(c.s)
	if err != nil {
		t.Fatal(err)
	}
	c.s = DecodeSettings(data, "Default")
}

func (c *usageCopy) expect(t *testing.T, events ...string) {
	t.Helper()
	var got []string
	for _, m := range c.got {
		got = append(got, m.Event)
	}
	if !slices.Equal(got, events) {
		t.Errorf("sent %v, want %v", got, events)
	}
}

func TestUsageIsReportedOnceAWeek(t *testing.T) {
	start := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC) // a Thursday
	c := usageCopy{s: DefaultSettings()}
	for _, at := range []time.Duration{0, time.Second, time.Hour, 64 * time.Hour} {
		c.check(t, "1.0.0", start.Add(at)) // the rest of that week, over New Year
	}
	c.expect(t, "installed")
	// Sunday at 00:00 UTC starts the next one, whatever zone this PC is in.
	sunday := start.Add(65 * time.Hour).In(time.FixedZone("", -5*3600))
	for _, at := range []time.Duration{0, 48 * time.Hour, 167 * time.Hour, 168 * time.Hour} {
		c.check(t, "1.0.0", sunday.Add(at))
	}
	c.expect(t, "installed", "active", "active")
	if c.got[0].ID != c.got[2].ID {
		t.Error("the ID changed")
	}
}

func TestUsageReportsAnUpdateOnceEvenAfterBeingOffline(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	c := usageCopy{s: DefaultSettings(), offline: true}
	c.check(t, "1.0.0", now)
	c.offline = false
	c.check(t, "1.0.0", now)
	c.offline = true
	c.check(t, "1.1.0", now)
	c.offline = false
	c.check(t, "1.1.0", now)
	c.check(t, "1.1.0", now)
	c.expect(t, "installed", "updated")
	if want := (UsageMessage{"updated", c.got[0].ID, "1.1.0", "1.0.0"}); c.got[1] != want {
		t.Errorf("sent %v, want %v", c.got[1], want)
	}
}

func TestUsageOffSendsNothingAndForgetsTheID(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	c := usageCopy{s: DefaultSettings()}
	c.check(t, "1.0.0", now)
	c.s = c.s.WithUsageData(false)
	c.check(t, "1.1.0", now.AddDate(0, 0, 7))
	c.expect(t, "installed")
	if c.s.UsageData || c.s.UsageID != "" || c.s.UsageVersion != "" || !c.s.UsageWeek.IsZero() {
		t.Errorf("kept %q, %q, %v", c.s.UsageID, c.s.UsageVersion, c.s.UsageWeek)
	}
	if late := c.s.UsageSent(c.got[0], now); late.UsageVersion != "" {
		t.Error("a message that was under way brought it back")
	}
	c.s = c.s.WithUsageData(true)
	c.check(t, "1.1.0", now)
	c.expect(t, "installed", "installed")
	if c.got[0].ID == c.got[1].ID {
		t.Error("turned on again, it kept its ID")
	}
}

func TestUsageIsOnForSettingsFromBeforeIt(t *testing.T) {
	if s := DecodeSettings([]byte(`{"version":2}`), "Default"); !s.UsageData {
		t.Error("usage data is off")
	}
}

func TestUsageMessageHoldsOnlyWhatSettingsSays(t *testing.T) {
	form := UsageMessage{"updated", "1", "1.1.0", "1.0.0"}.Form("10.0.26100", "x64")
	if got, want := form.Encode(), "app=weej&arch=x64&event=updated&id=1&os=windows&os_version=10.0.26100&previous=1.0.0&version=1.1.0"; got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}
