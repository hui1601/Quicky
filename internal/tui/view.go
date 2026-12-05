package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	quicky "github.com/hui1601/Quicky/lib"
)

// View renders one complete frame at the last known terminal size.
func (m Model) View() string {
	width, height := m.width, m.height
	if width <= 0 {
		width = defaultWidth
	}
	if height <= 0 {
		height = defaultHeight
	}
	if width < 24 || height < 8 {
		return ansi.Truncate("terminal too small — resize to at least 24×8", width, "")
	}

	header := m.renderHeader(width)
	lines := []string{header}
	reserved := 2 // header + footer
	if m.errBanner != "" {
		lines = append(lines, m.renderBanner(width))
		reserved++
	}
	bodyHeight := maxInt(3, height-reserved)
	lines = append(lines, m.renderBody(width, bodyHeight))
	lines = append(lines, m.renderFooter(width))
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m Model) renderHeader(width int) string {
	left := m.styles.title.Render("QUICKY") + m.styles.subtitle.Render("  earbud console")
	right := m.statusChip()
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		left = ansi.Truncate(left, maxInt(0, width-ansi.StringWidth(right)-1), "…")
		gap = maxInt(1, width-ansi.StringWidth(left)-ansi.StringWidth(right))
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) statusChip() string {
	label := "● " + m.status.String()
	switch m.status {
	case statusConnected:
		return m.styles.success.Render(label)
	case statusConnecting, statusDisconnecting:
		return m.styles.warning.Render(label)
	case statusScanning:
		return m.styles.accent.Render(label)
	default:
		return m.styles.muted.Render(label)
	}
}

func (m Model) renderBanner(width int) string {
	message := " ! " + m.errBanner
	return m.styles.banner.Render(padLine(ansi.Truncate(message, width, "…"), width))
}

func (m Model) renderFooter(width int) string {
	hints := m.footerHints()
	var parts []string
	for _, hint := range hints {
		parts = append(parts, m.styles.footerKey.Render(hint.Key)+" "+m.styles.footer.Render(hint.Label))
	}
	line := strings.Join(parts, m.styles.footer.Render("  ·  "))
	return ansi.Truncate(line, width, "…")
}

type keyHint struct {
	Key   string
	Label string
}

func (m Model) footerHints() []keyHint {
	hints := []keyHint{{"tab", "screens"}}
	switch m.screen {
	case screenDevices:
		hints = append(hints, keyHint{"s", "scan"}, keyHint{"enter", "connect"}, keyHint{"n", "rename"})
	case screenNoise:
		hints = append(hints, keyHint{"enter", "apply"}, keyHint{"←/→", "adjust"})
	case screenAudio:
		hints = append(hints, keyHint{"enter", "edit/apply"}, keyHint{"←/→", "adjust"}, keyHint{"e", "read EQ"})
	case screenToggles:
		hints = append(hints, keyHint{"enter", "toggle"}, keyHint{"R", "reset"})
	case screenEvents:
		hints = append(hints, keyHint{"j/k", "scroll"}, keyHint{"f", "follow"}, keyHint{"c", "clear"})
	default:
		hints = append(hints, keyHint{"r", "refresh"}, keyHint{"d", "disconnect"})
	}
	hints = append(hints, keyHint{"?", "help"}, keyHint{"q", "quit"})
	return hints
}

func (m Model) renderBody(width, height int) string {
	switch {
	case m.helpOpen:
		return m.overlay(m.helpContent(width, height), width, height)
	case m.confirmOpen:
		return m.overlay(m.confirmContent(width), width, height)
	case m.editorOpen:
		return m.overlay(m.editorContent(width), width, height)
	}

	if width < minSplitWidth {
		tabs := m.renderTabs(width)
		main := m.renderMain(width, maxInt(2, height-1))
		return lipgloss.JoinVertical(lipgloss.Left, tabs, main)
	}

	sidebarWidth := sidebarOuter
	if width < 80 {
		sidebarWidth = compactSidebar
	}
	mainWidth := width - sidebarWidth
	return lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderSidebar(sidebarWidth, height),
		m.renderMain(mainWidth, height),
	)
}

func (m Model) renderTabs(width int) string {
	var tabs []string
	for i := screen(0); i < screenCount; i++ {
		label := fmt.Sprintf("%d %s", i+1, i.title())
		if i == m.screen {
			tabs = append(tabs, m.styles.tabActive.Render(label))
		} else {
			tabs = append(tabs, m.styles.tab.Render(label))
		}
	}
	return ansi.Truncate(strings.Join(tabs, ""), width, "…")
}

func (m Model) renderSidebar(width, height int) string {
	innerWidth := maxInt(1, width-4)
	lines := []string{
		m.styles.title.Render("QUICKY"),
		m.styles.muted.Render("terminal"),
		"",
	}
	for i := screen(0); i < screenCount; i++ {
		marker := "  "
		if i == m.screen {
			marker = "▸ "
		}
		line := fmt.Sprintf("%s%d %s", marker, i+1, i.title())
		if i == m.screen {
			line = m.styles.selected.Render(padLine(line, innerWidth))
		} else {
			line = m.styles.text.Render(line)
		}
		lines = append(lines, ansi.Truncate(line, innerWidth, "…"))
	}
	lines = append(lines, "", m.styles.muted.Render("? help · q quit"))
	lines = clipLines(lines, innerWidth, maxInt(1, height-2))
	body := strings.Join(lines, "\n")
	return m.styles.panel.
		Width(maxInt(1, width-2)).
		Height(maxInt(1, height-2)).
		Render(body)
}

func (m Model) renderMain(width, height int) string {
	innerWidth := maxInt(4, width-4)
	innerHeight := maxInt(1, height-2)
	lines := m.screenLines(innerWidth, innerHeight)
	lines = clipLines(lines, innerWidth, innerHeight)
	return m.styles.panel.
		Width(maxInt(1, width-2)).
		Height(maxInt(1, height-2)).
		Render(strings.Join(lines, "\n"))
}

func (m Model) screenLines(width, height int) []string {
	switch m.screen {
	case screenDevices:
		return m.devicesLines(width, height)
	case screenNoise:
		return m.noiseLines(width)
	case screenAudio:
		return m.audioLines(width, height)
	case screenToggles:
		return m.togglesLines(width)
	case screenEvents:
		return m.eventsLines(width, height)
	default:
		return m.dashboardLines(width)
	}
}

func (m Model) dashboardLines(width int) []string {
	lines := []string{m.styles.section.Render("DASHBOARD"), ""}

	if m.status == statusConnecting {
		lines = append(lines,
			m.styles.warning.Render("Connecting…"),
			"",
			m.kv("Address", m.device.Address),
			m.kv("Vendor", m.device.Vendor),
		)
		return lines
	}
	if !m.connected() && m.device.Address == "" {
		lines = append(lines,
			m.styles.text.Render("No device connected."),
			"",
			m.styles.muted.Render("Scan for nearby QCY earbuds to begin:"),
			m.styles.accent.Render("  2 Devices  ·  s scan  ·  enter connect"),
		)
		return lines
	}

	connection := []string{
		m.styles.section.Render("CONNECTION"),
		m.kv("Status", m.status.String()),
		m.kv("Address", m.device.Address),
		m.kv("Name", valueOrUnknown(m.device.Name)),
		m.kv("Model", valueOrUnknown(m.device.Model)),
		m.kv("Vendor", valueOrUnknown(m.device.Vendor)),
	}
	battery := []string{
		m.styles.section.Render("BATTERY"),
		m.batteryRow("Left", m.battery.Left),
		m.batteryRow("Right", m.battery.Right),
		m.batteryRow("Case", m.battery.Case),
	}

	if width >= 62 {
		lines = append(lines, joinColumns(connection, battery, width, 4)...)
	} else {
		lines = append(lines, connection...)
		lines = append(lines, "")
		lines = append(lines, battery...)
	}

	lines = append(lines, "", m.styles.section.Render("FIRMWARE"), m.kv("Version", versionText(m.version)))
	if !m.battery.Left.Known && !m.battery.Right.Known && !m.battery.Case.Known {
		lines = append(lines, m.styles.muted.Render("Battery and firmware are read after connect; press r to refresh."))
	}
	return lines
}

func (m Model) batteryRow(label string, cell batteryCell) string {
	text := batteryText(cell)
	return m.styles.muted.Render(padLine(label, 7)) +
		m.styles.bar.Render(batteryBar(cell, 10)) + "  " +
		m.styles.text.Render(text)
}

func (m Model) kv(label, value string) string {
	return m.styles.label.Render(strings.ToUpper(label)) + m.styles.text.Render(valueOrUnknown(value))
}

func valueOrUnknown(value string) string {
	if value == "" {
		return unknownValue
	}
	return value
}

func (m Model) devicesLines(width, height int) []string {
	status := "Scan stopped"
	if m.scan.Scanning {
		status = "Scanning…"
	}
	lines := []string{
		m.styles.section.Render("DEVICES"),
		m.styles.muted.Render(status),
		"",
	}

	if len(m.scan.Entries) == 0 {
		if m.scan.Scanning {
			lines = append(lines, m.styles.text.Render("Waiting for advertisements…"))
		} else {
			lines = append(lines, m.styles.text.Render("No devices found yet."))
			lines = append(lines, m.styles.muted.Render("Press s to start a scan."))
		}
		return lines
	}

	rows := maxInt(3, height-5)
	start, end := window(m.scan.Selected, len(m.scan.Entries), rows)
	lines = append(lines, m.deviceHeader(width))
	for i := start; i < end; i++ {
		lines = append(lines, m.deviceRow(m.scan.Entries[i], i == m.scan.Selected, width))
	}
	if end < len(m.scan.Entries) {
		lines = append(lines, m.styles.muted.Render(fmt.Sprintf("… %d more", len(m.scan.Entries)-end)))
	}
	return lines
}

func (m Model) deviceHeader(width int) string {
	if width < 64 {
		return m.styles.muted.Render("     ADDRESS            NAME")
	}
	nameWidth := deviceNameWidth(width)
	header := "  " + padLine("ADDRESS", 17) + "  " + padLine("NAME / MODEL", nameWidth) +
		"  " + padLine("VENDOR", 9) + "  " + padLine("RSSI", 4) + "  BATTERY"
	return m.styles.muted.Render(ansi.Truncate(header, width, "…"))
}

func deviceNameWidth(width int) int {
	return maxInt(8, width-56)
}

func (m Model) deviceRow(entry scanEntry, selected bool, width int) string {
	marker := "  "
	if selected {
		marker = "▸ "
	}
	if width < 64 {
		line := fmt.Sprintf("%s%s  %s", marker, padLine(entry.Address, 17), entry.displayName())
		line = ansi.Truncate(line, width, "…")
		if selected {
			return m.styles.selected.Render(padLine(line, width))
		}
		return m.styles.text.Render(line)
	}

	battery := "—"
	if entry.HasBattery {
		battery = batteryCompact(entry.Battery)
	}
	nameWidth := deviceNameWidth(width)
	line := fmt.Sprintf("%s%s  %s  %s  %4d  %s",
		marker,
		padLine(entry.Address, 17),
		padLine(entry.displayName(), nameWidth),
		padLine(entry.Vendor, 9),
		entry.RSSI,
		padLine(battery, 16),
	)
	line = ansi.Truncate(line, width, "…")
	if selected {
		return m.styles.selected.Render(padLine(line, width))
	}
	return m.styles.text.Render(line)
}

func batteryCompact(battery batteryView) string {
	cell := func(c batteryCell) string {
		if !c.Known {
			return "—"
		}
		suffix := ""
		if c.Charging {
			suffix = "*"
		}
		return strconv.Itoa(c.Level) + suffix
	}
	return fmt.Sprintf("L%s R%s C%s", cell(battery.Left), cell(battery.Right), cell(battery.Case))
}

func (m Model) noiseLines(width int) []string {
	lines := []string{m.styles.section.Render("NOISE CONTROL")}
	mode := "not set"
	if m.noise.ModeKnown {
		mode = noiseModeLabel(m.noise.Mode)
	}
	lines = append(lines, m.styles.muted.Render("Current (last set): "+mode), "")

	for row := noiseRowOff; row <= noiseRowTransparency; row++ {
		marker := "  "
		if row == m.noise.Selected {
			marker = "▸ "
		}
		check := "( )"
		if m.noise.ModeKnown && m.noise.Mode == noiseModes[row].Mode {
			check = "(•)"
		}
		line := fmt.Sprintf("%s%s %s", marker, check, noiseModes[row].Label)
		lines = append(lines, m.selectableLine(line, row == m.noise.Selected, width))
	}

	lines = append(lines, "", m.styles.section.Render("CUSTOM ANC"), m.styles.muted.Render("Scene, level and depth are sent with 0x17."))
	lines = append(lines,
		m.formLine("Scene", sceneLabel(m.noise.Scene), m.noise.Selected == noiseRowScene, width),
		m.formLine("Level", fmt.Sprintf("%d / %d", m.noise.Level, maxANCLevel(m.noise.Scene)), m.noise.Selected == noiseRowLevel, width),
		m.formLine("Depth", strconv.Itoa(m.noise.Depth), m.noise.Selected == noiseRowDepth, width),
	)
	apply := "[ Apply custom ANC ]"
	lines = append(lines, m.selectableLine(apply, m.noise.Selected == noiseRowApply, width))
	return lines
}

func noiseModeLabel(mode quicky.NoiseCancelMode) string {
	for _, candidate := range noiseModes {
		if candidate.Mode == mode {
			return candidate.Label
		}
	}
	return fmt.Sprintf("0x%02X", byte(mode))
}

func (m Model) formLine(label, value string, selected bool, width int) string {
	marker := "  "
	if selected {
		marker = "▸ "
	}
	line := fmt.Sprintf("%s%s  %s   ◂ ▸", marker, padLine(label, 7), value)
	return m.selectableLine(line, selected, width)
}

func (m Model) selectableLine(line string, selected bool, width int) string {
	line = ansi.Truncate(line, width, "…")
	if selected {
		return m.styles.selected.Render(padLine(line, width))
	}
	return m.styles.text.Render(line)
}

func (m Model) audioLines(width, height int) []string {
	lines := []string{m.styles.section.Render("AUDIO"), ""}
	rows := make([]audioLine, 0, audioRowCount+2)
	rows = append(rows,
		m.audioLine(audioRowGame, "Game mode", toggleText(m.audio.Game), width),
		m.audioLine(audioRowVolumeLeft, "Volume left", volumeText(m.audio.VolumeLeft, m.audio.VolumeKnown), width),
		m.audioLine(audioRowVolumeRight, "Volume right", volumeText(m.audio.VolumeRight, m.audio.VolumeKnown), width),
		audioLine{row: -1, text: ""},
		audioLine{row: -1, text: m.styles.section.Render("EQ · custom 10-band curve")},
	)
	source := "draft"
	if m.audio.EQ.FromDevice {
		source = "read from device"
	}
	rows = append(rows, audioLine{row: -1, text: m.styles.muted.Render("Curve: " + source)})
	for band := 0; band < eqBandCount; band++ {
		label := fmt.Sprintf("%5d Hz", eqFrequencies[band])
		value := formatGainDB(m.audio.EQ.Gains[band])
		row := audioRowFirstBand + band
		rows = append(rows, m.audioLine(row, label, value, width))
	}
	rows = append(rows,
		audioLine{row: -1, text: ""},
		m.audioLine(audioRowWriteEQ, "Write EQ", "[ send 0x22 · preset 2 ]", width),
	)

	header := 2 // title + blank
	visible := maxInt(3, height-header)
	selectedLine := 0
	for i, row := range rows {
		if row.row >= 0 && row.row == m.audio.Selected {
			selectedLine = i
			break
		}
	}
	start := selectedLine - visible/2
	if start < 0 {
		start = 0
	}
	if start+visible > len(rows) {
		start = maxInt(0, len(rows)-visible)
	}
	end := minInt(len(rows), start+visible)
	for _, row := range rows[start:end] {
		lines = append(lines, row.text)
	}
	return lines
}

type audioLine struct {
	row  int
	text string
}

func (m Model) audioLine(row int, label, value string, width int) audioLine {
	selected := row == m.audio.Selected
	marker := "  "
	if selected {
		marker = "▸ "
	}
	line := fmt.Sprintf("%s%s  %s", marker, padLine(label, 13), value)
	return audioLine{row: row, text: m.selectableLine(line, selected, width)}
}

func toggleText(state toggleState) string {
	switch {
	case !state.Known:
		return "unknown"
	case state.On:
		return "on"
	default:
		return "off"
	}
}

func volumeText(value int, known bool) string {
	if !known {
		return "— (press enter)"
	}
	return strconv.Itoa(value)
}

func (m Model) togglesLines(width int) []string {
	lines := []string{m.styles.section.Render("DEVICE TOGGLES"), ""}
	for kind := toggleKind(0); kind < toggleCount; kind++ {
		meta := kind.meta()
		selected := int(kind) == m.togglesIndex
		marker := "  "
		if selected {
			marker = "▸ "
		}
		state := toggleText(m.toggles.get(kind))
		line := fmt.Sprintf("%s%s  %s  %s", marker, padLine(meta.Name, 20), padLine(state, 8), meta.Help)
		lines = append(lines, m.selectableLine(line, selected, width))
	}
	lines = append(lines, "", m.styles.muted.Render("n rename · R reset defaults"))
	return lines
}

func (m Model) eventsLines(width, height int) []string {
	lines := []string{m.styles.section.Render("EVENT LOG")}
	state := "following latest"
	if !m.events.Follow {
		state = fmt.Sprintf("paused · offset %d", m.events.Offset)
	}
	lines = append(lines, m.styles.muted.Render(fmt.Sprintf("%d entries · %s", len(m.events.Entries), state)), "")

	visible := maxInt(3, height-4)
	if len(m.events.Entries) == 0 {
		lines = append(lines, m.styles.muted.Render("No events yet. Commands and notifications appear here."))
		return lines
	}
	end := len(m.events.Entries) - m.events.Offset
	end = clampInt(end, 0, len(m.events.Entries))
	start := maxInt(0, end-visible)
	for _, entry := range m.events.Entries[start:end] {
		line := ansi.Truncate(entry.line(), width, "…")
		if entry.Err != "" {
			line = m.styles.danger.Render(entry.line())
		}
		lines = append(lines, line)
		if entry.Raw != "" {
			lines = append(lines, m.styles.muted.Render("           "+ansi.Truncate(entry.Raw, maxInt(1, width-11), "…")))
		}
	}
	return lines
}

func (m Model) helpContent(width, height int) string {
	lines := []string{
		m.styles.title.Render("KEYBINDINGS"),
		"",
		m.styles.section.Render("GLOBAL"),
		m.helpLine("tab / shift+tab", "switch screen"),
		m.helpLine("1–6", "jump to a screen"),
		m.helpLine("↑/↓ or k/j", "move selection"),
		m.helpLine("←/→ or h/l", "adjust value"),
		m.helpLine("enter / space", "activate or edit"),
		m.helpLine("esc", "back or close panel"),
		m.helpLine("r / R", "refresh / reset (confirm)"),
		m.helpLine("q / ctrl+c", "quit"),
		"",
		m.styles.section.Render("DEVICES"),
		m.styles.text.Render("s scan  ·  enter connect  ·  d disconnect  ·  n rename"),
		"",
		m.styles.section.Render("AUDIO & EVENTS"),
		m.styles.text.Render("e read EQ  ·  g/G oldest/newest  ·  f follow  ·  c clear"),
		"",
		m.styles.muted.Render("Press ? or esc to close."),
	}
	lines = clipWidths(lines, maxInt(20, width-10))
	maxLines := maxInt(6, height-4)
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	return strings.Join(lines, "\n")
}

func (m Model) helpLine(key, description string) string {
	return m.styles.helpKey.Render(key) + m.styles.helpDesc.Render(description)
}

func (m Model) confirmContent(width int) string {
	lines := []string{
		m.styles.warning.Render(m.confirm.Title),
		"",
		m.styles.text.Render(m.confirm.Body),
		"",
		m.styles.success.Render("[y]") + " confirm    " + m.styles.muted.Render("[n]") + " cancel",
	}
	return strings.Join(clipWidths(lines, maxInt(24, width-10)), "\n")
}

func (m Model) editorContent(width int) string {
	value := m.editor.Value
	if value == "" {
		value = "_"
	} else {
		value += "▌"
	}
	lines := []string{
		m.styles.warning.Render(m.editor.Title),
		m.styles.muted.Render(m.editor.Hint),
		"",
		m.styles.accent.Render("> ") + m.styles.text.Render(value),
	}
	if m.editor.Err != "" {
		lines = append(lines, "", m.styles.danger.Render(m.editor.Err))
	}
	lines = append(lines, "", m.styles.muted.Render("enter apply · esc cancel"))
	return strings.Join(clipWidths(lines, maxInt(24, width-10)), "\n")
}

func (m Model) overlay(content string, width, height int) string {
	box := m.styles.box.Render(content)
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func padLine(text string, width int) string {
	visible := ansi.StringWidth(text)
	if visible >= width {
		return text
	}
	return text + strings.Repeat(" ", width-visible)
}

func clipLines(lines []string, width, height int) []string {
	if len(lines) > height {
		lines = lines[:height]
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = ansi.Truncate(line, width, "")
	}
	return out
}

func clipWidths(lines []string, width int) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = ansi.Truncate(line, width, "…")
	}
	return out
}

func joinColumns(left, right []string, width, gap int) []string {
	leftWidth := 0
	for _, line := range left {
		leftWidth = maxInt(leftWidth, ansi.StringWidth(line))
	}
	rightWidth := maxInt(4, width-leftWidth-gap)
	rows := maxInt(len(left), len(right))
	out := make([]string, 0, rows)
	for i := 0; i < rows; i++ {
		var l, r string
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		line := padLine(l, leftWidth) + strings.Repeat(" ", gap) + ansi.Truncate(r, rightWidth, "…")
		out = append(out, line)
	}
	return out
}
