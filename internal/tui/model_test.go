package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimkim/ledtui/internal/msi761"
	"github.com/vimkim/ledtui/internal/state"
)

func newTestModel(t *testing.T) (Model, *msi761.MockBackend) {
	t.Helper()
	mock := msi761.NewMockBackend()
	dir := t.TempDir()
	m := NewModel(Options{
		Backend:   mock,
		ConfigDir: dir,
		State:     state.DefaultState(),
	})
	return m, mock
}

func sendKey(m Model, key tea.KeyMsg) Model {
	next, _ := m.Update(key)
	return next.(Model)
}

func sendRune(m Model, r rune) Model {
	return sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
}

func TestInitialRenderAndPresetApply(t *testing.T) {
	m, mock := newTestModel(t)
	out := m.View()
	if !strings.Contains(out, "ledtui") || !strings.Contains(out, "JARGB_1") {
		t.Fatalf("unexpected initial View output:\n%s", out)
	}

	// Press '4' -> Ice Blue (#38BDF8) to all zones
	m = sendRune(m, '4')
	want := msi761.RGB{R: 0x38, G: 0xBD, B: 0xF8}
	for _, z := range msi761.AllZones() {
		if mock.Applied[z.ID] != want {
			t.Fatalf("zone %s = %v, want %v", z.ID, mock.Applied[z.ID], want)
		}
	}
}

func TestZoneToggleAndBlackout(t *testing.T) {
	m, mock := newTestModel(t)
	m = sendRune(m, '4') // enable all zones Ice Blue

	// Move to JARGB_1 (index 1) and toggle off with Space
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeySpace})

	if mock.Applied[msi761.ZoneJARGB1] != (msi761.RGB{}) {
		t.Fatalf("JARGB_1 should be off, got %v", mock.Applied[msi761.ZoneJARGB1])
	}
	wantBlue := msi761.RGB{R: 0x38, G: 0xBD, B: 0xF8}
	if mock.Applied[msi761.ZoneJARGB2] != wantBlue {
		t.Fatalf("JARGB_2 should remain on, got %v", mock.Applied[msi761.ZoneJARGB2])
	}

	// Press 'x' -> Blackout all zones
	m = sendRune(m, 'x')
	for _, z := range msi761.AllZones() {
		if mock.Applied[z.ID] != (msi761.RGB{}) {
			t.Fatalf("after blackout zone %s = %v, want {0,0,0}", z.ID, mock.Applied[z.ID])
		}
	}
}

func TestHexInputAndSliderAdjust(t *testing.T) {
	m, mock := newTestModel(t)

	// Enter hex mode, type ff00aa, press Enter
	m = sendRune(m, '#')
	for _, r := range "ff00aa" {
		m = sendRune(m, r)
	}
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	want := msi761.RGB{R: 0xFF, G: 0x00, B: 0xAA}
	if mock.Applied[msi761.ZoneJAF] != want {
		t.Fatalf("after hex input JAF = %v, want %v", mock.Applied[msi761.ZoneJAF], want)
	}

	// Tab to Controls pane (sliderR selected) and reduce Red by 5
	prevCalls := mock.ApplyCount
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
	m = sendRune(m, 'h')
	if mock.ApplyCount <= prevCalls {
		t.Fatal("expected slider adjustment to trigger ApplyZones")
	}
	if mock.Applied[msi761.ZoneJAF].R != 250 {
		t.Fatalf("expected R=250 after -5, got %d", mock.Applied[msi761.ZoneJAF].R)
	}
}

func TestZoneRenameAndClear(t *testing.T) {
	m, _ := newTestModel(t)

	// Pressing 'n' on All Zones does not enter rename mode
	m = sendRune(m, 'n')
	if m.renameInputActive {
		t.Fatal("rename mode should not open when All Zones is selected")
	}

	// Select zone 1 (JARGB_1), rename to "case"
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})
	m = sendRune(m, 'n')
	if !m.renameInputActive {
		t.Fatal("expected rename mode active for JARGB_1")
	}
	for _, r := range "case" {
		m = sendRune(m, r)
	}
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	if m.renameInputActive {
		t.Fatal("expected rename mode closed after Enter")
	}
	if got := m.State().Zones[msi761.ZoneJARGB1].Alias; got != "case" {
		t.Fatalf("JARGB_1 alias = %q, want %q", got, "case")
	}
	view := m.View()
	if !strings.Contains(view, "case") || !strings.Contains(view, "JARGB_1") {
		t.Fatalf("expected alias and hardware label in view:\n%s", view)
	}

	// Open rename again, Ctrl+U clears buffer, Enter clears alias
	m = sendRune(m, 'n')
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyCtrlU})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.State().Zones[msi761.ZoneJARGB1].Alias; got != "" {
		t.Fatalf("expected cleared alias, got %q", got)
	}
}
