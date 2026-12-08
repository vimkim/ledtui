package state

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/vimkim/ledtui/internal/msi761"
)

func TestSaveLoadRoundTripAndEffectiveColors(t *testing.T) {
	dir := t.TempDir()

	// Missing file returns DefaultState (all disabled)
	st, err := Load(dir)
	if err != nil {
		t.Fatalf("Load missing file failed: %v", err)
	}
	if len(st.Zones) != len(msi761.AllZones()) {
		t.Fatalf("expected %d zones, got %d", len(msi761.AllZones()), len(st.Zones))
	}
	for id, c := range st.EffectiveColors() {
		if c != (msi761.RGB{}) {
			t.Fatalf("default zone %s should be off, got %v", id, c)
		}
	}

	st.Zones[msi761.ZoneJARGB1] = ZoneState{
		Enabled:    true,
		Color:      msi761.RGB{R: 200, G: 100, B: 50},
		Brightness: 50,
	}
	st.Zones[msi761.ZoneJAF] = ZoneState{
		Enabled:    false,
		Color:      msi761.RGB{R: 255, G: 255, B: 255},
		Brightness: 100,
	}

	if err := Save(dir, st); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after Save failed: %v", err)
	}

	eff := loaded.EffectiveColors()
	if eff[msi761.ZoneJARGB1] != (msi761.RGB{R: 100, G: 50, B: 25}) {
		t.Fatalf("JARGB1 effective = %v, want {100,50,25}", eff[msi761.ZoneJARGB1])
	}
	if eff[msi761.ZoneJAF] != (msi761.RGB{}) {
		t.Fatalf("JAF effective = %v, want {0,0,0}", eff[msi761.ZoneJAF])
	}
}

func TestEnsureFactoryBackupDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()

	first := make([]byte, msi761.SetupReportSize)
	first[0] = msi761.SetupReportID
	first[1] = 0xAA
	first[289] = 0x01 // must be sanitized to 0x00

	created, err := EnsureFactoryBackup(dir, first)
	if err != nil {
		t.Fatalf("first EnsureFactoryBackup failed: %v", err)
	}
	if !created {
		t.Fatal("expected created=true on first backup")
	}

	second := make([]byte, msi761.SetupReportSize)
	second[0] = msi761.SetupReportID
	second[1] = 0xBB

	created2, err := EnsureFactoryBackup(dir, second)
	if err != nil {
		t.Fatalf("second EnsureFactoryBackup failed: %v", err)
	}
	if created2 {
		t.Fatal("expected created=false when backup already exists")
	}

	loaded, err := LoadFactoryBackup(dir)
	if err != nil {
		t.Fatalf("LoadFactoryBackup failed: %v", err)
	}
	if loaded[1] != 0xAA || loaded[289] != 0x00 {
		t.Fatalf("backup content unexpected: byte[1]=0x%02X byte[289]=0x%02X", loaded[1], loaded[289])
	}
}

func TestConfigDirRespectsXDG(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", custom)
	got, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir failed: %v", err)
	}
	want := filepath.Join(custom, "ledtui")
	if !bytes.Equal([]byte(got), []byte(want)) {
		t.Fatalf("ConfigDir = %q, want %q", got, want)
	}
	_ = os.RemoveAll(custom)
}
