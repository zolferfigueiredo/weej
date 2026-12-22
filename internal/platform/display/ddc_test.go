//go:build windows

package display

import (
	"errors"
	"slices"
	"testing"
)

// fakeDDC is a DDC with one screen, whose writes fail for as long as fails says.
func fakeDDC(fails *int, shades *[]int) *DDC {
	return &DDC{
		done:     make(chan struct{}),
		monitors: func() []Monitor { return []Monitor{{Screen: -1, ID: "panel"}, {Screen: 0, ID: "a"}} },
		send: func(m Monitor, _ byte, _ int) error {
			if m.ID != "a" {
				return nil
			}
			if *fails > 0 {
				*fails--
				return errors.New("no answer")
			}
			return nil
		},
		shade: func(id string, percent int) {
			if id != "a" {
				percent = -1
			}
			*shades = append(*shades, percent)
		},
		screens: map[string]screenState{},
	}
}

func TestAScreenDDCCantReachIsDimmed(t *testing.T) {
	fails, shades := 1000, []int(nil)
	d := fakeDDC(&fails, &shades)
	d.write(0, vcpBrightness, 40)
	d.write(0, vcpBrightness, 10)
	d.write(0, vcpBrightness, 100)
	if want := []int{40, 10, 100}; !slices.Equal(shades, want) {
		t.Errorf("shades = %v, want %v", shades, want)
	}
}

func TestOneMissedWriteDimsNothing(t *testing.T) {
	fails, shades := 1, []int(nil)
	d := fakeDDC(&fails, &shades)
	d.write(0, vcpBrightness, 40)
	if want := []int{100}; !slices.Equal(shades, want) {
		t.Errorf("shades = %v, want %v: the write worked the second time", shades, want)
	}
}

// A monitor that has taken a write has a brightness of its own, so one that stops answering, as one
// asleep does, isn't dimmed on top of it.
func TestAScreenThatOnceAnsweredIsNeverDimmed(t *testing.T) {
	fails, shades := 0, []int(nil)
	d := fakeDDC(&fails, &shades)
	d.write(0, vcpBrightness, 80)
	fails = 1000
	d.write(0, vcpBrightness, 20)
	if want := []int{100}; !slices.Equal(shades, want) {
		t.Errorf("shades = %v, want %v", shades, want)
	}
}

func TestAWriteThatWorksClearsTheShade(t *testing.T) {
	fails, shades := ddcAttempts, []int(nil)
	d := fakeDDC(&fails, &shades)
	d.write(0, vcpBrightness, 30)
	d.write(0, vcpBrightness, 30)
	if want := []int{30, 100}; !slices.Equal(shades, want) {
		t.Errorf("shades = %v, want %v", shades, want)
	}
}

func TestContrastAndUnpluggedScreensDimNothing(t *testing.T) {
	fails, shades := 1000, []int(nil)
	d := fakeDDC(&fails, &shades)
	d.write(0, vcpContrast, 10)
	d.write(5, vcpBrightness, 10)
	if len(shades) != 0 {
		t.Errorf("shades = %v, want none", shades)
	}
}
