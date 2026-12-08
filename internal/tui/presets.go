package tui

import "github.com/vimkim/ledtui/internal/msi761"

// Preset binds a single digit key ('0'-'9') to a named RGB color.
type Preset struct {
	Key   string
	Name  string
	Color msi761.RGB
	Off   bool
}

var presets = []Preset{
	{Key: "0", Name: "Off", Color: msi761.RGB{R: 0x00, G: 0x00, B: 0x00}, Off: true},
	{Key: "1", Name: "Warm White", Color: msi761.RGB{R: 0xFF, G: 0xE4, B: 0xB5}},
	{Key: "2", Name: "Soft Amber", Color: msi761.RGB{R: 0xFF, G: 0x8C, B: 0x24}},
	{Key: "3", Name: "Pure White", Color: msi761.RGB{R: 0xFF, G: 0xFF, B: 0xFF}},
	{Key: "4", Name: "Ice Blue", Color: msi761.RGB{R: 0x38, G: 0xBD, B: 0xF8}},
	{Key: "5", Name: "Deep Blue", Color: msi761.RGB{R: 0x1D, G: 0x4E, B: 0xD8}},
	{Key: "6", Name: "Emerald", Color: msi761.RGB{R: 0x10, G: 0xB9, B: 0x81}},
	{Key: "7", Name: "Crimson", Color: msi761.RGB{R: 0xEF, G: 0x44, B: 0x44}},
	{Key: "8", Name: "Violet", Color: msi761.RGB{R: 0x8B, G: 0x5C, B: 0xF6}},
	{Key: "9", Name: "Cyan", Color: msi761.RGB{R: 0x06, G: 0xB6, B: 0xD4}},
}

// Presets returns a copy of all quick color presets (0-9).
func Presets() []Preset {
	out := make([]Preset, len(presets))
	copy(out, presets)
	return out
}

func presetByKey(key string) (Preset, bool) {
	for _, p := range presets {
		if p.Key == key {
			return p, true
		}
	}
	return Preset{}, false
}
