package releasenotes

import (
	"testing"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/lang"
)

// WeeJ shows them after it updates itself into this version.
func TestThisVersionBringsItsNotes(t *testing.T) {
	for _, l := range lang.Languages {
		notes := core.UpdateNotes(All(), "", core.AppVersion, l.Code)
		if len(notes) != 1 || len(notes[0].Lines) == 0 || notes[0].Date == "" {
			t.Errorf("%s: %s has the notes %v", l.Code, core.AppVersion, notes)
		}
	}
}
