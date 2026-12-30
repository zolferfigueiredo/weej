//go:build windows

package winui

import (
	"image"
	"image/color"
	"testing"
)

func TestOnTileShowsAWhitePicture(t *testing.T) {
	white := image.NewNRGBA(image.Rect(0, 0, 2, 4))
	white.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	got := onTile(white, 4)
	if got.Rect != image.Rect(0, 0, 4, 4) {
		t.Fatalf("size = %v, want 4x4", got.Rect)
	}
	for _, c := range []struct {
		x, y int
		want color.NRGBA
	}{{1, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255}}, {0, 0, tileColor}, {2, 3, tileColor}} {
		if at := got.NRGBAAt(c.x, c.y); at != c.want {
			t.Errorf("pixel %d,%d = %v, want %v", c.x, c.y, at, c.want)
		}
	}
}

// The shell multiplies the alpha into an icon's colours, and some icons come with none at all.
func TestStraightAlpha(t *testing.T) {
	half := []byte{64, 0, 128, 128, 0, 0, 0, 0}
	straightAlpha(half)
	if half[0] != 128 || half[2] != 255 || half[3] != 128 || half[7] != 0 {
		t.Errorf("half see-through = %v", half)
	}
	solid := []byte{10, 20, 30, 0, 40, 50, 60, 0}
	straightAlpha(solid)
	if solid[0] != 10 || solid[3] != 255 || solid[7] != 255 {
		t.Errorf("no alpha = %v, want it opaque with its colours kept", solid)
	}
}
