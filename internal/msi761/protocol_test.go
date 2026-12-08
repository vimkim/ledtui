package msi761

import (
	"bytes"
	"testing"
)

func TestBuildDirectSetupPacket(t *testing.T) {
	pkt := BuildDirectSetupPacket()
	if len(pkt) != SetupReportSize {
		t.Fatalf("expected length %d, got %d", SetupReportSize, len(pkt))
	}
	if pkt[0] != SetupReportID {
		t.Fatalf("expected report ID 0x50, got 0x%02X", pkt[0])
	}
	if pkt[289] != 0x00 {
		t.Fatalf("expected save byte[289] == 0x00, got 0x%02X", pkt[289])
	}

	// Row 0 (JARGB_1) and Row 3 (JAF) active rows
	for _, row := range []int{0, 3} {
		got := pkt[1+row*16 : 1+(row+1)*16]
		if !bytes.Equal(got, argbActiveRow[:]) {
			t.Fatalf("row %d mismatch: got %x want %x", row, got, argbActiveRow)
		}
	}
	// Rows 4..16 zeroed except trailing 0x1E
	for _, row := range []int{4, 16} {
		got := pkt[1+row*16 : 1+(row+1)*16]
		if !bytes.Equal(got, zeroedRow[:]) {
			t.Fatalf("row %d mismatch: got %x want %x", row, got, zeroedRow)
		}
	}
	// Row 17 (Select all)
	got17 := pkt[1+17*16 : 1+18*16]
	if !bytes.Equal(got17, selectAllRow[:]) {
		t.Fatalf("row 17 mismatch: got %x want %x", got17, selectAllRow)
	}
}

func TestBuildPerLEDPacket(t *testing.T) {
	c := RGB{R: 0x12, G: 0xAB, B: 0xEF}
	for _, z := range AllZones() {
		pkt := BuildPerLEDPacket(z.Hdr0, z.Hdr1, c)
		if len(pkt) != PerLEDReportSize {
			t.Fatalf("zone %s length = %d, want %d", z.ID, len(pkt), PerLEDReportSize)
		}
		wantHdr := []byte{0x51, 0x09, z.Hdr0, z.Hdr1, 0x00, 0x00, 240}
		if !bytes.Equal(pkt[:7], wantHdr) {
			t.Fatalf("zone %s header = %x, want %x", z.ID, pkt[:7], wantHdr)
		}
		for _, ledIdx := range []int{0, 239} {
			off := 7 + ledIdx*3
			if pkt[off] != c.R || pkt[off+1] != c.G || pkt[off+2] != c.B {
				t.Fatalf("zone %s LED %d = %02x%02x%02x, want 12abef", z.ID, ledIdx, pkt[off], pkt[off+1], pkt[off+2])
			}
		}
	}
}

func TestParseHexAndScale(t *testing.T) {
	c, err := ParseHex("#38bdf8")
	if err != nil {
		t.Fatalf("unexpected ParseHex error: %v", err)
	}
	if c.Hex() != "#38BDF8" {
		t.Fatalf("expected #38BDF8, got %s", c.Hex())
	}
	if _, err := ParseHex("zzzzzz"); err == nil {
		t.Fatal("expected error for non-hex input")
	}
	if _, err := ParseHex("12345"); err == nil {
		t.Fatal("expected error for short input")
	}

	if got := c.Scale(0); got != (RGB{}) {
		t.Fatalf("Scale(0) = %v, want {0,0,0}", got)
	}
	if got := c.Scale(100); got != c {
		t.Fatalf("Scale(100) = %v, want %v", got, c)
	}
	half := (RGB{R: 200, G: 100, B: 50}).Scale(50)
	if half != (RGB{R: 100, G: 50, B: 25}) {
		t.Fatalf("Scale(50) = %v, want {100,50,25}", half)
	}
}

func TestSanitizeRestorePacket(t *testing.T) {
	if _, err := SanitizeRestorePacket(make([]byte, 10)); err == nil {
		t.Fatal("expected error for wrong length")
	}
	badID := make([]byte, SetupReportSize)
	badID[0] = 0x51
	if _, err := SanitizeRestorePacket(badID); err == nil {
		t.Fatal("expected error for wrong report ID")
	}

	valid := make([]byte, SetupReportSize)
	valid[0] = SetupReportID
	valid[289] = 0x01 // Attempted save flag must be cleared
	sanitized, err := SanitizeRestorePacket(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sanitized[289] != 0x00 {
		t.Fatalf("expected byte[289] cleared to 0x00, got 0x%02X", sanitized[289])
	}
}
