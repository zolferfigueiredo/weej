// Command mockglyphs writes the pictures the app draws for its window, for internal/ui/web/mock.js,
// which stands in for Go in a plain browser: the app's icon, the glyphs and the light patterns.
//
//	go run ./tools/mockglyphs internal/ui/web/mockglyphs.json
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/zolferfigueiredo/weej/internal/core"
	"github.com/zolferfigueiredo/weej/internal/draw"
)

var glyphs = map[string]draw.GlyphKind{
	"speaker":       draw.GlyphSpeaker,
	"speakerMuted":  draw.GlyphSpeakerMuted,
	"mic":           draw.GlyphMic,
	"sun":           draw.GlyphSun,
	"contrast":      draw.GlyphContrast,
	"moon":          draw.GlyphMoon,
	"keyboard":      draw.GlyphKeyboard,
	"zoom":          draw.GlyphZoom,
	"app":           draw.GlyphApp,
	"play":          draw.GlyphPlay,
	"pause":         draw.GlyphPause,
	"playPause":     draw.GlyphPlayPause,
	"stop":          draw.GlyphStop,
	"previousTrack": draw.GlyphPreviousTrack,
	"nextTrack":     draw.GlyphNextTrack,
	"volumeUp":      draw.GlyphVolumeUp,
	"volumeDown":    draw.GlyphVolumeDown,
	"micMuted":      draw.GlyphMicMuted,
	"closeApp":      draw.GlyphCloseApp,
	"globe":         draw.GlyphGlobe,
	"screen":        draw.GlyphScreen,
	"lock":          draw.GlyphLock,
	"power":         draw.GlyphPower,
	"arrowLeft":     draw.GlyphArrowLeft,
	"arrowRight":    draw.GlyphArrowRight,
	"list":          draw.GlyphList,
	"gear":          draw.GlyphGear,
	"bulb":          draw.GlyphBulb,
	"bulbOn":        draw.GlyphBulbOn,
	"bulbOff":       draw.GlyphBulbOff,
	"check":         draw.GlyphCheck,
	"cross":         draw.GlyphCross,
	"doubleCheck":   draw.GlyphDoubleCheck,
	"plus":          draw.GlyphPlus,
	"changes":       draw.GlyphChanges,
	"folder":        draw.GlyphFolder,
	"terminal":      draw.GlyphTerminal,
	"chat":          draw.GlyphChat,
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: mockglyphs <out.json>")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(path string) error {
	signs := map[string]string{}
	for name, kind := range glyphs {
		signs[name] = dataURL(draw.Glyph(kind, 96, color.White))
	}
	samples := map[string][]int{}
	for _, p := range core.LightPatterns {
		samples[p] = core.LightSample(p)
	}
	data, err := json.MarshalIndent(map[string]any{
		"icon": dataURL(draw.AppIcon(224)), "glyphs": signs, "lightPatterns": core.LightPatterns, "lightSamples": samples,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func dataURL(img image.Image) string {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err) // a drawing in memory can't fail to encode
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
