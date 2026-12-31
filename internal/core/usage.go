package core

import (
	"net/url"
	"time"
)

// StatsURL is where a released copy counts itself. release.yml sets it, so any other build has
// nowhere to send to, unless the STATS_URL environment variable names a server to try it on.
var StatsURL string

// UsageMessage is what WeeJ tells stats.zolfer.com to count the copies in use: that this one was
// installed, updated or used this week. Settings and the README say this is all that's sent, so
// change them with it.
type UsageMessage struct {
	Event, ID, Version, Previous string
}

func (m UsageMessage) Form(osVersion, arch string) url.Values {
	v := url.Values{
		"app": {"weej"}, "event": {m.Event}, "id": {m.ID}, "version": {m.Version},
		"os": {"windows"}, "os_version": {osVersion}, "arch": {arch},
	}
	if m.Previous != "" {
		v.Set("previous", m.Previous)
	}
	return v
}

// WithUsageData turns Send usage data on or off. Off also forgets the ID, so a copy turned on
// again can't be told to be the same one.
func (s Settings) WithUsageData(on bool) Settings {
	s.UsageData = on
	if !on {
		s.UsageID, s.UsageVersion, s.UsageWeek = "", "", time.Time{}
	}
	return s
}

// UsageDue is what to send now, if anything, without its ID: "installed" once, "updated" once per
// version, else "active" once a week.
func (s Settings) UsageDue(version string, now time.Time) (m UsageMessage, due bool) {
	m = UsageMessage{Event: "active", ID: s.UsageID, Version: version}
	switch s.UsageVersion {
	case "":
		m.Event = "installed"
	case version:
		due = !s.UsageWeek.Equal(usageWeek(now))
		return m, due && s.UsageData
	default:
		m.Event, m.Previous = "updated", s.UsageVersion
	}
	return m, s.UsageData
}

// UsageSent is the settings once the server has m. Turned off while it was being sent, the copy
// stays forgotten.
func (s Settings) UsageSent(m UsageMessage, now time.Time) Settings {
	if s.UsageID == m.ID {
		s.UsageVersion, s.UsageWeek = m.Version, usageWeek(now)
	}
	return s
}

// usageWeek is the Sunday, in UTC, that now's week starts on: the server counts all copies by the
// same week.
func usageWeek(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 0, 0, 0, 0, time.UTC)
}
