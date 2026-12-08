package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimkim/ledtui/internal/msi761"
)

var (
	colorAccent   = lipgloss.Color("#38BDF8")
	colorSubtle   = lipgloss.Color("#6B7280")
	colorBorder   = lipgloss.Color("#374151")
	colorActiveBd = lipgloss.Color("#38BDF8")
	colorText     = lipgloss.Color("#E5E7EB")
	colorMuted    = lipgloss.Color("#9CA3AF")
	colorOK       = lipgloss.Color("#10B981")
	colorWarn     = lipgloss.Color("#F59E0B")
	colorErr      = lipgloss.Color("#EF4444")
	colorDemo     = lipgloss.Color("#06B6D4")
)

func (m Model) View() string {
	totalW := m.width
	if totalW < 40 {
		totalW = 80
	}
	if totalW > 116 {
		totalW = 116
	}

	var sections []string
	sections = append(sections, m.renderHeader(totalW))

	if m.readOnly {
		sections = append(sections, m.renderReadOnlyBanner(totalW))
	}

	if totalW >= 72 {
		leftW := 34
		if totalW >= 78 {
			leftW = 36
		}
		rightW := totalW - leftW - 1
		left := m.renderZonesPane(leftW)
		right := m.renderControlsPane(rightW)
		sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right))
	} else {
		sections = append(sections, m.renderZonesPane(totalW))
		sections = append(sections, m.renderControlsPane(totalW))
	}

	sections = append(sections, m.renderStatusBar(totalW))
	sections = append(sections, m.renderHelpFooter(totalW))
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m Model) renderHeader(width int) string {
	badge := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#0B1120")).
		Background(colorAccent).
		Padding(0, 1).
		Render("ledtui")

	board := "MSI MYSTIC LIGHT"
	devPath := "no device"
	if m.backend != nil {
		info := m.backend.Info()
		board = info.DisplayBoard()
		if info.DevPath != "" {
			devPath = info.DevPath
		}
	}

	var pillText string
	var pillColor lipgloss.Color
	switch {
	case m.readOnly:
		pillText = "READ-ONLY"
		pillColor = colorWarn
	case m.backend != nil && m.backend.IsDemo():
		pillText = "DEMO"
		pillColor = colorDemo
	default:
		pillText = "LIVE"
		pillColor = colorOK
	}
	pill := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#0B1120")).
		Background(pillColor).
		Padding(0, 1).
		Render(pillText)

	titleText := lipgloss.NewStyle().Bold(true).Foreground(colorText).Render(" " + board + " ")
	devText := lipgloss.NewStyle().Foreground(colorMuted).Render("[" + devPath + "] ")

	left := badge + titleText + devText
	gap := width - lipgloss.Width(left) - lipgloss.Width(pill) - 2
	if gap < 1 {
		gap = 1
	}
	line := left + strings.Repeat(" ", gap) + pill
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Width(width-2).
		Padding(0, 1).
		Render(line)
}

func (m Model) renderReadOnlyBanner(width int) string {
	hint := m.permHint
	if hint == "" {
		hint = "Permission denied — run 'ledtui udev-rule' for rootless access, or 'sudo ledtui'"
	}
	return lipgloss.NewStyle().
		Foreground(colorWarn).
		Bold(true).
		Width(width).
		Padding(0, 1).
		Render("⚠ " + hint)
}

func (m Model) renderZonesPane(width int) string {
	borderColor := colorBorder
	if m.focusPane == paneZones {
		borderColor = colorActiveBd
	}
	innerW := width - 4
	if innerW < 18 {
		innerW = 18
	}

	header := lipgloss.NewStyle().Bold(true).Foreground(colorAccent).Render("ZONES")
	lines := []string{header, ""}

	// Row 0: All Zones (Sync)
	allOn := 0
	for _, z := range m.zones {
		if m.state.Zones[z.ID].Enabled {
			allOn++
		}
	}
	firstZS := m.state.Zones[m.zones[0].ID]
	allIndicator := "○"
	if allOn > 0 {
		allIndicator = "●"
	}
	allCursor := "  "
	if m.selectedZoneIdx == 0 {
		allCursor = "> "
	}
	allSwatch := renderSwatch(firstZS.Effective())
	allLabel := fmt.Sprintf("%s%s All Zones (%d/%d)", allCursor, allIndicator, allOn, len(m.zones))
	lines = append(lines, m.styleZoneRow(allLabel+"  "+allSwatch, m.selectedZoneIdx == 0, innerW))
	lines = append(lines, lipgloss.NewStyle().Foreground(colorSubtle).Render(strings.Repeat("─", innerW)))

	for i, z := range m.zones {
		rowIdx := i + 1
		zs := m.state.Zones[z.ID]
		ind := lipgloss.NewStyle().Foreground(colorSubtle).Render("○")
		if zs.Enabled {
			ind = lipgloss.NewStyle().Foreground(colorOK).Render("●")
		}
		cursor := "  "
		if m.selectedZoneIdx == rowIdx {
			cursor = "> "
		}
		swatch := renderSwatch(zs.Effective())
		hex := zs.Color.Hex()
		if !zs.Enabled {
			hex = "OFF    "
		}
		rowText := fmt.Sprintf("%s%s %-8s %s %s %3d%%", cursor, ind, truncateDisplay(m.state.DisplayName(z), 8), swatch, hex, zs.Brightness)
		lines = append(lines, m.styleZoneRow(rowText, m.selectedZoneIdx == rowIdx, innerW))
		descText := z.Description
		if zs.Alias != "" {
			descText = z.Label + " · " + z.Description
		}
		desc := lipgloss.NewStyle().Foreground(colorSubtle).Render("    " + descText)
		lines = append(lines, desc)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func (m Model) styleZoneRow(text string, selected bool, width int) string {
	st := lipgloss.NewStyle().Foreground(colorText).Width(width)
	if selected {
		st = st.Bold(true).Foreground(colorAccent)
	}
	return st.Render(text)
}

func (m Model) renderControlsPane(width int) string {
	borderColor := colorBorder
	if m.focusPane == paneControls {
		borderColor = colorActiveBd
	}
	innerW := width - 4
	if innerW < 24 {
		innerW = 24
	}

	zs := m.activeZoneState()
	eff := zs.Effective()
	stateTag := lipgloss.NewStyle().Foreground(colorSubtle).Bold(true).Render("OFF")
	if zs.Enabled {
		stateTag = lipgloss.NewStyle().Foreground(colorOK).Bold(true).Render("ON")
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(colorAccent).Render("CONTROLS — "+m.targetLabel()) + "  " + stateTag

	// Full-width preview bar
	previewSwatch := lipgloss.NewStyle().
		Background(lipgloss.Color(eff.Hex())).
		Width(innerW).
		Render(" ")
	previewMeta := fmt.Sprintf("Target: %s   Effective: %s   Brightness: %d%%", zs.Color.Hex(), eff.Hex(), zs.Brightness)
	if !zs.Enabled {
		previewMeta += "  (OFF)"
	}

	sliders := []struct {
		idx   int
		label string
		val   int
		max   int
		fill  lipgloss.Color
	}{
		{sliderR, "Red  ", int(zs.Color.R), 255, lipgloss.Color("#EF4444")},
		{sliderG, "Green", int(zs.Color.G), 255, lipgloss.Color("#10B981")},
		{sliderB, "Blue ", int(zs.Color.B), 255, lipgloss.Color("#3B82F6")},
		{sliderBrightness, "Bright", zs.Brightness, 100, colorAccent},
	}

	barWidth := innerW - 18
	if barWidth < 10 {
		barWidth = 10
	}

	var sliderLines []string
	for _, s := range sliders {
		active := m.focusPane == paneControls && m.selectedSlider == s.idx
		cursor := "  "
		labelStyle := lipgloss.NewStyle().Foreground(colorMuted)
		if active {
			cursor = "> "
			labelStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
		}
		bar := renderBar(s.val, s.max, barWidth, s.fill)
		unit := fmt.Sprintf("%3d", s.val)
		if s.idx == sliderBrightness {
			unit = fmt.Sprintf("%3d%%", s.val)
		}
		sliderLines = append(sliderLines, fmt.Sprintf("%s%s %s %s", cursor, labelStyle.Render(fmt.Sprintf("%-6s", s.label)), bar, unit))
	}

	// Presets grid (2 columns x 5 rows)
	presetsHeader := lipgloss.NewStyle().Bold(true).Foreground(colorText).Render("PRESETS (keys 0-9)")
	allPresets := Presets()
	var presetRows []string
	colW := innerW / 2
	for r := 0; r < 5; r++ {
		leftP := allPresets[r]
		rightP := allPresets[r+5]
		leftCell := fmt.Sprintf("[%s] %s %-11s", leftP.Key, renderSwatch(leftP.Color), leftP.Name)
		rightCell := fmt.Sprintf("[%s] %s %-11s", rightP.Key, renderSwatch(rightP.Color), rightP.Name)
		presetRows = append(presetRows,
			lipgloss.NewStyle().Width(colW).Render(leftCell)+
				lipgloss.NewStyle().Width(innerW-colW).Render(rightCell),
		)
	}

	blocks := []string{
		title,
		"",
		previewSwatch,
		lipgloss.NewStyle().Foreground(colorMuted).Render(previewMeta),
		"",
		strings.Join(sliderLines, "\n"),
		"",
		presetsHeader,
		strings.Join(presetRows, "\n"),
	}

	if m.hexInputActive {
		hexBox := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1).
			Render(fmt.Sprintf("Hex Color: #%s_", m.hexBuffer))
		blocks = append(blocks, "", hexBox)
	}

	if m.renameInputActive && m.selectedZoneIdx > 0 && m.selectedZoneIdx <= len(m.zones) {
		label := m.zones[m.selectedZoneIdx-1].Label
		renameBox := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1).
			Render(fmt.Sprintf("Rename %s: %s_", label, m.renameBuffer))
		blocks = append(blocks, "", renameBox)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width-2).
		Padding(0, 1).
		Render(strings.Join(blocks, "\n"))
}

func (m Model) renderStatusBar(width int) string {
	col := colorOK
	if m.statusErr {
		col = colorErr
	}
	return lipgloss.NewStyle().
		Foreground(col).
		Width(width).
		Padding(0, 1).
		Render(m.statusMsg)
}

func (m Model) renderHelpFooter(width int) string {
	help := "↑↓/jk nav • tab pane • ←→/hl ±5 • H/L ±15 • [/] ±1 • space toggle • x all off • 0-9 presets • # hex • n rename • R factory • q quit"
	return lipgloss.NewStyle().
		Foreground(colorSubtle).
		Width(width).
		Padding(0, 1).
		Render(help)
}

func truncateDisplay(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}

func renderSwatch(c msi761.RGB) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(c.Hex())).
		Render("███")
}

func renderBar(val, maxVal, width int, fill lipgloss.Color) string {
	if maxVal <= 0 {
		maxVal = 1
	}
	filled := (val*width + maxVal/2) / maxVal
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	empty := width - filled
	onPart := lipgloss.NewStyle().Foreground(fill).Render(strings.Repeat("█", filled))
	offPart := lipgloss.NewStyle().Foreground(colorBorder).Render(strings.Repeat("░", empty))
	return onPart + offPart
}
