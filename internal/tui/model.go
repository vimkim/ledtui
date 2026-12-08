package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimkim/ledtui/internal/msi761"
	"github.com/vimkim/ledtui/internal/state"
)

const (
	paneZones    = 0
	paneControls = 1

	sliderR          = 0
	sliderG          = 1
	sliderB          = 2
	sliderBrightness = 3
	numSliders       = 4
)

// Options configures a new TUI Model.
type Options struct {
	Backend   msi761.Backend
	ConfigDir string
	State     state.AppState
	ReadOnly  bool
	PermHint  string
}

// Model holds the interactive Bubble Tea state for ledtui.
type Model struct {
	backend           msi761.Backend
	configDir         string
	state             state.AppState
	readOnly          bool
	permHint          string
	zones             []msi761.ZoneSpec
	selectedZoneIdx   int // 0 = All Zones, 1..N = individual zone
	focusPane         int // 0 = Zones, 1 = Controls
	selectedSlider    int // 0 = R, 1 = G, 2 = B, 3 = Brightness
	hexInputActive    bool
	hexBuffer         string
	renameInputActive bool
	renameBuffer      string
	statusMsg         string
	statusErr         bool
	width             int
	height            int
}

// NewModel constructs a Model from the provided Options.
func NewModel(opts Options) Model {
	opts.State.Normalize()
	status := "Ready — changes apply immediately"
	if opts.ReadOnly {
		status = "Read-only mode: device permissions required for writes"
	} else if opts.Backend != nil && opts.Backend.IsDemo() {
		status = "Demo mode — simulated MSI MYSTIC LIGHT (0db0:0076)"
	}
	return Model{
		backend:   opts.Backend,
		configDir: opts.ConfigDir,
		state:     opts.State,
		readOnly:  opts.ReadOnly,
		permHint:  opts.PermHint,
		zones:     msi761.AllZones(),
		statusMsg: status,
		width:     96,
		height:    30,
	}
}

// State returns a snapshot of the current AppState.
func (m Model) State() state.AppState {
	return m.state
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		if m.hexInputActive {
			return m.handleHexKey(msg)
		}
		if m.renameInputActive {
			return m.handleRenameKey(msg)
		}
		return m.handleNormalKey(msg)
	}
	return m, nil
}

func (m Model) handleHexKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m.quit()
	case tea.KeyEsc:
		m.hexInputActive = false
		m.hexBuffer = ""
		m.setStatus("Hex input cancelled", false)
		return m, nil
	case tea.KeyBackspace, tea.KeyDelete:
		if len(m.hexBuffer) > 0 {
			m.hexBuffer = m.hexBuffer[:len(m.hexBuffer)-1]
		}
		return m, nil
	case tea.KeyEnter:
		rgb, err := msi761.ParseHex(m.hexBuffer)
		if err != nil {
			m.setStatus(err.Error(), true)
			return m, nil
		}
		m.hexInputActive = false
		m.hexBuffer = ""
		m.applyColorToTargets(rgb, true, fmt.Sprintf("Applied %s", rgb.Hex()))
		return m, nil
	case tea.KeyRunes:
		for _, r := range msg.Runes {
			if isHexRune(r) && len(m.hexBuffer) < 6 {
				m.hexBuffer += strings.ToUpper(string(r))
			}
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleRenameKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m.quit()
	case tea.KeyEsc:
		m.renameInputActive = false
		m.renameBuffer = ""
		m.setStatus("Rename cancelled", false)
		return m, nil
	case tea.KeyCtrlU:
		m.renameBuffer = ""
		return m, nil
	case tea.KeyBackspace, tea.KeyDelete:
		runes := []rune(m.renameBuffer)
		if len(runes) > 0 {
			m.renameBuffer = string(runes[:len(runes)-1])
		}
		return m, nil
	case tea.KeyEnter:
		idx := m.selectedZoneIdx - 1
		if idx < 0 || idx >= len(m.zones) {
			m.renameInputActive = false
			m.renameBuffer = ""
			return m, nil
		}
		spec := m.zones[idx]
		if err := m.state.SetAlias(spec.ID, m.renameBuffer); err != nil {
			m.setStatus(err.Error(), true)
			return m, nil
		}
		if m.configDir != "" {
			if err := state.Save(m.configDir, m.state); err != nil {
				m.setStatus(fmt.Sprintf("Save failed: %v", err), true)
				return m, nil
			}
		}
		alias := m.state.Zones[spec.ID].Alias
		m.renameInputActive = false
		m.renameBuffer = ""
		if alias == "" {
			m.setStatus(fmt.Sprintf("Cleared alias for %s", spec.Label), false)
		} else {
			m.setStatus(fmt.Sprintf("Renamed %s to %q", spec.Label, alias), false)
		}
		return m, nil
	case tea.KeySpace:
		if utf8.RuneCountInString(m.renameBuffer) < 24 {
			m.renameBuffer += " "
		}
		return m, nil
	case tea.KeyRunes:
		for _, r := range msg.Runes {
			if r != ',' && unicode.IsPrint(r) && utf8.RuneCountInString(m.renameBuffer) < 24 {
				m.renameBuffer += string(r)
			}
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return m.quit()
	case "tab":
		if m.focusPane == paneZones {
			m.focusPane = paneControls
		} else {
			m.focusPane = paneZones
		}
	case "up", "k":
		m.moveVertical(-1)
	case "down", "j":
		m.moveVertical(1)
	case "left", "h":
		m.adjustActive(-5)
	case "right", "l":
		m.adjustActive(5)
	case "shift+left", "H":
		m.adjustActive(-15)
	case "shift+right", "L":
		m.adjustActive(15)
	case "[":
		m.adjustActive(-1)
	case "]":
		m.adjustActive(1)
	case " ", "space", "o":
		m.toggleTargets()
	case "x":
		m.blackoutAll()
	case "#":
		m.hexInputActive = true
		m.hexBuffer = ""
		m.setStatus("Enter 6-digit hex color (RRGGBB), Enter to apply, Esc to cancel", false)
	case "n":
		if m.selectedZoneIdx == 0 {
			m.setStatus("Select an individual zone to rename", false)
		} else {
			spec := m.zones[m.selectedZoneIdx-1]
			m.renameInputActive = true
			m.renameBuffer = m.state.Zones[spec.ID].Alias
			m.setStatus(fmt.Sprintf("Rename %s (Enter save, empty clears, Esc cancel)", spec.Label), false)
		}
	case "R":
		m.restoreFactory()
	case "s":
		m.saveExplicit()
	default:
		if p, ok := presetByKey(key); ok {
			if p.Off {
				m.turnTargetsOff()
			} else {
				m.applyColorToTargets(p.Color, true, fmt.Sprintf("Preset %s (%s)", p.Name, p.Color.Hex()))
			}
		}
	}
	return m, nil
}

func (m Model) quit() (tea.Model, tea.Cmd) {
	if !m.readOnly && m.configDir != "" {
		_ = state.Save(m.configDir, m.state)
	}
	return m, tea.Quit
}

func (m *Model) moveVertical(delta int) {
	if m.focusPane == paneZones {
		total := len(m.zones) + 1
		m.selectedZoneIdx = (m.selectedZoneIdx + delta + total) % total
		return
	}
	m.selectedSlider = (m.selectedSlider + delta + numSliders) % numSliders
}

func (m *Model) targetZoneIDs() []msi761.ZoneID {
	if m.selectedZoneIdx == 0 {
		ids := make([]msi761.ZoneID, len(m.zones))
		for i, z := range m.zones {
			ids[i] = z.ID
		}
		return ids
	}
	idx := m.selectedZoneIdx - 1
	if idx >= 0 && idx < len(m.zones) {
		return []msi761.ZoneID{m.zones[idx].ID}
	}
	return nil
}

func (m *Model) activeZoneState() state.ZoneState {
	ids := m.targetZoneIDs()
	if len(ids) == 0 {
		return state.DefaultZoneState()
	}
	return m.state.Zones[ids[0]]
}

func (m *Model) targetLabel() string {
	if m.selectedZoneIdx == 0 {
		return "All Zones"
	}
	idx := m.selectedZoneIdx - 1
	if idx >= 0 && idx < len(m.zones) {
		spec := m.zones[idx]
		if alias := m.state.Zones[spec.ID].Alias; alias != "" {
			return fmt.Sprintf("%s (%s)", alias, spec.Label)
		}
		return spec.Label
	}
	return "All Zones"
}

func (m *Model) adjustActive(delta int) {
	slider := m.selectedSlider
	if m.focusPane == paneZones {
		slider = sliderBrightness
	}
	cur := m.activeZoneState()
	ids := m.targetZoneIDs()
	switch slider {
	case sliderR:
		cur.Color.R = clampUint8(int(cur.Color.R) + delta)
	case sliderG:
		cur.Color.G = clampUint8(int(cur.Color.G) + delta)
	case sliderB:
		cur.Color.B = clampUint8(int(cur.Color.B) + delta)
	case sliderBrightness:
		cur.Brightness = clampInt(cur.Brightness+delta, 0, 100)
	}

	for _, id := range ids {
		zs := m.state.Zones[id]
		switch slider {
		case sliderR:
			zs.Color.R = cur.Color.R
		case sliderG:
			zs.Color.G = cur.Color.G
		case sliderB:
			zs.Color.B = cur.Color.B
		case sliderBrightness:
			zs.Brightness = cur.Brightness
		}
		if slider != sliderBrightness && !zs.Enabled {
			zs.Enabled = true
		}
		m.state.Zones[id] = zs
	}

	m.applyHardware(fmt.Sprintf("Updated %s (%s @ %d%%)", m.targetLabel(), cur.Color.Hex(), cur.Brightness))
}

func (m *Model) toggleTargets() {
	ids := m.targetZoneIDs()
	anyOn := false
	for _, id := range ids {
		if m.state.Zones[id].Enabled {
			anyOn = true
			break
		}
	}
	nextEnabled := !anyOn
	for _, id := range ids {
		zs := m.state.Zones[id]
		zs.Enabled = nextEnabled
		m.state.Zones[id] = zs
	}
	verb := "OFF"
	if nextEnabled {
		verb = "ON"
	}
	m.applyHardware(fmt.Sprintf("%s turned %s", m.targetLabel(), verb))
}

func (m *Model) turnTargetsOff() {
	for _, id := range m.targetZoneIDs() {
		zs := m.state.Zones[id]
		zs.Enabled = false
		m.state.Zones[id] = zs
	}
	m.applyHardware(fmt.Sprintf("%s turned OFF", m.targetLabel()))
}

func (m *Model) blackoutAll() {
	for _, z := range m.zones {
		zs := m.state.Zones[z.ID]
		zs.Enabled = false
		m.state.Zones[z.ID] = zs
	}
	m.applyHardware("All zones turned OFF (blackout)")
}

func (m *Model) applyColorToTargets(rgb msi761.RGB, enable bool, label string) {
	for _, id := range m.targetZoneIDs() {
		zs := m.state.Zones[id]
		zs.Color = rgb
		if enable {
			zs.Enabled = true
		}
		m.state.Zones[id] = zs
	}
	m.applyHardware(fmt.Sprintf("%s -> %s", label, m.targetLabel()))
}

func (m *Model) applyHardware(successMsg string) {
	if m.readOnly || m.backend == nil {
		m.setStatus("Read-only mode: run 'ledtui udev-rule' or 'sudo ledtui'", true)
		return
	}
	if err := m.backend.ApplyZones(m.state.EffectiveColors()); err != nil {
		m.setStatus(fmt.Sprintf("Apply failed: %v", err), true)
		return
	}
	if m.configDir != "" {
		if err := state.Save(m.configDir, m.state); err != nil {
			m.setStatus(fmt.Sprintf("Applied, but state save failed: %v", err), true)
			return
		}
	}
	m.setStatus(successMsg, false)
}

func (m *Model) restoreFactory() {
	if m.readOnly || m.backend == nil {
		m.setStatus("Read-only mode: cannot restore without device write access", true)
		return
	}
	if m.configDir == "" {
		m.setStatus("No config directory configured for factory backup", true)
		return
	}
	pkt, err := state.LoadFactoryBackup(m.configDir)
	if err != nil {
		m.setStatus(fmt.Sprintf("Factory backup unavailable: %v", err), true)
		return
	}
	if err := m.backend.RestoreSetup(pkt[:]); err != nil {
		m.setStatus(fmt.Sprintf("Restore failed: %v", err), true)
		return
	}
	m.setStatus("Restored factory 0x50 configuration", false)
}

func (m *Model) saveExplicit() {
	if m.configDir == "" {
		m.setStatus("No config directory available", true)
		return
	}
	if err := state.Save(m.configDir, m.state); err != nil {
		m.setStatus(fmt.Sprintf("Save failed: %v", err), true)
		return
	}
	m.setStatus(fmt.Sprintf("Saved %s", state.StatePath(m.configDir)), false)
}

func (m *Model) setStatus(msg string, isErr bool) {
	m.statusMsg = msg
	m.statusErr = isErr
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampUint8(v int) uint8 {
	return uint8(clampInt(v, 0, 255))
}

func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
