package tui

import (
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	quicky "github.com/hui1601/Quicky/lib"
)

// Update is the only place UI state mutates.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case scanFoundMsg:
		m.scan.upsert(scanEntryFromResult(msg.result))
		if m.scan.Scanning {
			m.status = statusScanning
		}
		return m, waitForUpdateCmd(m.session)

	case scanDoneMsg:
		m.scan.Scanning = false
		if m.status == statusScanning {
			m.status = statusDisconnected
		}
		if msg.err != nil {
			m.setError("scan failed: " + msg.err.Error())
		} else {
			m.addAppLog("scan", "scan stopped")
		}
		return m, waitForUpdateCmd(m.session)

	case scanStartFailedMsg:
		m.scan.Scanning = false
		if m.status == statusScanning {
			m.status = statusDisconnected
		}
		m.setError("scan failed: " + msg.err.Error())
		return m, nil

	case deviceEventMsg:
		m.absorbEvent(msg.event)
		m.events.add(newLogEntry(time.Now(), msg.event))
		return m, waitForUpdateCmd(m.session)

	case remoteDisconnectedMsg:
		m.status = statusDisconnected
		m.disconnectState()
		m.setError(msg.reason)
		m.addAppLog("disconnect", msg.reason)
		return m, waitForUpdateCmd(m.session)

	case connectedMsg:
		m.status = statusConnected
		m.clearError()
		m.applyConnectedTarget(msg.target, msg.vendor)
		m.addAppLog("connect", "connected to "+m.device.Address+" ("+msg.vendor.String()+")")
		return m, m.refreshCmd()

	case connectFailedMsg:
		m.status = statusDisconnected
		m.addAppLog("error", "connect failed: "+msg.err.Error())
		m.errBanner = "connect failed: " + msg.err.Error()
		return m, nil

	case disconnectedMsg:
		m.status = statusDisconnected
		m.disconnectState()
		if msg.err != nil {
			m.setError("disconnect failed: " + msg.err.Error())
		} else {
			m.clearError()
			m.addAppLog("disconnect", "disconnected")
		}
		return m, nil

	case actionDoneMsg:
		if msg.err != nil {
			m.setError(msg.mutation.Label() + ": " + msg.err.Error())
			return m, nil
		}
		m.clearError()
		msg.mutation.Apply(&m)
		m.addAppLog("cmd", "sent "+msg.mutation.Label())
		if msg.mutation.RefreshesAfter() {
			return m, m.refreshCmd()
		}
		return m, nil

	case batteryReadMsg:
		if msg.err != nil {
			m.addAppLog("battery", "read failed: "+msg.err.Error())
			return m, nil
		}
		m.battery = batteryFromDevice(msg.battery)
		m.addAppLog("battery", "read "+batterySummary(m.battery))
		return m, nil

	case versionReadMsg:
		if msg.err != nil {
			m.addAppLog("version", "read failed: "+msg.err.Error())
			return m, nil
		}
		m.version = versionFromDevice(msg.version)
		m.addAppLog("version", "firmware "+versionText(m.version))
		return m, nil

	case stateReadMsg:
		if msg.err != nil {
			m.addAppLog(msg.label, "read unavailable: "+msg.err.Error())
			return m, nil
		}
		m.events.add(logEntry{
			At:      time.Now(),
			Source:  "app",
			Kind:    msg.label,
			Summary: fmt.Sprintf("%d bytes", len(msg.raw)),
			Raw:     hexSpaced(msg.raw),
		})
		return m, nil

	case eqReadMsg:
		if msg.err != nil {
			m.setError("read EQ: " + msg.err.Error())
			return m, nil
		}
		for i := 0; i < len(msg.gains) && i < eqBandCount; i++ {
			m.audio.EQ.Gains[i] = clampInt(msg.gains[i], eqGainMin, eqGainMax)
		}
		m.audio.EQ.FromDevice = true
		m.clearError()
		m.addAppLog("eq", fmt.Sprintf("read %d bands from device", len(msg.gains)))
		return m, nil
	}

	return m, nil
}

func (m *Model) applyConnectedTarget(target connectTarget, vendor quicky.VendorType) {
	address := target.displayAddress()
	if address == "" && target.result != nil {
		address = target.result.Address.String()
	}
	m.device.Address = address
	m.device.Vendor = vendor.String()
	if target.result == nil {
		return
	}
	if m.device.Name == "" {
		m.device.Name = target.result.Name
	}
	if product, ok := target.result.GetProductInfo(); ok && product != nil {
		m.device.Model = product.Title
	}
}

// refreshCmd reloads the values the dashboard promises to show.
func (m Model) refreshCmd() tea.Cmd {
	if m.session == nil {
		return nil
	}
	return tea.Batch(
		readBatteryCmd(m.session),
		readVersionCmd(m.session),
		readStateCharacteristicCmd(m.session, "state", false),
		readStateCharacteristicCmd(m.session, "settings", true),
	)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}

	if m.helpOpen {
		switch key {
		case "?", "esc":
			m.helpOpen = false
			return m, nil
		case "q":
			return m, tea.Quit
		}
		return m, nil
	}
	if m.confirmOpen {
		return m.confirmKey(key)
	}
	if m.editorOpen {
		return m.editorKey(msg)
	}

	switch key {
	case "q":
		return m, tea.Quit
	case "?":
		m.helpOpen = true
		return m, nil
	case "esc":
		m.screen = screenDashboard
		m.clearError()
		return m, nil
	case "tab":
		m.screen = (m.screen + 1) % screenCount
		return m, nil
	case "shift+tab":
		m.screen = (m.screen + screenCount - 1) % screenCount
		return m, nil
	case "1", "2", "3", "4", "5", "6":
		index, _ := strconv.Atoi(key)
		m.screen = screen(index - 1)
		return m, nil
	case "r":
		return m.refreshKey()
	case "R":
		return m.resetKey()
	case "d":
		return m.disconnectKey()
	}

	switch m.screen {
	case screenDevices:
		return m.devicesKey(key)
	case screenNoise:
		return m.noiseKey(key)
	case screenAudio:
		return m.audioKey(key)
	case screenToggles:
		return m.togglesKey(key)
	case screenEvents:
		return m.eventsKey(key)
	default:
		return m, nil
	}
}

func (m Model) refreshKey() (tea.Model, tea.Cmd) {
	if m.screen == screenDevices && !m.connected() {
		return m.toggleScan()
	}
	if !m.connected() {
		m.setError("no device connected")
		return m, nil
	}
	m.addAppLog("refresh", "refresh requested")
	return m, m.refreshCmd()
}

func (m Model) devicesKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		m.scan.move(-1)
	case "down", "j":
		m.scan.move(1)
	case "pgup":
		m.scan.move(-m.scanRows())
	case "pgdown":
		m.scan.move(m.scanRows())
	case "s":
		return m.toggleScan()
	case "enter", " ", "space":
		return m.connectSelected()
	case "n":
		return m.renameKey()
	}
	return m, nil
}

func (m Model) scanRows() int {
	return maxInt(3, m.contentHeight()-5)
}

func (m Model) toggleScan() (tea.Model, tea.Cmd) {
	if m.connected() {
		m.setError("disconnect the device before scanning")
		return m, nil
	}
	if m.status == statusConnecting || m.status == statusDisconnecting {
		m.setError("wait for the connection to settle")
		return m, nil
	}
	if m.scan.Scanning {
		m.scan.Scanning = false
		if m.status == statusScanning {
			m.status = statusDisconnected
		}
		m.addAppLog("scan", "stopping scan")
		return m, stopScanCmd(m.session)
	}
	if m.session == nil {
		m.setError(errNotConnected.Error())
		return m, nil
	}
	m.scan.reset()
	m.scan.Scanning = true
	m.status = statusScanning
	m.clearError()
	m.addAppLog("scan", "scanning for nearby devices")
	return m, startScanCmd(m.session)
}

func (m Model) connectSelected() (tea.Model, tea.Cmd) {
	entry, ok := m.scan.selectedEntry()
	if !ok {
		m.setError("select a device first")
		return m, nil
	}
	if m.connected() {
		m.setError("already connected; press d to disconnect")
		return m, nil
	}
	if m.status == statusConnecting {
		m.setError("a connection attempt is already in progress")
		return m, nil
	}
	target := connectTarget{address: entry.Address, vendor: entry.Result.Vendor}
	if entry.Result.BLEAddress != "" {
		result := entry.Result
		target.result = &result
	}
	m.scan.Scanning = false
	m.status = statusConnecting
	m.device = deviceInfo{
		Address: entry.Address,
		Name:    entry.Name,
		Model:   entry.Model,
		Vendor:  entry.Vendor,
	}
	m.clearError()
	m.addAppLog("connect", "connecting to "+entry.Address+" ("+entry.Vendor+")")
	return m, connectCmd(m.session, target)
}

func (m Model) disconnectKey() (tea.Model, tea.Cmd) {
	if !m.connected() {
		m.setError("no device connected")
		return m, nil
	}
	m.status = statusDisconnecting
	m.addAppLog("disconnect", "disconnecting")
	return m, disconnectCmd(m.session)
}

func (m Model) renameKey() (tea.Model, tea.Cmd) {
	if !m.connected() {
		m.setError("connect a device before renaming it")
		return m, nil
	}
	m.editor = editorState{
		Kind:          editRename,
		Title:         "Rename device",
		Hint:          "1–30 printable characters",
		Value:         m.device.Name,
		ReplaceOnType: true,
	}
	m.editorOpen = true
	return m, nil
}

func (m Model) resetKey() (tea.Model, tea.Cmd) {
	if !m.connected() {
		m.setError("connect a device before resetting it")
		return m, nil
	}
	m.confirm = confirmState{
		Title:  "Reset to default settings?",
		Body:   "The device restores its default configuration. This cannot be undone.",
		Action: newResetMutation(),
	}
	m.confirmOpen = true
	return m, nil
}

func (m Model) noiseKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		m.noise.move(-1)
	case "down", "j":
		m.noise.move(1)
	case "left", "h":
		m.noise.adjust(-1)
	case "right", "l":
		m.noise.adjust(1)
	case "enter", " ", "space":
		return m.activateNoise()
	}
	return m, nil
}

func (m Model) activateNoise() (tea.Model, tea.Cmd) {
	switch {
	case m.noise.Selected >= noiseRowOff && m.noise.Selected <= noiseRowTransparency:
		if !m.requireConnected() {
			return m, nil
		}
		mode := noiseModes[m.noise.Selected].Mode
		return m, applyMutationCmd(m.session, newNoiseModeMutation(mode))
	case m.noise.Selected == noiseRowScene:
		m.editor = editorState{
			Kind:          editANCScene,
			Title:         "ANC scene (numeric)",
			Hint:          "2 silent, 3 working, 4 noisy, 10 transparency",
			Value:         strconv.Itoa(m.noise.Scene),
			ReplaceOnType: true,
		}
		m.editorOpen = true
	case m.noise.Selected == noiseRowLevel:
		m.editor = editorState{
			Kind:          editANCLevel,
			Title:         "ANC level",
			Hint:          fmt.Sprintf("1–%d for %s", maxANCLevel(m.noise.Scene), sceneLabel(m.noise.Scene)),
			Value:         strconv.Itoa(m.noise.Level),
			ReplaceOnType: true,
		}
		m.editorOpen = true
	case m.noise.Selected == noiseRowDepth:
		m.editor = editorState{
			Kind:          editANCDepth,
			Title:         "ANC depth",
			Hint:          "0–254",
			Value:         strconv.Itoa(m.noise.Depth),
			ReplaceOnType: true,
		}
		m.editorOpen = true
	case m.noise.Selected == noiseRowApply:
		if !m.requireConnected() {
			return m, nil
		}
		mut, err := newANCCustomMutation(m.noise.Scene, m.noise.Level, m.noise.Depth)
		if err != nil {
			m.setError(err.Error())
			return m, nil
		}
		return m, applyMutationCmd(m.session, mut)
	}
	return m, nil
}

func (m Model) audioKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		m.audio.move(-1)
	case "down", "j":
		m.audio.move(1)
	case "left", "h":
		m.audio.adjust(-1)
		if m.audio.Selected == audioRowVolumeLeft || m.audio.Selected == audioRowVolumeRight {
			return m.volumeDraft()
		}
	case "right", "l":
		m.audio.adjust(1)
		if m.audio.Selected == audioRowVolumeLeft || m.audio.Selected == audioRowVolumeRight {
			return m.volumeDraft()
		}
	case "e":
		if !m.requireConnected() {
			return m, nil
		}
		m.addAppLog("eq", "reading EQ from device")
		return m, readEQCmd(m.session)
	case "enter", " ", "space":
		return m.activateAudio()
	}
	return m, nil
}

func (m Model) activateAudio() (tea.Model, tea.Cmd) {
	switch m.audio.Selected {
	case audioRowGame:
		if !m.requireConnected() {
			return m, nil
		}
		on := !m.audio.Game.On
		return m, applyMutationCmd(m.session, newGameModeMutation(on))
	case audioRowVolumeLeft, audioRowVolumeRight:
		kind := editVolumeLeft
		value := ""
		title := "Left volume"
		if m.audio.Selected == audioRowVolumeRight {
			kind = editVolumeRight
			title = "Right volume"
		}
		if m.audio.VolumeKnown {
			if kind == editVolumeLeft {
				value = strconv.Itoa(m.audio.VolumeLeft)
			} else {
				value = strconv.Itoa(m.audio.VolumeRight)
			}
		}
		m.editor = editorState{
			Kind:          kind,
			Title:         title,
			Hint:          "0–100; one write sets both channels",
			Value:         value,
			ReplaceOnType: true,
		}
		m.editorOpen = true
	case audioRowWriteEQ:
		if !m.requireConnected() {
			return m, nil
		}
		return m, applyMutationCmd(m.session, newEQWriteMutation(m.audio.EQ.Gains))
	default:
		band, ok := m.audio.bandIndex()
		if !ok {
			return m, nil
		}
		m.editor = editorState{
			Kind:          editEQGain,
			Band:          band,
			Title:         fmt.Sprintf("EQ gain · %d Hz", eqFrequencies[band]),
			Hint:          "-12.0 to +12.0 dB",
			Value:         formatGainInput(m.audio.EQ.Gains[band]),
			ReplaceOnType: true,
		}
		m.editorOpen = true
	}
	return m, nil
}

func (m Model) togglesKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		m.togglesIndex = clampInt(m.togglesIndex-1, 0, int(toggleCount)-1)
	case "down", "j":
		m.togglesIndex = clampInt(m.togglesIndex+1, 0, int(toggleCount)-1)
	case "n":
		return m.renameKey()
	case "enter", " ", "space":
		if !m.requireConnected() {
			return m, nil
		}
		kind := toggleKind(m.togglesIndex)
		on := !m.toggles.get(kind).On
		return m, applyMutationCmd(m.session, newToggleMutation(kind, on))
	}
	return m, nil
}

func (m Model) eventsKey(key string) (tea.Model, tea.Cmd) {
	visible := m.eventRows()
	switch key {
	case "up", "k":
		m.events.scroll(1, visible)
	case "down", "j":
		m.events.scroll(-1, visible)
	case "pgup":
		m.events.scroll(visible, visible)
	case "pgdown":
		m.events.scroll(-visible, visible)
	case "g":
		maxOffset := maxInt(0, len(m.events.Entries)-visible)
		m.events.Offset = maxOffset
		m.events.Follow = false
	case "G":
		m.events.Offset = 0
		m.events.Follow = true
	case "f":
		if m.events.Follow {
			m.events.Follow = false
			m.events.scroll(1, visible)
		} else {
			m.events.Follow = true
			m.events.Offset = 0
		}
	case "c":
		m.events.clear()
	}
	return m, nil
}

func (m Model) eventRows() int {
	return maxInt(3, m.contentHeight()-3)
}

func (m Model) requireConnected() bool {
	if m.connected() {
		return true
	}
	m.setError("no device connected")
	return false
}

func (m Model) confirmKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y", "enter":
		m.confirmOpen = false
		return m, applyMutationCmd(m.session, m.confirm.Action)
	case "n", "N", "esc":
		m.confirmOpen = false
		m.addAppLog("app", "reset canceled")
	}
	return m, nil
}

func (m Model) editorKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.editorOpen = false
		return m, nil
	case "enter":
		return m.commitEditor()
	case "backspace", "ctrl+h":
		runes := []rune(m.editor.Value)
		if len(runes) > 0 {
			m.editor.Value = string(runes[:len(runes)-1])
		}
		m.editor.Err = ""
		return m, nil
	case "ctrl+u":
		m.editor.Value = ""
		m.editor.Err = ""
		return m, nil
	}

	if m.editor.ReplaceOnType && len(msg.Runes) > 0 {
		m.editor.Value = ""
		m.editor.ReplaceOnType = false
	}
	for _, r := range msg.Runes {
		if !editorAccepts(m.editor.Kind, r) {
			continue
		}
		if len([]rune(m.editor.Value)) >= editorMaxLen(m.editor.Kind) {
			continue
		}
		m.editor.Value += string(r)
		m.editor.Err = ""
	}
	return m, nil
}

func editorAccepts(kind editKind, r rune) bool {
	if kind == editRename {
		return r >= 0x20 && r != 0x7f
	}
	return (r >= '0' && r <= '9') || r == '-' || r == '.'
}

func editorMaxLen(kind editKind) int {
	if kind == editRename {
		return 30
	}
	return 10
}

func (m Model) commitEditor() (tea.Model, tea.Cmd) {
	switch m.editor.Kind {
	case editRename:
		mut, err := newRenameMutation(m.editor.Value)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.editorOpen = false
		return m, applyMutationCmd(m.session, mut)

	case editVolumeLeft, editVolumeRight:
		value, err := parseNumber(m.editor.Value, volumeMin, volumeMax)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		left, right := m.audio.VolumeLeft, m.audio.VolumeRight
		if m.editor.Kind == editVolumeLeft {
			left = value
		} else {
			right = value
		}
		mut, err := newVolumeMutation(left, right)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.editorOpen = false
		return m, applyMutationCmd(m.session, mut)

	case editEQGain:
		gain, err := parseGain(m.editor.Value)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.audio.EQ.Gains[m.editor.Band] = gain
		m.editorOpen = false
		return m, nil

	case editANCLevel:
		level, err := parseNumber(m.editor.Value, 1, maxANCLevel(m.noise.Scene))
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.noise.Level = level
		m.editorOpen = false
		return m, nil

	case editANCScene:
		scene, err := parseNumber(m.editor.Value, 0, 255)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.noise.Scene = scene
		m.noise.Level = clampInt(m.noise.Level, 1, maxANCLevel(scene))
		m.editorOpen = false
		return m, nil

	case editANCDepth:
		depth, err := parseNumber(m.editor.Value, 0, ancDepthMax)
		if err != nil {
			m.editor.Err = err.Error()
			return m, nil
		}
		m.noise.Depth = depth
		m.editorOpen = false
		return m, nil
	}
	return m, nil
}

func formatGainInput(scaled int) string {
	sign := ""
	value := scaled
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.%d", sign, value/100, (value%100)/10)
}

func (m Model) volumeDraft() (tea.Model, tea.Cmd) {
	if !m.requireConnected() {
		return m, nil
	}
	mut, err := newVolumeMutation(m.audio.VolumeLeft, m.audio.VolumeRight)
	if err != nil {
		m.setError(err.Error())
		return m, nil
	}
	return m, applyMutationCmd(m.session, mut)
}
