// Package releasenotes is what changed in each version, built into the app so it can show what's new
// after it updates itself.
package releasenotes

import (
	"embed"
	"encoding/json"
)

//go:embed *.json
var files embed.FS

// All is every version's notes, in the shape latest.json has them.
func All() []map[string]json.RawMessage {
	entries, _ := files.ReadDir(".")
	notes := make([]map[string]json.RawMessage, 0, len(entries))
	for _, e := range entries {
		data, err := files.ReadFile(e.Name())
		var note map[string]json.RawMessage
		if err == nil && json.Unmarshal(data, &note) == nil {
			notes = append(notes, note)
		}
	}
	return notes
}
