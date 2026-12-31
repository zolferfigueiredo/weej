//go:build windows

package app

import (
	"sync"
	"time"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/ui/winui"
)

// wizardRun is a board being calibrated: its frames and presses go to the wizard instead of its
// jobs and buttons, and Settings shows each step.
type wizardRun struct {
	mu     sync.Mutex
	device string
	cal    *core.Calibration
	stop   chan struct{}
}

func (app *App) wizardFor(id string) *wizardRun {
	app.mu.Lock()
	defer app.mu.Unlock()
	if app.wizard != nil && app.wizard.device == id {
		return app.wizard
	}
	return nil
}

// startWizard calibrates the given controls of a board, every one when none are given; another
// board being calibrated stops first, and one already being calibrated carries on.
func (app *App) startWizard(id string, controls []int) {
	d, ok := app.device(id)
	if !ok || d.Type == core.DeviceSMC {
		return
	}
	if app.wizardFor(id) != nil {
		app.pushWizard()
		return
	}
	if len(controls) == 0 {
		controls = make([]int, len(d.Controls))
		for i := range controls {
			controls[i] = i
		}
	}
	app.endWizard(false)
	w := &wizardRun{device: id, cal: core.NewCalibration(d, controls), stop: make(chan struct{})}
	app.mu.Lock()
	app.wizard = w
	app.mu.Unlock()
	go func() {
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-w.stop:
				return
			case <-tick.C:
				app.pushWizard()
			}
		}
	}()
	app.pushWizard()
}

// calibrateIfNeeded calibrates a board that connects with a control not found yet, as one just
// added or one that never was, once per launch. Main loop.
func (app *App) calibrateIfNeeded(id string) {
	d, ok := app.device(id)
	if !ok || d.Type == core.DeviceSMC || d.Calibrated() || app.calibrationOffered[id] {
		return
	}
	if app.calibrationOffered == nil {
		app.calibrationOffered = map[string]bool{}
	}
	app.calibrationOffered[id] = true
	app.mu.Lock()
	busy := app.wizard != nil
	app.mu.Unlock()
	if busy {
		return
	}
	var controls []int
	for k, c := range d.Controls {
		if c.Input < 0 {
			controls = append(controls, k)
		}
	}
	app.openSettings("")
	app.startWizard(id, controls)
}

func (w *wizardRun) feed(raw []int) { w.step(func() { w.cal.Feed(raw) }) }

func (w *wizardRun) press(id int) { w.step(func() { w.cal.Press(id) }) }

// step plays a sound as a control is found or a press counts: the user is watching the board,
// not the screen.
func (w *wizardRun) step(do func()) {
	w.mu.Lock()
	before := w.cal.State()
	do()
	after := w.cal.State()
	w.mu.Unlock()
	if after.Index != before.Index || after.Count != before.Count {
		winui.Beep()
	}
}

// wizardPayload is the step Settings shows, or nil when no board is being calibrated.
func (app *App) wizardPayload() map[string]any {
	app.mu.Lock()
	w := app.wizard
	app.mu.Unlock()
	if w == nil {
		return nil
	}
	w.mu.Lock()
	s, done := w.cal.State(), w.cal.Done()
	w.mu.Unlock()
	return map[string]any{
		"device": w.device, "control": s.Control, "kind": s.Kind, "stage": s.Stage, "count": s.Count,
		"need": s.Need, "warning": s.Warning, "other": s.Other, "index": s.Index,
		"total": s.Total, "done": done, "found": s.Found, "skipAll": s.CanSkipAll,
	}
}

func (app *App) pushWizard() {
	win := app.settingsWin
	if win == nil {
		return
	}
	if p := app.wizardPayload(); p != nil {
		p["type"] = "wizard"
		win.Send(p)
	}
}

// wizardOp is a button in the wizard: next, skip, skipAll, redo, cancel or finish.
func (app *App) wizardOp(op string) {
	app.mu.Lock()
	w := app.wizard
	app.mu.Unlock()
	if w == nil {
		return
	}
	switch op {
	case "next":
		w.mu.Lock()
		w.cal.Next()
		w.mu.Unlock()
		app.pushWizard()
	case "skip":
		w.mu.Lock()
		w.cal.Skip()
		w.mu.Unlock()
		app.pushWizard()
	case "skipAll":
		w.mu.Lock()
		skipped := w.cal.SkipAll()
		w.mu.Unlock()
		if skipped {
			app.endWizard(true)
		}
	case "redo":
		w.mu.Lock()
		w.cal.Redo()
		w.mu.Unlock()
		app.pushWizard()
	case "finish":
		app.endWizard(true)
	default:
		app.endWizard(false)
	}
}

// endWizard stops calibrating, keeping what was found when apply is set.
func (app *App) endWizard(apply bool) {
	app.mu.Lock()
	w := app.wizard
	app.wizard = nil
	app.mu.Unlock()
	if w == nil {
		return
	}
	close(w.stop)
	if apply {
		w.mu.Lock()
		controls := w.cal.Result()
		w.mu.Unlock()
		s := app.snapshotSettings()
		if i := deviceIndex(s, w.device); i >= 0 {
			s.Devices[i].Controls = controls
			app.applySettings(s)
			app.sendDevice(s.Devices[i], []string{"controls"})
		}
	}
	if win := app.settingsWin; win != nil {
		win.Send(map[string]any{"type": "wizard", "device": w.device, "end": true, "finished": apply})
	}
}
