package core

import (
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestDebounceKeepsTheLastValue(t *testing.T) {
	var mu sync.Mutex
	var landed []int
	d := NewDebouncer()
	for v := 1; v <= 3; v++ {
		v := v
		d.Debounce("brightness:0", 50*time.Millisecond, func() {
			mu.Lock()
			landed = append(landed, v)
			mu.Unlock()
		})
	}
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(landed, []int{3}) {
		t.Errorf("landed = %v, want [3]", landed)
	}
}

func TestSpeedsStayAboveTheWiperDropout(t *testing.T) {
	speeds := []Speed{SpeedSlow, SpeedMedium, SpeedFast, SpeedSuperFast}
	var last time.Duration = -1
	for _, s := range speeds {
		settle := s.Settle()
		if settle <= 110*time.Millisecond {
			t.Errorf("%v.Settle() = %v, want > 110ms", s, settle)
		}
		if last >= 0 && settle >= last {
			t.Errorf("%v.Settle() = %v, want less than the previous speed's %v", s, settle, last)
		}
		last = settle
	}
}

type fakeApplier struct {
	mu      sync.Mutex
	applied []Job
	huds    []Job
	// displays overrides where a kind of job shows its HUD.
	displays map[JobKind]string
	levels   map[JobKind]float64
}

func (f *fakeApplier) Level(job Job) (float64, bool) {
	s, ok := f.levels[job.Kind]
	return s, ok
}

func (f *fakeApplier) Display(job Job) string {
	if d, ok := f.displays[job.Kind]; ok {
		return d
	}
	switch job.Kind {
	case JobBrightness, JobContrast:
		return "screen:" + strconv.Itoa(job.Screen)
	default:
		return "primary"
	}
}

func (f *fakeApplier) Apply(job Job, s float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied = append(f.applied, job)
}

func (f *fakeApplier) HUD(job Job, s float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.huds = append(f.huds, job)
}

func TestEngineListsTheMutedColumns(t *testing.T) {
	e := NewEngine(&fakeApplier{})
	setup := Setup{Columns: []int{0, 1, 2}, Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}, {}, {{Kind: JobMicrophone}}}}}}
	e.ToggleMute(2, setup)
	e.ToggleMute(0, setup)
	if got := e.Muted(); !slices.Equal(got, []int{0, 2}) {
		t.Errorf("muted = %v, want 0 and 2", got)
	}
	e.ToggleMute(0, setup)
	e.UnmuteAll(setup)
	if got := e.Muted(); len(got) != 0 {
		t.Errorf("muted = %v, want none", got)
	}
}

func TestEngineImmediateJobsApplyAtOnce(t *testing.T) {
	a := &fakeApplier{}
	e := NewEngine(a)
	setup := Setup{
		Columns:  []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}},
		Speed:    SpeedSuperFast,
	}
	e.Handle([]int{1023}, setup, false)
	e.Handle([]int{0}, setup, false)
	e.Handle([]int{1023}, setup, false)

	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.applied) != 2 || a.applied[0].Kind != JobMaster {
		t.Errorf("applied = %v, want master twice (each move, not the first reading)", a.applied)
	}
	if len(a.huds) != 2 {
		t.Errorf("huds = %v, want one HUD per change", a.huds)
	}
}

func TestEngineOneHUDPerDisplayPerKnobChange(t *testing.T) {
	a := &fakeApplier{}
	e := NewEngine(a)
	setup := Setup{
		Columns: []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{
			{Kind: JobBrightness, Screen: 0},
			{Kind: JobContrast, Screen: 0},
		}}}},
		Speed: SpeedSuperFast,
	}
	e.Handle([]int{1023}, setup, false)
	e.Handle([]int{0}, setup, false)
	e.Handle([]int{1023}, setup, false)

	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.huds) != 2 || a.huds[0].Kind != JobBrightness || a.huds[1].Kind != JobBrightness {
		t.Errorf("huds = %v, want one per change, brightness claiming screen 0 first", a.huds)
	}
}

func TestEngineJobsOnOneMonitorShareItsHUD(t *testing.T) {
	a := &fakeApplier{displays: map[JobKind]string{JobBrightness: "primary"}}
	e := NewEngine(a)
	setup := Setup{
		Columns:  []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}, {Kind: JobBrightness, Screen: 0}}}}},
		Speed:    SpeedSuperFast,
	}
	e.Handle([]int{1023}, setup, false)
	e.Handle([]int{0}, setup, false)

	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.huds) != 1 || a.huds[0].Kind != JobMaster {
		t.Errorf("huds = %v, want master's alone, its screen being the primary", a.huds)
	}
}

func TestEngineJobWithNoDisplayLeavesItToTheNext(t *testing.T) {
	a := &fakeApplier{displays: map[JobKind]string{JobFocusedApp: ""}}
	e := NewEngine(a)
	setup := Setup{
		Columns:  []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobFocusedApp}, {Kind: JobMaster}}}}},
		Speed:    SpeedSuperFast,
	}
	e.Handle([]int{1023}, setup, false)
	e.Handle([]int{0}, setup, false)

	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.applied) != 2 {
		t.Errorf("applied = %v, want both jobs", a.applied)
	}
	if len(a.huds) != 1 || a.huds[0].Kind != JobMaster {
		t.Errorf("huds = %v, want master's alone", a.huds)
	}
}

func TestEngineTellsOnlyOfMovesThatChangeJobs(t *testing.T) {
	e := NewEngine(&fakeApplier{})
	type change struct{ from, to float64 }
	var got []change
	e.Changed = func(_ int, from, to float64, _ []Job) { got = append(got, change{from, to}) }
	setup := Setup{Columns: []int{0}, Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}}, Speed: SpeedSuperFast}
	for _, v := range []int{0, 0, 3, 1023, 1023} {
		e.Handle([]int{v}, setup, false)
	}
	e.ToggleMute(0, setup)
	if !reflect.DeepEqual(got, []change{{0, 1}, {1, 0}}) {
		t.Errorf("changes = %v, want the turn to the top and the mute: not the first reading, a jitter or a repeat", got)
	}
}

func TestEngineDropsASingleStrayReading(t *testing.T) {
	a := &recordingApplier{}
	e := NewEngine(a)
	e.HoldJumps = true
	var dropped []float64
	e.Jump = func(_ int, _, to float64, gone bool) {
		if gone {
			dropped = append(dropped, to)
		}
	}
	setup := Setup{Columns: []int{0}, Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}}, Speed: SpeedSuperFast}
	// 77%, a stray 98%, then 77% again, as an Arduino sent it.
	for _, v := range []int{788, 1003, 788} {
		e.Handle([]int{v}, setup, false)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.values) != 0 || len(dropped) != 1 {
		t.Errorf("applied %v and dropped %v, want the stray reading dropped and nothing applied", a.values, dropped)
	}
}

func TestEngineLetsAFastTurnThroughOneReadingLate(t *testing.T) {
	a := &recordingApplier{}
	e := NewEngine(a)
	e.HoldJumps = true
	setup := Setup{Columns: []int{0}, Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}}, Speed: SpeedSuperFast}
	for _, v := range []int{0, 400, 900, 1023, 1023} {
		e.Handle([]int{v}, setup, false)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.values) != 2 || a.values[0] != 900.0/1023 || a.values[1] != 1 {
		t.Errorf("applied %v, want the turn confirmed at 900 and then the top", a.values)
	}
}

func TestEngineTakesAConnectsFirstReadingAsABaseline(t *testing.T) {
	a := &fakeApplier{}
	e := NewEngine(a)
	setup := Setup{
		Columns:  []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}},
		Speed:    SpeedSuperFast,
	}
	e.Handle([]int{512}, setup, false)
	e.Handle([]int{600}, setup, false)
	e.Reset()
	e.Handle([]int{900}, setup, false)

	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.applied) != 1 || len(a.huds) != 1 {
		t.Errorf("applied %v with HUDs %v, want only the move, not either first reading", a.applied, a.huds)
	}
}

func TestEngineNewJobWaitsForTheKnobToMove(t *testing.T) {
	a := &fakeApplier{}
	e := NewEngine(a)
	unmapped := Setup{Columns: []int{0}, Profiles: []Profile{{}}, Speed: SpeedSuperFast}
	mapped := Setup{
		Columns:  []int{0},
		Profiles: []Profile{{Jobs: [][]Job{{{Kind: JobMaster}}}}},
		Speed:    SpeedSuperFast,
	}
	e.Handle([]int{512}, unmapped, false)
	e.Handle([]int{512}, mapped, false)
	a.mu.Lock()
	if len(a.applied) != 0 {
		t.Errorf("applied = %v, want nothing until the knob moves", a.applied)
	}
	a.mu.Unlock()
	e.Handle([]int{600}, mapped, false)
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.applied) != 1 {
		t.Errorf("applied = %v, want one apply once the knob moved", a.applied)
	}
}

func TestEngineLinesFollowKnobOrder(t *testing.T) {
	a := &fakeApplier{}
	e := NewEngine(a)
	setup := Setup{
		Columns: []int{0, 3, 2, 4, 1},
		Profiles: []Profile{{Jobs: [][]Job{
			{{Kind: JobMaster}},
			{{Kind: JobBrightness, Screen: 0}},
			{{Kind: JobBrightness, Screen: 1}},
			{},
			{{Kind: JobBuiltinBrightness}},
		}}},
		Speed: SpeedSuperFast,
	}
	e.Handle([]int{1023, 0, 0, 0, 0}, setup, false)
	lines := e.Lines()
	if len(lines) != 4 {
		t.Fatalf("lines = %v, want 4 entries", lines)
	}
	want := []JobKind{JobMaster, JobBrightness, JobBrightness, JobBuiltinBrightness}
	for i, k := range want {
		if lines[i].Job.Kind != k {
			t.Errorf("lines[%d].Job.Kind = %v, want %v", i, lines[i].Job.Kind, k)
		}
	}
}
