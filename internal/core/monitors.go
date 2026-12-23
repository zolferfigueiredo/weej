package core

import (
	"math"
	"sort"
)

type Display struct {
	ID       string
	Left     int
	Top      int
	Right    int
	Bottom   int
	Internal bool
	Primary  bool
}

// The internal display is dropped, not sorted to the front: on a machine where it sits at a
// negative coordinate, leaving it in would silently make it "screen 1".
// ScreenCount is how many screens the job list offers: the external screens Windows reports,
// and at least as many as the highest one a profile already uses, so a job for a screen that
// is unplugged right now can still be seen and unticked.
func ScreenCount(externals int, devices []Device) int {
	n := externals
	for _, p := range allProfiles(devices) {
		for _, row := range p.Jobs {
			for _, j := range row {
				if (j.Kind == JobBrightness || j.Kind == JobContrast) && j.Screen+1 > n {
					n = j.Screen + 1
				}
			}
		}
	}
	return n
}

func Externals(displays []Display) []Display {
	var out []Display
	for _, d := range displays {
		if !d.Internal {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Left != out[j].Left {
			return out[i].Left < out[j].Left
		}
		return out[i].Top < out[j].Top
	})
	return out
}

// maxShade is how black a screen gets at the bottom of the knob: short of 1, so it can still be read.
const maxShade = 0.85

// ShadeAlpha is how opaque the black over a screen is, from 0 to 255, for its brightness in percent.
func ShadeAlpha(percent int) uint8 {
	return uint8(math.Round(float64(100-max(0, min(100, percent))) / 100 * maxShade * 255))
}

func allProfiles(devices []Device) []DeviceProfile {
	var out []DeviceProfile
	for _, d := range devices {
		out = append(out, d.Profiles...)
	}
	return out
}
