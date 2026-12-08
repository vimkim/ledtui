package msi761

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	TargetVendorID  = 0x0DB0
	TargetProductID = 0x0076
	TargetHIDID     = "0003:00000DB0:00000076"

	SetupReportID    = 0x50
	SetupReportSize  = 290
	PerLEDReportID   = 0x51
	PerLEDReportSize = 727
	NumLEDsPerZone   = 240
)

// RGB represents an 8-bit sRGB color.
type RGB struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}

// Hex returns the uppercase #RRGGBB representation of the color.
func (c RGB) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// ParseHex parses an RRGGBB or #RRGGBB hex string into an RGB value.
func ParseHex(s string) (RGB, error) {
	cleaned := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(cleaned) != 6 {
		return RGB{}, fmt.Errorf("color must be 6 hex digits (RRGGBB), got %q", s)
	}
	v, err := strconv.ParseUint(cleaned, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return RGB{
		R: uint8((v >> 16) & 0xFF),
		G: uint8((v >> 8) & 0xFF),
		B: uint8(v & 0xFF),
	}, nil
}

// Scale scales each channel by a 0-100 brightness percentage.
func (c RGB) Scale(brightness int) RGB {
	if brightness <= 0 {
		return RGB{}
	}
	if brightness >= 100 {
		return c
	}
	return RGB{
		R: uint8((int(c.R)*brightness + 50) / 100),
		G: uint8((int(c.G)*brightness + 50) / 100),
		B: uint8((int(c.B)*brightness + 50) / 100),
	}
}

// ZoneID identifies a direct-addressable header zone on the 761-byte controller.
type ZoneID string

const (
	ZoneJARGB1 ZoneID = "jargb1"
	ZoneJARGB2 ZoneID = "jargb2"
	ZoneJARGB3 ZoneID = "jargb3"
	ZoneJAF    ZoneID = "jaf"
)

// ZoneSpec describes a controllable motherboard ARGB/fan zone and its 0x51 header bytes.
type ZoneSpec struct {
	ID          ZoneID
	Label       string
	Description string
	Hdr0        byte
	Hdr1        byte
}

var zoneSpecs = []ZoneSpec{
	{ID: ZoneJARGB1, Label: "JARGB_1", Description: "5V ARGB Header 1", Hdr0: 0x04, Hdr1: 0x00},
	{ID: ZoneJARGB2, Label: "JARGB_2", Description: "5V ARGB Header 2", Hdr0: 0x04, Hdr1: 0x01},
	{ID: ZoneJARGB3, Label: "JARGB_3", Description: "5V ARGB Header 3", Hdr0: 0x04, Hdr1: 0x02},
	{ID: ZoneJAF, Label: "JAF", Description: "EZ Conn Fan/ARGB", Hdr0: 0x08, Hdr1: 0x00},
}

// AllZones returns a copy of all supported direct zones in deterministic order.
func AllZones() []ZoneSpec {
	out := make([]ZoneSpec, len(zoneSpecs))
	copy(out, zoneSpecs)
	return out
}

// ZoneSpecByID looks up a ZoneSpec by its ZoneID (case-insensitive).
func ZoneSpecByID(id ZoneID) (ZoneSpec, bool) {
	norm := ZoneID(strings.ToLower(strings.TrimSpace(string(id))))
	for _, z := range zoneSpecs {
		if z.ID == norm {
			return z, true
		}
	}
	return ZoneSpec{}, false
}

var (
	argbActiveRow = [16]byte{0x09, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x03, 0x15, 0x78}
	zeroedRow     = [16]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x1E}
	selectAllRow  = [16]byte{0x09, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x03, 0x95, 0x1E}
)

// BuildDirectSetupPacket builds the 290-byte 0x50 direct-mode configuration packet.
// Byte 289 (save flag) is always 0x00 so nothing is flashed to the controller EEPROM.
func BuildDirectSetupPacket() [SetupReportSize]byte {
	var pkt [SetupReportSize]byte
	pkt[0] = SetupReportID
	for row := 0; row < 4; row++ {
		copy(pkt[1+row*16:], argbActiveRow[:])
	}
	for row := 4; row < 17; row++ {
		copy(pkt[1+row*16:], zeroedRow[:])
	}
	copy(pkt[1+17*16:], selectAllRow[:])
	pkt[289] = 0x00
	return pkt
}

// BuildPerLEDPacket builds a 727-byte 0x51 direct per-LED packet filling all 240 LEDs with c.
func BuildPerLEDPacket(hdr0, hdr1 byte, c RGB) [PerLEDReportSize]byte {
	var pkt [PerLEDReportSize]byte
	pkt[0] = PerLEDReportID
	pkt[1] = 0x09
	pkt[2] = hdr0
	pkt[3] = hdr1
	pkt[4] = 0x00
	pkt[5] = 0x00
	pkt[6] = NumLEDsPerZone
	for i := 0; i < NumLEDsPerZone; i++ {
		off := 7 + i*3
		pkt[off] = c.R
		pkt[off+1] = c.G
		pkt[off+2] = c.B
	}
	return pkt
}

// SanitizeRestorePacket validates a 290-byte 0x50 backup and clears the volatile save byte.
func SanitizeRestorePacket(raw []byte) ([SetupReportSize]byte, error) {
	var pkt [SetupReportSize]byte
	if len(raw) != SetupReportSize {
		return pkt, fmt.Errorf("invalid 0x50 report size %d (expected %d)", len(raw), SetupReportSize)
	}
	if raw[0] != SetupReportID {
		return pkt, fmt.Errorf("invalid report ID 0x%02X (expected 0x%02X)", raw[0], SetupReportID)
	}
	copy(pkt[:], raw)
	pkt[289] = 0x00
	return pkt, nil
}
