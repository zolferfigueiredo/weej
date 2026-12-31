//go:build windows

package app

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/updater"
)

// reportUsage tells the server what's due, if anything. Offline or refused, it is simply due again
// at the next hourly check. UI thread only.
func (app *App) reportUsage() {
	server := cmp.Or(os.Getenv("STATS_URL"), core.StatsURL)
	now := time.Now()
	s := app.snapshotSettings()
	m, due := s.UsageDue(core.AppVersion, now)
	if !due || server == "" {
		return
	}
	if m.ID == "" {
		id, err := windows.GenerateGUID()
		if err != nil {
			return
		}
		m.ID = strings.ToLower(strings.Trim(id.String(), "{}"))
		s.UsageID = m.ID
		app.persistSettings(s)
	}
	v := windows.RtlGetVersion()
	form := m.Form(fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber), updater.Arch())
	go func() {
		if !sendUsage(server, form) {
			return
		}
		app.loop.Invoke(func() { app.persistSettings(app.snapshotSettings().UsageSent(m, now)) })
	}()
}

func sendUsage(server string, form url.Values) bool {
	client := http.Client{Timeout: 15 * time.Second}
	resp, err := client.PostForm(server, form)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusNoContent
}
