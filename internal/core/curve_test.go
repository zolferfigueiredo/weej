package core

import (
	"math"
	"testing"
)

// Ends stay ends, half way is 24%, and Position is Level the other way round.
func TestCurveLogarithmic(t *testing.T) {
	c := CurveLogarithmic
	if c.Level(0) != 0 || c.Level(1) != 1 || Percent(c.Level(0.5)) != 24 {
		t.Errorf("0, half and 1 give %v, %v and %v", c.Level(0), c.Level(0.5), c.Level(1))
	}
	for i := range 101 {
		u := float64(i) / 100
		if got := c.Position(c.Level(u)); math.Abs(got-u) > 1e-9 {
			t.Errorf("%v comes back as %v", u, got)
		}
		if CurveLinear.Level(u) != u || CurveLinear.Position(u) != u {
			t.Errorf("linear changes %v", u)
		}
	}
}

// Faders and knobs each go by their own curve, and only their volumes do.
func TestEngineCurves(t *testing.T) {
	d := NewDevice("d1", "Desk", DeviceDIY, 1, 1, 0, "Default")
	d.Controls[0].Input, d.Controls[1].Input = 0, 1
	d.FaderCurve = CurveLogarithmic
	volumes := []Job{{Kind: JobMaster}, {Kind: JobMicrophone}, {Kind: JobSystemSounds}, {Kind: JobApp, Exe: "a.exe"}, {Kind: JobFocusedApp}, {Kind: JobOtherApps}}
	others := []Job{{Kind: JobBuiltinBrightness}, {Kind: JobBrightness}, {Kind: JobContrast}, {Kind: JobNightLight}, {Kind: JobExternalKeyboard}, {Kind: JobZoom}}
	d.Profiles[0].Jobs = [][]Job{{{Kind: JobMaster}}, append(volumes, others...)}
	rec := &recordingApplier{}
	e := NewEngine(rec)
	e.Handle([]int{0, 0}, d.EngineSetup(), false)
	e.Handle([]int{512, 512}, d.EngineSetup(), false)
	// The other jobs wait for Speed and are applied from their timers.
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.values) < 1+len(volumes) {
		t.Fatalf("applied %v, want every volume at once", rec.applied)
	}
	for i, line := range e.Lines() {
		want := 50
		if i > 0 && line.Job.IsVolume() {
			want = 24
		}
		if line.Percent != want {
			t.Errorf("line %d, %s, says %d%%, want %d%%", i, line.Job.Kind, line.Percent, want)
		}
		if i <= len(volumes) && Percent(rec.values[i]) != want {
			t.Errorf("%s was set to %v, want %d%%", rec.applied[i].Kind, rec.values[i], want)
		}
	}
	for _, job := range others {
		if CurveLogarithmic.For(job) != CurveLinear {
			t.Errorf("%s follows a curve", job.Kind)
		}
	}
}

// A control not heard from yet unmutes to the very volume its job had.
func TestEngineUnmutesToTheLevelRead(t *testing.T) {
	d := NewDevice("d1", "SMC", DeviceSMC, 0, 0, 0, "Default")
	d.Profiles[0].Jobs[0] = []Job{{Kind: JobMaster}}
	a := &levelApplier{level: 0.3}
	e := NewEngine(a)
	e.ToggleMute(0, d.EngineSetup())
	e.ToggleMute(0, d.EngineSetup())
	if len(a.calls) != 2 || a.calls[0].u != 0 || math.Abs(a.calls[1].u-0.3) > 1e-9 {
		t.Errorf("applied %v, want 0 and then 0.3 again", a.calls)
	}
}

type levelApplier struct {
	recordApplier
	level float64
}

func (l *levelApplier) Level(Job) (float64, bool) { return l.level, true }
